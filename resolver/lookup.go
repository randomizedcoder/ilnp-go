// Package resolver looks up the ILNP records of a host (RFC 6742): its
// Node Identifiers, its 64- and 32-bit Locators, and Locator Pointers with
// the locators of the names they point to.
//
// It is a stand-in for the proposed net.Resolver.LookupILNP (see
// docs/go-ilnp-development.md §5), with its own small DNS client so that it
// works without a patched standard library. It follows the standard
// library's resolv.conf search and ndots rules, retries over TCP on a
// truncated UDP reply, and maps failures to *net.DNSError.
//
// Without a Config, /etc/resolv.conf is checked for changes at most every
// five seconds, as in the standard library, so new DNS servers are used
// after a host moves to another network.
//
// A name is an ILNP node when an NID query for it returns records, and for
// no other reason. The ILNP RFCs disagree here: RFC 6740 §8 has servers add
// ILNP records to replies for AAAA queries, while RFC 6742 §1.2 limits them
// to replies for NID, L64, L32 and LP queries. This package follows
// RFC 6742: it never sends an A or AAAA query, and it uses additional
// records only from an NID reply that has NID answers. The reasons are in
// docs/ilnp-dns-additional-section-conflict.md.
//
// Not yet implemented: DNSSEC validation.
package resolver

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"slices"
	"strings"
	"sync"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
	"github.com/randomizedcoder/ilnp-go/dnsrr"
)

// Limits on how far a lookup reaches.
const (
	// MaxCNAME bounds the CNAME chain followed within one reply.
	MaxCNAME = 8
	// DefaultMaxLP is how many LP records a lookup follows when
	// Resolver.MaxLP is zero.
	DefaultMaxLP = 8
	// MaxRecords bounds the records kept per RRset, most preferred first,
	// so a hostile reply cannot make Candidates (NIDs × L64s) explode.
	MaxRecords = 32
	// parallelQueries bounds the queries one lookup has in flight.
	parallelQueries = 4
)

var (
	// ErrNoNodeID reports that the host name exists but has no NID
	// records, so it is not an ILNP node.
	ErrNoNodeID = errors.New("no ILNP NID records")
	// ErrNoLocator reports a node with NID records but no locator: no L64
	// or L32 at the name and none through its LP records.
	ErrNoLocator = errors.New("ILNP node has no locators")
	// ErrMalformed reports a reply or ILNP record that could not be
	// parsed.
	ErrMalformed = errors.New("malformed DNS reply")
)

// NID is one NID record.
type NID struct {
	Owner      string      `json:"owner"`
	TTL        uint32      `json:"ttl"`
	Preference uint16      `json:"preference"`
	NodeID     ilnp.NodeID `json:"nodeID"`
}

// L64 is one L64 record.
type L64 struct {
	Owner      string         `json:"owner"`
	TTL        uint32         `json:"ttl"`
	Preference uint16         `json:"preference"`
	Locator    ilnp.Locator64 `json:"locator"`
}

// L32 is one L32 record.
type L32 struct {
	Owner      string         `json:"owner"`
	TTL        uint32         `json:"ttl"`
	Preference uint16         `json:"preference"`
	Locator    ilnp.Locator32 `json:"locator"`
}

// LP is one LP record and the locators found at its Target. The LP's own
// Preference is kept apart from the preferences of the locators under it.
type LP struct {
	Owner      string `json:"owner"`
	TTL        uint32 `json:"ttl"`
	Preference uint16 `json:"preference"`
	// Target is the absolute name the LP points to.
	Target string `json:"target"`
	L64s   []L64  `json:"l64s,omitempty"`
	L32s   []L32  `json:"l32s,omitempty"`
}

// RecordSet is the ILNP data for one owner name. Each slice is sorted by
// preference, smallest first, keeping the server's order among equals, and
// holds at most MaxRecords entries.
type RecordSet struct {
	// Name is the absolute owner name the records belong to: the first
	// search-list candidate with NID records, after following CNAMEs.
	Name string `json:"name"`
	NIDs []NID  `json:"nids"`
	L64s []L64  `json:"l64s,omitempty"`
	L32s []L32  `json:"l32s,omitempty"`
	// LPs are followed one level only: an LP target's own LP records are
	// not chased, which also rules out cycles.
	LPs []LP `json:"lps,omitempty"`
}

