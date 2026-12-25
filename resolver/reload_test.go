package resolver

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// fakeClock is a settable clock for confFile.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

var epoch = time.Date(2026, 12, 25, 0, 0, 0, 0, time.UTC)

// reloadStep changes the file and the clock, then calls get.
type reloadStep struct {
	// after advances the clock before the call; negative moves it back.
	after time.Duration
	// write, when set, replaces the file. mtime is its modification time
	// as an offset from epoch.
	write *string
	mtime time.Duration
	// remove deletes the file; dir replaces it with a directory, which
	// fails to read.
	remove, dir bool
}

func text(s string) *string { return &s }

const (
	confA = "nameserver 192.0.2.1\n"
	confB = "nameserver 192.0.2.2\n"
	// confC is confA's length, to test a change that keeps the size.
	confC = "nameserver 192.0.2.3\n"
)

// reloadResult is what one get returned.
type reloadResult struct {
	servers []string // nil when err is set
	err     string   // substring of the error, "" for none
	// reread is whether the returned *Config is new since the last call.
	reread bool
}

func TestConfFileReload(t *testing.T) {
	a := []string{"192.0.2.1:53"}
	b := []string{"192.0.2.2:53"}
	c := []string{"192.0.2.3:53"}
	tests := []struct {
		description string
		initial     *string // nil: no file at the start
		steps       []reloadStep
		expected    []reloadResult
	}{
		{
			description: "first call reads the file",
			initial:     text(confA),
			steps:       []reloadStep{{}},
			expected:    []reloadResult{{servers: a, reread: true}},
		},
		{
			description: "unchanged file is not read again after the interval",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval}, {after: time.Hour}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: a}, {servers: a}},
		},
		{
			description: "change just inside the interval is not seen",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval - time.Nanosecond, write: text(confB), mtime: time.Second}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: a}},
		},
		{
			description: "change is seen once the interval has passed",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval, write: text(confB), mtime: time.Second}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: b, reread: true}},
		},
		{
			description: "change hidden inside the interval is seen at the next check",
			initial:     text(confA),
			steps: []reloadStep{
				{},
				{after: time.Second, write: text(confB), mtime: time.Second},
				{after: recheckInterval - time.Second},
			},
			expected: []reloadResult{{servers: a, reread: true}, {servers: a}, {servers: b, reread: true}},
		},
		{
			description: "a check restarts the interval",
			initial:     text(confA),
			steps: []reloadStep{
				{},
				{after: recheckInterval},
				{after: recheckInterval - time.Nanosecond, write: text(confB), mtime: time.Second},
				{after: time.Nanosecond},
			},
			expected: []reloadResult{{servers: a, reread: true}, {servers: a}, {servers: a}, {servers: b, reread: true}},
		},
		{
			description: "same size with a new modification time is read again",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval, write: text(confC), mtime: time.Second}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: c, reread: true}},
		},
		{
			description: "new size with the same modification time is read again",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval, write: text(confA + "nameserver 192.0.2.2\n")}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: append(slices.Clone(a), b...), reread: true}},
		},
		{
			description: "same size and modification time is taken as unchanged",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval, write: text(confC)}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: a}},
		},
		{
			description: "removed file gives the defaults",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: recheckInterval, remove: true}, {after: recheckInterval}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: defaultServers, reread: true}, {servers: defaultServers}},
		},
		{
			description: "file created after a missing start is read",
			steps:       []reloadStep{{}, {after: recheckInterval, write: text(confB)}},
			expected:    []reloadResult{{servers: defaultServers, reread: true}, {servers: b, reread: true}},
		},
		{
			description: "read error is returned, then retried and recovered",
			initial:     text(confA),
			steps: []reloadStep{
				{},
				{after: recheckInterval, dir: true},
				{after: recheckInterval},
				{after: time.Second, write: text(confB), mtime: time.Second},
				{after: recheckInterval - time.Second},
			},
			expected: []reloadResult{
				{servers: a, reread: true},
				{err: "is a directory"},
				{err: "is a directory"},
				{err: "is a directory"}, // fixed, but the error is kept until the next check
				{servers: b, reread: true},
			},
		},
		{
			description: "clock moved back forces a check",
			initial:     text(confA),
			steps:       []reloadStep{{}, {after: -time.Second, write: text(confB), mtime: time.Second}},
			expected:    []reloadResult{{servers: a, reread: true}, {servers: b, reread: true}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "resolv.conf")
			if tt.initial != nil {
				writeConf(t, path, *tt.initial, 0)
			}
			clock := &fakeClock{t: epoch}
			f := &confFile{path: path, now: clock.now}
			var last *Config
			for i, st := range tt.steps {
				clock.t = clock.t.Add(st.after)
				switch {
				case st.remove:
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
				case st.dir:
					if err := os.Remove(path); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(path, 0o700); err != nil {
						t.Fatal(err)
					}
				case st.write != nil:
					if fi, err := os.Stat(path); err == nil && fi.IsDir() {
						if err := os.Remove(path); err != nil {
							t.Fatal(err)
						}
					}
					writeConf(t, path, *st.write, st.mtime)
				}
				conf, err := f.get()
				got := reloadResult{}
				if err != nil {
					got.err = err.Error()
				} else {
					got.servers = conf.Servers
					got.reread = conf != last
					last = conf
				}
				want := tt.expected[i]
				if want.err != "" {
					if !strings.Contains(got.err, want.err) {
						t.Fatalf("step %d: error %q, expected it to contain %q", i, got.err, want.err)
					}
					continue
				}
				if got.err != "" || !slices.Equal(got.servers, want.servers) || got.reread != want.reread {
					t.Fatalf("step %d: got %+v, expected %+v", i, got, want)
				}
			}
		})
	}
}

