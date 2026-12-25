package resolver

import (
	"context"
	"errors"
	"maps"
	"net"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// overlapZone adds to testZone nodes whose LP fan-out the overlap tests
// hold open.
var overlapZone = slices.Concat(testZone, []dnsmessage.Resource{
	// Four LP targets: eight distinct fan-out queries, twice
	// parallelQueries.
	nidRR("fan.ilnp.test.", 10, nid1),
	lpRR("fan.ilnp.test.", 10, "f1.ilnp.test."),
	lpRR("fan.ilnp.test.", 20, "f2.ilnp.test."),
	lpRR("fan.ilnp.test.", 30, "f3.ilnp.test."),
	lpRR("fan.ilnp.test.", 40, "f4.ilnp.test."),
	l64RR("f1.ilnp.test.", 10, "2001:db8:f001:0"),
	l64RR("f2.ilnp.test.", 10, "2001:db8:f002:0"),
	l64RR("f3.ilnp.test.", 10, "2001:db8:f003:0"),
	l64RR("f4.ilnp.test.", 10, "2001:db8:f004:0"),

	// Three LPs to one target, in two spellings: six fan-out calls, two
	// queries.
	nidRR("shared.ilnp.test.", 10, nid1),
	lpRR("shared.ilnp.test.", 10, "tgt.ilnp.test."),
	lpRR("shared.ilnp.test.", 20, "TGT.ilnp.test."),
	lpRR("shared.ilnp.test.", 30, "tgt.ilnp.test."),
	l64RR("tgt.ilnp.test.", 10, "2001:db8:7000:0"),

	// The most preferred LP target fails; f1 and f2 follow it.
	nidRR("failfan.ilnp.test.", 10, nid1),
	lpRR("failfan.ilnp.test.", 10, "failing.ilnp.test."),
	lpRR("failfan.ilnp.test.", 20, "f1.ilnp.test."),
	lpRR("failfan.ilnp.test.", 30, "f2.ilnp.test."),
})

// gateGrace is how long a gate stays shut after openAt queries are held,
// so that a lookup running more than openAt at once shows it.
const gateGrace = 20 * time.Millisecond

// gate is a Handler wrapper that holds queries for chosen names until it
// opens, counting how many it holds at once and how often each name is
// asked.
type gate struct {
	next dnstest.Handler
	// hold reports whether queries for name (lower case) are held.
	hold func(name string) bool
	// openAt, when nonzero, opens the gate gateGrace after that many
	// queries are held at once. Otherwise only release opens it.
	openAt int
	// onHeld, when set, is called with the number held after each new
	// hold.
	onHeld func(held int)

	open     chan struct{}
	openOnce sync.Once

	mu      sync.Mutex
	held    int
	maxHeld int
	asked   map[string]int
}

func newGate(next dnstest.Handler, hold func(string) bool, openAt int) *gate {
	return &gate{next: next, hold: hold, openAt: openAt, open: make(chan struct{}), asked: make(map[string]int)}
}

func (g *gate) release() { g.openOnce.Do(func() { close(g.open) }) }

func (g *gate) handle(network string, req dnsmessage.Message) dnstest.Reply {
	name := strings.ToLower(req.Questions[0].Name.String())
	g.mu.Lock()
	g.asked[name]++
	hold := g.hold(name)
	n := 0
	if hold {
		g.held++
		g.maxHeld = max(g.maxHeld, g.held)
		n = g.held
	}
	g.mu.Unlock()
	if hold {
		if g.openAt > 0 && n == g.openAt {
			time.AfterFunc(gateGrace, g.release)
		}
		if g.onHeld != nil {
			g.onHeld(n)
		}
		<-g.open
		g.mu.Lock()
		g.held--
		g.mu.Unlock()
	}
	return g.next(network, req)
}

func (g *gate) stats() (maxHeld int, asked map[string]int) {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.maxHeld, maps.Clone(g.asked)
}

// lookupGoroutines lists goroutines still inside a lookup.
func lookupGoroutines() []string {
	buf := make([]byte, 1<<20)
	buf = buf[:runtime.Stack(buf, true)]
	var out []string
	for g := range strings.SplitSeq(string(buf), "\n\n") {
		if strings.Contains(g, "resolver.(*lookup)") || strings.Contains(g, "resolver.(*Resolver)") {
			out = append(out, g)
		}
	}
	return out
}

// checkNoLookupGoroutines fails if a lookup goroutine outlives its
// LookupILNP call. A context.AfterFunc callback may still be finishing,
// so it waits a little.
func checkNoLookupGoroutines(t *testing.T) {
	t.Helper()
	var left []string
	for range 100 {
		if left = lookupGoroutines(); len(left) == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Errorf("%d lookup goroutines left after LookupILNP returned:\n%s", len(left), strings.Join(left, "\n\n"))
}

// TestLookupILNPOverlap holds LP target queries open so that the fan-out
// runs them together: the parallelQueries bound, callers waiting on one
// shared query, and a failure, cancellation or deadline arriving while
// queries are in flight.
func TestLookupILNPOverlap(t *testing.T) {
	isF := func(n string) bool {
		return slices.Contains([]string{"f1.ilnp.test.", "f2.ilnp.test.", "f3.ilnp.test.", "f4.ilnp.test."}, n)
	}
	isTgt := func(n string) bool { return n == "tgt.ilnp.test." }
	tests := []struct {
		description string
		host        string
		hold        func(string) bool
		// openAt opens the gate once that many are held; zero keeps it
		// shut until the lookup has returned.
		openAt int
		// cancelAt cancels the caller once that many are held.
		cancelAt int
		// deadline, when nonzero, is the caller's deadline from now.
		deadline time.Duration

		expected        []string
		expectedMaxHeld int
		// expectedAsked lists how often names were asked; names not
		// listed are not checked.
		expectedAsked   map[string]int
		expectedErr     error
		expectedTimeout bool
		expectedTemp    bool
	}{
		{
			description: "fan-out runs parallelQueries at a time",
			host:        "fan.ilnp.test",
			hold:        isF,
			openAt:      parallelQueries,
			expected: []string{
				"name fan.ilnp.test.",
				"NID 10 " + nid1,
				"LP 10 f1.ilnp.test. [L64 10 2001:0db8:f001:0000]",
				"LP 20 f2.ilnp.test. [L64 10 2001:0db8:f002:0000]",
				"LP 30 f3.ilnp.test. [L64 10 2001:0db8:f003:0000]",
				"LP 40 f4.ilnp.test. [L64 10 2001:0db8:f004:0000]",
			},
			expectedMaxHeld: parallelQueries,
			// L64 and L32 for each target.
			expectedAsked: map[string]int{"f1.ilnp.test.": 2, "f2.ilnp.test.": 2, "f3.ilnp.test.": 2, "f4.ilnp.test.": 2},
		},
		{
			description: "LPs sharing a target wait on one query per type",
			host:        "shared.ilnp.test",
			hold:        isTgt,
			openAt:      2,
			expected: []string{
				"name shared.ilnp.test.",
				"NID 10 " + nid1,
				"LP 10 tgt.ilnp.test. [L64 10 2001:0db8:7000:0000]",
				"LP 20 TGT.ilnp.test. [L64 10 2001:0db8:7000:0000]",
				"LP 30 tgt.ilnp.test. [L64 10 2001:0db8:7000:0000]",
			},
			expectedMaxHeld: 2,
			expectedAsked:   map[string]int{"tgt.ilnp.test.": 2},
		},
		{
			description: "first failure cancels held queries and launches no more",
			host:        "failfan.ilnp.test",
			hold:        isF,
			// failing's L64 and L32 SERVFAIL at once; the first to fail
			// may cancel the other before it is sent. f2's queries are
			// the fifth and sixth calls, never started.
			expectedAsked: map[string]int{"f2.ilnp.test.": 0},
			expectedErr:   errServer,
			expectedTemp:  true,
		},
		{
			description:     "caller cancels while callers wait on a shared query",
			host:            "shared.ilnp.test",
			hold:            isTgt,
			cancelAt:        2,
			expectedMaxHeld: 2,
			expectedAsked:   map[string]int{"tgt.ilnp.test.": 2},
			expectedErr:     context.Canceled,
		},
		{
			description:     "caller deadline passes during the fan-out",
			host:            "fan.ilnp.test",
			hold:            isF,
			deadline:        200 * time.Millisecond,
			expectedMaxHeld: parallelQueries,
			expectedErr:     context.DeadlineExceeded,
			expectedTimeout: true,
		},
	}
	zone := dnstest.Zone(overlapZone)
	failing := func(network string, req dnsmessage.Message) dnstest.Reply {
		if sameName(req.Questions[0].Name.String(), "failing.ilnp.test.") {
			return dnstest.Reply{Msg: dnstest.ReplyTo(req, dnsmessage.RCodeServerFailure)}
		}
		return zone(network, req)
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.deadline != 0 {
				ctx, cancel = context.WithTimeout(ctx, tt.deadline)
				defer cancel()
			}
			g := newGate(failing, tt.hold, tt.openAt)
			if tt.cancelAt > 0 {
				g.onHeld = func(n int) {
					if n >= tt.cancelAt {
						cancel()
					}
				}
			}
			r, _ := newResolver(t, g.handle)
			// Cleanups run last first: open the gate before the
			// server's Close waits for held Handlers.
			t.Cleanup(g.release)

			start := time.Now()
			set, err := r.LookupILNP(ctx, tt.host)
			elapsed := time.Since(start)
			g.release()

			// The per-query timeout is 2s: a lookup that waited for a
			// held query to time out has not stopped it.
			if elapsed > time.Second {
				t.Errorf("lookup took %v", elapsed)
			}
			checkNoLookupGoroutines(t)
			maxHeld, asked := g.stats()
			if maxHeld != tt.expectedMaxHeld && tt.expectedMaxHeld != 0 {
				t.Errorf("%d queries held at once, expected %d", maxHeld, tt.expectedMaxHeld)
			}
			for name, n := range tt.expectedAsked {
				if asked[name] != n {
					t.Errorf("%s asked %d times, expected %d", name, asked[name], n)
				}
			}
			if tt.expectedErr == nil {
				if err != nil {
					t.Fatal(err)
				}
				if got := summary(set); !reflect.DeepEqual(got, tt.expected) {
					t.Errorf("got %q, expected %q", got, tt.expected)
				}
				return
			}
			var de *net.DNSError
			if !errors.As(err, &de) {
				t.Fatalf("got %T %v, expected *net.DNSError", err, err)
			}
			if !errors.Is(err, tt.expectedErr) {
				t.Errorf("got %v, expected errors.Is %v", err, tt.expectedErr)
			}
			if de.IsTimeout != tt.expectedTimeout || de.IsTemporary != tt.expectedTemp {
				t.Errorf("timeout %v temporary %v, expected %v and %v", de.IsTimeout, de.IsTemporary, tt.expectedTimeout, tt.expectedTemp)
			}
			if !reflect.DeepEqual(set, RecordSet{}) {
				t.Errorf("failed lookup returned records %q", summary(set))
			}
		})
	}
}