// Candidate is one ILNPv6 identifier-locator vector built from a RecordSet.
type Candidate struct {
	ILV     netip.Addr     `json:"ilv"`
	Locator ilnp.Locator64 `json:"locator"`
	NodeID  ilnp.NodeID    `json:"nodeID"`
	// LocatorPreference and NIDPreference are the preferences of the L64
	// and NID records the candidate came from.
	LocatorPreference uint16 `json:"locatorPreference"`
	NIDPreference     uint16 `json:"nidPreference"`
	// Via is the LP target the locator was found at, or "" for an L64 at
	// the node's own name; LPPreference is then that LP's preference.
	Via          string `json:"via,omitempty"`
	LPPreference uint16 `json:"lpPreference,omitempty"`
}

// Candidates returns every distinct ILNPv6 I-LV the set describes: direct
// L64s first, then those reached through LPs in LP preference order; within
// each, by locator preference, then NID preference. The order is
// deterministic; it is not a locator-selection policy.
func (s RecordSet) Candidates() []Candidate {
	var out []Candidate
	seen := make(map[netip.Addr]bool)
	add := func(via string, lpPref uint16, l64s []L64) {
		for _, l := range l64s {
			for _, n := range s.NIDs {
				a := ilnp.ILV(l.Locator, n.NodeID)
				if seen[a] {
					continue
				}
				seen[a] = true
				out = append(out, Candidate{
					ILV: a, Locator: l.Locator, NodeID: n.NodeID,
					LocatorPreference: l.Preference, NIDPreference: n.Preference,
					Via: via, LPPreference: lpPref,
				})
			}
		}
	}
	add("", 0, s.L64s)
	for _, lp := range s.LPs {
		add(lp.Target, lp.Preference, lp.L64s)
	}
	return out
}

// hasLocator reports whether the set holds any locator, direct or via LP.
func (s RecordSet) hasLocator() bool {
	if len(s.L64s) > 0 || len(s.L32s) > 0 {
		return true
	}
	for _, lp := range s.LPs {
		if len(lp.L64s) > 0 || len(lp.L32s) > 0 {
			return true
		}
	}
	return false
}

// Resolver looks up ILNP records. The zero value reads /etc/resolv.conf
// on first use and again when it changes.
type Resolver struct {
	// Config, when set, replaces /etc/resolv.conf.
	Config *Config
	// Dial, when set, opens connections to DNS servers in place of
	// net.Dialer, as with net.Resolver.Dial. A returned net.PacketConn is
	// used as UDP; any other net.Conn as TCP.
	Dial func(ctx context.Context, network, address string) (net.Conn, error)
	// StrictErrors, as with net.Resolver.StrictErrors, fails the lookup
	// on a timeout or server failure for any search-list candidate. By
	// default such a candidate is skipped, and its error returned only if
	// no later candidate has NID records.
	StrictErrors bool
	// MaxLP bounds the LP records kept and followed, in preference
	// order; zero means DefaultMaxLP and a negative value keeps none.
	MaxLP int
	// IgnoreAdditional makes LookupILNP query the owner's L64, L32 and
	// LP records even when the server put them in the additional section
	// of its NID reply (RFC 6742 §3.2).
	IgnoreAdditional bool
}

// DefaultResolver is used by the package-level LookupILNP.
var DefaultResolver = &Resolver{}

// LookupILNP looks up host with DefaultResolver.
func LookupILNP(ctx context.Context, host string) (RecordSet, error) {
	return DefaultResolver.LookupILNP(ctx, host)
}

func (r *Resolver) config() (Config, error) {
	if r.Config != nil {
		return r.Config.withDefaults(), nil
	}
	c, err := systemConfig()
	if err != nil {
		return Config{}, err
	}
	return c.withDefaults(), nil
}

