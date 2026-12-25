package resolver

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/dnsrr"
)

// ednsSize is the UDP payload size advertised in EDNS(0): the DNS Flag Day
// 2020 value, which avoids IP fragmentation on common paths.
const ednsSize = 1232

// response is the part of a DNS reply the lookup uses: its ILNP and CNAME
// records (readSection).
type response struct {
	rcode   dnsmessage.RCode
	answers []dnsmessage.Resource
	// additionals is the additional section, or nil when it (or the
	// authority section before it) does not parse: it is only a hint
	// (RFC 6742 §3.1), so a bad one does not fail the reply.
	additionals []dnsmessage.Resource
}

// errServer marks a reply that tells the client to try another server:
// SERVFAIL, REFUSED, FORMERR, NOTIMP or an unexpected RCODE.
var errServer = errors.New("server misbehaving")

// errMismatch marks a reply that does not answer our query.
var errMismatch = errors.New("response does not match query")

// exchange asks the configured servers for name and typ until one gives a
// usable answer (NOERROR or NXDOMAIN). Transport errors and server failures
// move on to the next server; the last error is returned if all fail.
func (r *Resolver) exchange(ctx context.Context, cfg Config, name string, typ dnsmessage.Type) (response, error) {
	q := dnsmessage.Question{Name: dnsmessage.MustNewName(name), Type: typ, Class: dnsmessage.ClassINET}
	var last error
	for range cfg.Attempts {
		for _, server := range cfg.Servers {
			if err := ctx.Err(); err != nil {
				return response{}, err
			}
			resp, err := r.tryServer(ctx, cfg.Timeout, server, q)
			if err == nil {
				return resp, nil
			}
			// tryServer turns its own timeout into timeoutError, so a
			// context error here is the caller's, even if ctx has not
			// noticed its deadline yet.
			if ctx.Err() != nil || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
				return response{}, ctxErr(ctx, err)
			}
			last = err
		}
	}
	return response{}, last
}

// tryServer runs one query against one server over UDP, retrying over TCP
// when the UDP reply is truncated.
func (r *Resolver) tryServer(parent context.Context, timeout time.Duration, server string, q dnsmessage.Question) (response, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	id := newID()
	msg, err := buildQuery(id, q)
	if err != nil {
		return response{}, err
	}
	resp, truncated, err := r.roundTrip(ctx, "udp", server, id, q, msg)
	if err == nil && truncated {
		resp, _, err = r.roundTrip(ctx, "tcp", server, id, q, msg)
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, os.ErrDeadlineExceeded) {
		err = blameDeadline(parent, ctx)
	}
	return resp, err
}

// blameDeadline names the deadline behind a timeout of a query run under
// ctx, a per-query child of parent. The socket deadline is ctx's, the
// earlier of parent's deadline and the per-query timeout, and the socket
// can expire before either context's timer fires: compare the deadlines
// rather than ask parent.Err().
func blameDeadline(parent, ctx context.Context) error {
	if err := parent.Err(); err != nil {
		return err
	}
	pd, ok := parent.Deadline()
	if cd, _ := ctx.Deadline(); ok && !pd.After(cd) {
		return context.DeadlineExceeded
	}
	// The per-query timeout: retryable.
	return timeoutError{}
}

// timeoutError is a per-query timeout, as a net.Error.
type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func (r *Resolver) dial(ctx context.Context, network, server string) (net.Conn, error) {
	if r.Dial != nil {
		return r.Dial(ctx, network, server)
	}
	var d net.Dialer
	return d.DialContext(ctx, network, server)
}

func (r *Resolver) roundTrip(ctx context.Context, network, server string, id uint16, q dnsmessage.Question, msg []byte) (resp response, truncated bool, err error) {
	c, err := r.dial(ctx, network, server)
	if err != nil {
		return response{}, false, err
	}
	defer c.Close()
	if d, ok := ctx.Deadline(); ok {
		if err := c.SetDeadline(d); err != nil {
			return response{}, false, err
		}
	}
	// Unblock reads when ctx is cancelled before the deadline.
	stop := context.AfterFunc(ctx, func() { _ = c.SetDeadline(time.Unix(1, 0)) })
	defer stop()

	if _, ok := c.(net.PacketConn); ok {
		if _, err := c.Write(msg); err != nil {
			return response{}, false, err
		}
		// Read up to the largest datagram, not ednsSize: a server that
		// ignores EDNS must not yield a silently cut reply.
		buf := make([]byte, 65535)
		for {
			n, err := c.Read(buf)
			if err != nil {
				return response{}, false, ctxErr(ctx, err)
			}
			resp, truncated, err := parseResponse(buf[:n], id, q)
			if errors.Is(err, errMismatch) {
				// A stray or spoofed datagram; keep waiting for ours.
				continue
			}
			return resp, truncated, err
		}
	}

	out := binary.BigEndian.AppendUint16(make([]byte, 0, 2+len(msg)), uint16(len(msg))) //nolint:gosec // query is far below 64 KiB
	if _, err := c.Write(append(out, msg...)); err != nil {
		return response{}, false, ctxErr(ctx, err)
	}
	var l [2]byte
	if _, err := io.ReadFull(c, l[:]); err != nil {
		return response{}, false, ctxErr(ctx, err)
	}
	buf := make([]byte, binary.BigEndian.Uint16(l[:]))
	if _, err := io.ReadFull(c, buf); err != nil {
		return response{}, false, ctxErr(ctx, err)
	}
	return parseResponse(buf, id, q)
}