// TestLookupILNPCancelIsolated runs two lookups on one Resolver, both held
// on the same target, and cancels one: the other must still succeed, as
// each lookup has its own cache and contexts.
func TestLookupILNPCancelIsolated(t *testing.T) {
	g := newGate(dnstest.Zone(overlapZone), func(n string) bool { return n == "tgt.ilnp.test." }, 0)
	cancelled, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Two queries (L64, L32) held per lookup.
	g.onHeld = func(n int) {
		if n >= 4 {
			cancel()
		}
	}
	r, _ := newResolver(t, g.handle)
	t.Cleanup(g.release)

	var (
		wg      sync.WaitGroup
		errA    error
		setB    RecordSet
		errB    error
		doneA   = make(chan struct{})
		timeout = time.After(time.Second)
	)
	wg.Go(func() {
		defer close(doneA)
		_, errA = r.LookupILNP(cancelled, "shared.ilnp.test")
	})
	wg.Go(func() { setB, errB = r.LookupILNP(context.Background(), "shared.ilnp.test") })
	select {
	case <-doneA:
	case <-timeout:
		t.Error("cancelled lookup did not return")
	}
	g.release()
	wg.Wait()

	if !errors.Is(errA, context.Canceled) {
		t.Errorf("cancelled lookup: got %v, expected context.Canceled", errA)
	}
	if errB != nil {
		t.Fatalf("other lookup: %v", errB)
	}
	expected := []string{
		"name shared.ilnp.test.",
		"NID 10 " + nid1,
		"LP 10 tgt.ilnp.test. [L64 10 2001:0db8:7000:0000]",
		"LP 20 TGT.ilnp.test. [L64 10 2001:0db8:7000:0000]",
		"LP 30 tgt.ilnp.test. [L64 10 2001:0db8:7000:0000]",
	}
	if got := summary(setB); !reflect.DeepEqual(got, expected) {
		t.Errorf("other lookup: got %q, expected %q", got, expected)
	}
	checkNoLookupGoroutines(t)
}