// writeConf writes s to path with a modification time of epoch+mtime.
func writeConf(t *testing.T, path, s string, mtime time.Duration) {
	t.Helper()
	if err := os.WriteFile(path, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
	m := epoch.Add(mtime)
	if err := os.Chtimes(path, m, m); err != nil {
		t.Fatal(err)
	}
}

// TestResolverUsesReloadedServers checks the whole path: a zero-Config
// Resolver sends its next lookup to the servers of a rewritten
// resolv.conf, as after a host moves to another network.
func TestResolverUsesReloadedServers(t *testing.T) {
	zone := dnstest.Zone(testZone)
	before := dnstest.NewServer(t, zone)
	after := dnstest.NewServer(t, zone)
	path := filepath.Join(t.TempDir(), "resolv.conf")
	writeConf(t, path, confA, 0)
	clock := &fakeClock{t: epoch}
	f := &confFile{path: path, now: clock.now}
	saved := systemConfig
	systemConfig = f.get
	t.Cleanup(func() { systemConfig = saved })

	// resolv.conf names port 53, so route its addresses to the test servers.
	route := map[string]string{"192.0.2.1:53": before.Addr, "192.0.2.2:53": after.Addr}
	r := &Resolver{Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
		target, ok := route[address]
		if !ok {
			t.Errorf("dial to unexpected server %s", address)
			target = address
		}
		var d net.Dialer
		return d.DialContext(ctx, network, target)
	}}

	tests := []struct {
		description string
		after       time.Duration
		write       *string
		expected    string // the one server this lookup reached
	}{
		{description: "first lookup uses the first server", expected: "before"},
		{description: "rewrite inside the interval still uses it", after: time.Second, write: text(confB), expected: "before"},
		{description: "after the interval the new server is used", after: recheckInterval, expected: "after"},
	}
	for _, tt := range tests {
		clock.t = clock.t.Add(tt.after)
		if tt.write != nil {
			writeConf(t, path, *tt.write, time.Second)
		}
		b0, a0 := before.Queries(), after.Queries()
		if _, err := r.LookupILNP(context.Background(), "node.ilnp.test."); err != nil {
			t.Fatalf("%s: %v", tt.description, err)
		}
		var reached []string
		if before.Queries() > b0 {
			reached = append(reached, "before")
		}
		if after.Queries() > a0 {
			reached = append(reached, "after")
		}
		if !slices.Equal(reached, []string{tt.expected}) {
			t.Fatalf("%s: reached %v, expected only %s", tt.description, reached, tt.expected)
		}
	}
}