// LookupILNP returns the ILNP records of host.
//
// The owner is chosen by NID queries alone: search-list candidates are
// tried in order and the first with NID records is used for every other
// query, so records from different suffixes are never mixed. A candidate
// whose query times out or fails is skipped unless StrictErrors is set; a
// malformed reply always fails the lookup. The L64, L32
// and LP records of that owner are then fetched, and each LP target's L64
// and L32 records.
//
// A server may put the owner's L64, L32 and LP records in the additional
// section of its NID reply (RFC 6742 §3.2). Unless IgnoreAdditional is set,
// a type found there for the owner is not queried again; a type missing
// from it is queried as usual (§3.1). Additional records for any other
// name, or of any other type, are ignored, and a type with a malformed
// additional record is queried instead.
//
// Errors are *net.DNSError. When no candidate has NIDs, a candidate that
// exists gives IsNotFound wrapping ErrNoNodeID; failing that, the first
// skipped failure is returned; otherwise IsNotFound.
// A node without locators returns the records found and an error wrapping
// ErrNoLocator. A missing L32 or LP is not an error, but a timeout, server
// failure or malformed reply on any query for the chosen owner or its LP
// targets fails the lookup, which then returns no records.
func (r *Resolver) LookupILNP(ctx context.Context, host string) (RecordSet, error) {
	cfg, err := r.config()
	if err != nil {
		return RecordSet{}, &net.DNSError{Err: err.Error(), Name: host, UnwrapErr: err}
	}
	names := cfg.nameList(host)
	if len(names) == 0 {
		return RecordSet{}, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}
	l := &lookup{r: r, cfg: cfg, host: host, cache: make(map[query]*result)}

	var (
		set        RecordSet
		nids       *result
		nameExists bool
		skipped    error
	)
	for _, n := range names {
		res := l.get(ctx, n, dnsrr.TypeNID)
		if res.err != nil {
			if r.StrictErrors || ctx.Err() != nil || errors.Is(res.err, ErrMalformed) {
				return RecordSet{}, res.err
			}
			if skipped == nil {
				skipped = res.err
			}
			continue
		}
		if len(res.rrs) > 0 {
			set.Name, nids = res.owner, res
			break
		}
		nameExists = nameExists || res.rcode == dnsmessage.RCodeSuccess
	}
	if set.Name == "" {
		// Most informative first: a name that exists without NIDs is an
		// authoritative answer; a skipped failure may have hidden the
		// records, so it outranks NXDOMAIN.
		switch {
		case nameExists:
			return RecordSet{}, &net.DNSError{Err: ErrNoNodeID.Error(), Name: host, IsNotFound: true, UnwrapErr: ErrNoNodeID}
		case skipped != nil:
			return RecordSet{}, skipped
		}
		return RecordSet{}, &net.DNSError{Err: "no such host", Name: host, IsNotFound: true}
	}

	if err := l.records(ctx, &set, nids); err != nil {
		return RecordSet{}, err
	}
	if !set.hasLocator() {
		return set, &net.DNSError{Err: ErrNoLocator.Error(), Name: host, IsNotFound: true, UnwrapErr: ErrNoLocator}
	}
	return set, nil
}

type query struct {
	name string
	typ  dnsmessage.Type
}

// result is one answered query, reduced to the ILNP records for the owner
// at the end of the question's CNAME chain.
type result struct {
	done  chan struct{}
	owner string
	rcode dnsmessage.RCode
	rrs   []record
	err   error
}

type record struct {
	owner string
	ttl   uint32
	rr    dnsrr.Resource
}

// lookup is the state of one LookupILNP call. Its cache makes each
// (name, type) a single query even when several LPs share a target.
type lookup struct {
	r    *Resolver
	cfg  Config
	host string

	mu    sync.Mutex
	cache map[query]*result
}

// get runs, or waits for, the query for name and typ.
func (l *lookup) get(ctx context.Context, name string, typ dnsmessage.Type) *result {
	k := query{strings.ToLower(name), typ}
	l.mu.Lock()
	if res, ok := l.cache[k]; ok {
		l.mu.Unlock()
		select {
		case <-res.done:
		case <-ctx.Done():
			return &result{err: l.dnsError(name, ctx.Err())}
		}
		return res
	}
	res := &result{done: make(chan struct{})}
	l.cache[k] = res
	l.mu.Unlock()
	defer close(res.done)

	resp, err := l.r.exchange(ctx, l.cfg, name, typ)
	if err != nil {
		res.err = l.dnsError(name, err)
		return res
	}
	res.rcode = resp.rcode
	res.owner, res.rrs, err = extract(name, typ, resp.answers)
	if err != nil {
		res.err = l.dnsError(name, err)
		return res
	}
	if typ == dnsrr.TypeNID && len(res.rrs) > 0 && !l.r.IgnoreAdditional {
		l.seed(res.owner, resp.additionals)
	}
	return res
}