// ctxErr prefers the context's error, so a cancelled lookup reports
// cancellation rather than the I/O error it caused.
func ctxErr(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return err
}

func newID() uint16 {
	var b [2]byte
	_, _ = rand.Read(b[:])
	return binary.BigEndian.Uint16(b[:])
}

func buildQuery(id uint16, q dnsmessage.Question) ([]byte, error) {
	b := dnsmessage.NewBuilder(make([]byte, 2, 514), dnsmessage.Header{ID: id, RecursionDesired: true})
	b.EnableCompression()
	if err := b.StartQuestions(); err != nil {
		return nil, err
	}
	if err := b.Question(q); err != nil {
		return nil, err
	}
	if err := b.StartAdditionals(); err != nil {
		return nil, err
	}
	var opt dnsmessage.ResourceHeader
	if err := opt.SetEDNS0(ednsSize, dnsmessage.RCodeSuccess, false); err != nil {
		return nil, err
	}
	if err := b.OPTResource(opt, dnsmessage.OPTResource{}); err != nil {
		return nil, err
	}
	msg, err := b.Finish()
	if err != nil {
		return nil, err
	}
	return msg[2:], nil
}

// parseResponse checks that msg answers query id/q and returns its RCODE and
// answer section. A reply with a failure RCODE returns errServer.
func parseResponse(msg []byte, id uint16, q dnsmessage.Question) (response, bool, error) {
	var p dnsmessage.Parser
	h, err := p.Start(msg)
	if err != nil {
		return response{}, false, errMismatch
	}
	if h.ID != id || !h.Response {
		return response{}, false, errMismatch
	}
	got, err := p.Question()
	if err != nil || got.Type != q.Type || got.Class != q.Class || !sameName(got.Name.String(), q.Name.String()) {
		return response{}, false, errMismatch
	}
	if h.Truncated {
		return response{}, true, nil
	}
	switch h.RCode {
	case dnsmessage.RCodeSuccess, dnsmessage.RCodeNameError:
	default:
		return response{}, false, fmt.Errorf("%w: rcode %v", errServer, h.RCode)
	}
	if err := p.SkipAllQuestions(); err != nil {
		return response{}, false, fmt.Errorf("%w: %w", ErrMalformed, err)
	}
	answers, err := readSection(&p, p.AnswerHeader, p.SkipAnswer)
	if err != nil {
		return response{}, false, fmt.Errorf("%w: %w", ErrMalformed, err)
	}
	resp := response{rcode: h.RCode, answers: answers}
	if err := p.SkipAllAuthorities(); err == nil {
		if extra, err := readSection(&p, p.AdditionalHeader, p.SkipAdditional); err == nil {
			resp.additionals = extra
		}
	}
	return resp, false, nil
}

// readSection reads the ILNP and CNAME records of p's current section,
// using header and skip, p's methods for that section. ILNP records come
// back as UnknownResource with their raw RDATA for dnsrr to decode: also
// from an x/net whose dnsmessage parses them into typed bodies, as
// Parser.UnknownResource reads any type. Other records are skipped
// unparsed: the lookup never uses them, so a malformed one, of a type
// this module does not know, cannot fail the reply.
func readSection(p *dnsmessage.Parser, header func() (dnsmessage.ResourceHeader, error), skip func() error) ([]dnsmessage.Resource, error) {
	var out []dnsmessage.Resource
	for {
		h, err := header()
		if errors.Is(err, dnsmessage.ErrSectionDone) {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		var body dnsmessage.ResourceBody
		switch {
		case dnsrr.IsILNP(h.Type):
			u, err := p.UnknownResource()
			if err != nil {
				return nil, err
			}
			body = &u
		case h.Type == dnsmessage.TypeCNAME:
			c, err := p.CNAMEResource()
			if err != nil {
				return nil, err
			}
			body = &c
		default:
			if err := skip(); err != nil {
				return nil, err
			}
			continue
		}
		out = append(out, dnsmessage.Resource{Header: h, Body: body})
	}
}

// sameName compares DNS names with ASCII-only case folding (RFC 4343).
// strings.EqualFold folds Unicode too, which would match "k" with the
// Kelvin sign U+212A.
func sameName(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range len(a) {
		if lowerASCII(a[i]) != lowerASCII(b[i]) {
			return false
		}
	}
	return true
}

func lowerASCII(c byte) byte {
	if 'A' <= c && c <= 'Z' {
		return c + ('a' - 'A')
	}
	return c
}