// additionalTypes are the types an NID reply's additional section may
// hold for its owner (RFC 6742 §2.1.4).
var additionalTypes = []dnsmessage.Type{dnsrr.TypeL64, dnsrr.TypeL32, dnsrr.TypeLP}

// seed caches, as answered queries, the records of each additionalTypes
// type owned by owner in extra, an NID reply's additional section. A type
// with any record that does not decode is left to be queried.
func (l *lookup) seed(owner string, extra []dnsmessage.Resource) {
	for _, typ := range additionalTypes {
		var (
			recs []record
			bad  bool
		)
		for _, a := range extra {
			if a.Header.Type != typ || a.Header.Class != dnsmessage.ClassINET || !sameName(a.Header.Name.String(), owner) {
				continue
			}
			rec, err := decode(a, owner)
			if err != nil {
				bad = true
				break
			}
			recs = append(recs, rec)
		}
		if bad || len(recs) == 0 {
			continue
		}
		done := make(chan struct{})
		close(done)
		k := query{strings.ToLower(owner), typ}
		l.mu.Lock()
		if _, ok := l.cache[k]; !ok {
			l.cache[k] = &result{done: done, owner: owner, rcode: dnsmessage.RCodeSuccess, rrs: recs}
		}
		l.mu.Unlock()
	}
}

// records fills set with the NIDs already found (nid, the reply that chose
// set.Name, so they are never re-queried), the L64, L32 and LP records of
// set.Name, and the locators of each LP target, running up to
// parallelQueries queries at once. The first failure cancels the rest.
func (l *lookup) records(ctx context.Context, set *RecordSet, nid *result) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var l64, l32, lp *result
	if err := l.parallel(ctx, cancel,
		func() error { l64 = l.get(ctx, set.Name, dnsrr.TypeL64); return l64.err },
		func() error { l32 = l.get(ctx, set.Name, dnsrr.TypeL32); return l32.err },
		func() error { lp = l.get(ctx, set.Name, dnsrr.TypeLP); return lp.err },
	); err != nil {
		return err
	}
	set.NIDs = collect(nid, func(rec record, r dnsrr.NIDResource) NID {
		return NID{rec.owner, rec.ttl, r.Preference, r.NodeID}
	})
	set.L64s = collect(l64, toL64)
	set.L32s = collect(l32, toL32)
	set.LPs = collect(lp, func(rec record, r dnsrr.LPResource) LP {
		return LP{Owner: rec.owner, TTL: rec.ttl, Preference: r.Preference, Target: r.FQDN.String()}
	})

	maxLP := cmp.Or(l.r.MaxLP, DefaultMaxLP)
	if maxLP < 0 {
		maxLP = 0
	}
	if len(set.LPs) > maxLP {
		set.LPs = set.LPs[:maxLP]
	}
	var fns []func() error
	for i := range set.LPs {
		p := &set.LPs[i]
		fns = append(fns,
			func() error {
				res := l.get(ctx, p.Target, dnsrr.TypeL64)
				p.L64s = collect(res, toL64)
				return res.err
			},
			func() error {
				res := l.get(ctx, p.Target, dnsrr.TypeL32)
				p.L32s = collect(res, toL32)
				return res.err
			})
	}
	return l.parallel(ctx, cancel, fns...)
}

// parallel runs fns, at most parallelQueries at a time, and returns the
// first error, cancelling the others through cancel.
func (l *lookup) parallel(ctx context.Context, cancel context.CancelFunc, fns ...func() error) error {
	sem := make(chan struct{}, parallelQueries)
	var (
		wg    sync.WaitGroup
		once  sync.Once
		first error
	)
	for _, fn := range fns {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
		}
		if ctx.Err() != nil {
			break
		}
		wg.Go(func() {
			defer func() { <-sem }()
			if err := fn(); err != nil {
				once.Do(func() { first = err; cancel() })
			}
		})
	}
	wg.Wait()
	if first == nil && ctx.Err() != nil {
		first = l.dnsError(l.host, ctx.Err())
	}
	return first
}

func toL64(rec record, r dnsrr.L64Resource) L64 {
	return L64{rec.owner, rec.ttl, r.Preference, r.Locator}
}

func toL32(rec record, r dnsrr.L32Resource) L32 {
	return L32{rec.owner, rec.ttl, r.Preference, r.Locator}
}

// collect converts res's records of type R with conv, sorted by
// preference and cut to MaxRecords.
func collect[R dnsrr.Resource, T any](res *result, conv func(record, R) T) []T {
	if res == nil || res.err != nil {
		return nil
	}
	var recs []record
	for _, rec := range res.rrs {
		if _, ok := rec.rr.(R); ok {
			recs = append(recs, rec)
		}
	}
	slices.SortStableFunc(recs, func(a, b record) int { return cmp.Compare(a.rr.Pref(), b.rr.Pref()) })
	recs = recs[:min(len(recs), MaxRecords)]
	out := make([]T, 0, len(recs))
	for _, rec := range recs {
		out = append(out, conv(rec, rec.rr.(R)))
	}
	return out
}

// extract follows the CNAME chain from qname through answers and returns
// the final owner and its records of type typ, decoded. Records for any
// other owner are ignored, so unrelated answer data cannot leak in. CNAME
// and LP targets must be host names (isHostname): names from the wire are
// later printed and queried, so control bytes and the like are refused.
func extract(qname string, typ dnsmessage.Type, answers []dnsmessage.Resource) (string, []record, error) {
	owner := qname
	for range MaxCNAME + 1 {
		var (
			out  []record
			next string
		)
		for _, a := range answers {
			if a.Header.Class != dnsmessage.ClassINET || !sameName(a.Header.Name.String(), owner) {
				continue
			}
			switch a.Header.Type {
			case typ:
				rec, err := decode(a, owner)
				if err != nil {
					return "", nil, err
				}
				out = append(out, rec)
			case dnsmessage.TypeCNAME:
				if c, ok := a.Body.(*dnsmessage.CNAMEResource); ok {
					if !isHostname(c.CNAME.String()) {
						return "", nil, fmt.Errorf("%w: CNAME target at %s is not a host name", ErrMalformed, owner)
					}
					next = c.CNAME.String()
				}
			}
		}
		if len(out) > 0 || next == "" {
			return owner, out, nil
		}
		owner = next
	}
	return owner, nil, nil
}

// decode unpacks a, an ILNP record owned by owner. An LP target must be a
// host name.
func decode(a dnsmessage.Resource, owner string) (record, error) {
	typ := a.Header.Type
	u, ok := a.Body.(*dnsmessage.UnknownResource)
	if !ok {
		return record{}, fmt.Errorf("%w: %v record parsed as %T", ErrMalformed, typ, a.Body)
	}
	rr, err := dnsrr.Unpack(*u)
	if err != nil {
		return record{}, fmt.Errorf("%w: %v record at %s: %w", ErrMalformed, typ, owner, err)
	}
	if lp, ok := rr.(dnsrr.LPResource); ok && !isHostname(lp.FQDN.String()) {
		return record{}, fmt.Errorf("%w: LP target at %s is not a host name", ErrMalformed, owner)
	}
	return record{owner: a.Header.Name.String(), ttl: a.Header.TTL, rr: rr}, nil
}

// dnsError maps an exchange error for name to a *net.DNSError.
func (l *lookup) dnsError(name string, err error) error {
	var de *net.DNSError
	if errors.As(err, &de) {
		return de
	}
	e := &net.DNSError{Err: err.Error(), Name: l.host, UnwrapErr: err}
	if name != l.host {
		e.Err = fmt.Sprintf("%s (querying %s)", e.Err, name)
	}
	var ne net.Error
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		e.IsTimeout = true
	case errors.Is(err, context.Canceled):
	case errors.As(err, &ne) && ne.Timeout():
		e.IsTimeout = true
		e.IsTemporary = true
	case errors.Is(err, errServer):
		e.IsTemporary = true
	}
	return e
}
