package resolver

import (
	"bufio"
	"errors"
	"io"
	"io/fs"
	"net"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Defaults applied by ReadConfig, and by a Resolver to zero Config fields.
const (
	DefaultNdots    = 1
	DefaultTimeout  = 5 * time.Second
	DefaultAttempts = 2

	maxNdots    = 15
	maxTimeout  = 30 * time.Second
	maxAttempts = 5
)

// Config is the subset of resolv.conf(5) the resolver uses.
type Config struct {
	// Servers are "host:port" addresses, tried in order.
	Servers []string
	// Search holds absolute domain suffixes, each ending in ".".
	Search []string
	// Ndots is the dot count at or above which a name is tried as-is
	// before the search list. Zero tries every name as-is first.
	Ndots int
	// Timeout bounds one query to one server; zero means DefaultTimeout.
	Timeout time.Duration
	// Attempts is how many rounds of Servers to try; zero means
	// DefaultAttempts.
	Attempts int
}

// defaultServers mirrors the standard library's fallback when resolv.conf
// names no server.
var defaultServers = []string{"127.0.0.1:53", "[::1]:53"}

// ReadConfig parses a resolv.conf(5) file. A missing file yields the
// defaults, as with the standard library.
func ReadConfig(path string) (*Config, error) {
	f, err := os.Open(path) //nolint:gosec // reading the resolver config path is the point
	if errors.Is(err, fs.ErrNotExist) {
		return defaultConfig(), nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return ParseConfig(f)
}

func defaultConfig() *Config {
	return &Config{
		Servers:  append([]string(nil), defaultServers...),
		Ndots:    DefaultNdots,
		Timeout:  DefaultTimeout,
		Attempts: DefaultAttempts,
	}
}

// ParseConfig parses resolv.conf(5) text: nameserver, domain, search and
// the ndots, timeout and attempts options. Unknown lines are ignored; out of
// range option values are clamped as glibc does.
func ParseConfig(r io.Reader) (*Config, error) {
	c := defaultConfig()
	c.Servers = nil
	s := bufio.NewScanner(r)
	for s.Scan() {
		line := s.Text()
		if i := strings.IndexAny(line, "#;"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "nameserver":
			// glibc reads at most 3 servers.
			if len(c.Servers) < 3 {
				if _, err := netip.ParseAddr(f[1]); err == nil {
					c.Servers = append(c.Servers, net.JoinHostPort(f[1], "53"))
				}
			}
		case "domain":
			c.Search = []string{absolute(f[1])}
		case "search":
			c.Search = c.Search[:0:0]
			for _, d := range f[1:] {
				if d != "." {
					c.Search = append(c.Search, absolute(d))
				}
			}
		case "options":
			for _, o := range f[1:] {
				k, v, ok := strings.Cut(o, ":")
				if !ok {
					continue
				}
				n, err := strconv.Atoi(v)
				if err != nil || n < 0 {
					continue
				}
				switch k {
				case "ndots":
					c.Ndots = min(n, maxNdots)
				case "timeout":
					// Clamp before scaling: a huge n would overflow.
					c.Timeout = time.Duration(min(max(n, 1), int(maxTimeout/time.Second))) * time.Second
				case "attempts":
					c.Attempts = min(max(n, 1), maxAttempts)
				}
			}
		}
	}
	if err := s.Err(); err != nil {
		return nil, err
	}
	if len(c.Servers) == 0 {
		c.Servers = append([]string(nil), defaultServers...)
	}
	return c, nil
}

func absolute(d string) string {
	if strings.HasSuffix(d, ".") {
		return d
	}
	return d + "."
}

// recheckInterval is how long a read of resolv.conf is used before the
// file is checked for changes, as in the standard library.
const recheckInterval = 5 * time.Second

// confFile caches a parsed resolv.conf and reloads it when the file
// changes. A host that moves to a new network often gets new DNS servers,
// so a long-lived process must not keep the first servers it read.
//
// The file is checked at most once per recheckInterval. It is read again
// when its modification time or size differs from the last read, or when
// it was removed or recreated. A failed read is returned, and retried on
// the next check.
type confFile struct {
	path string
	now  func() time.Time

	mu      sync.Mutex
	checked time.Time
	stat    fileStamp
	conf    *Config // nil before the first read and after a failed one
	err     error
}

// fileStamp identifies one version of a file. A missing file has the zero
// stamp.
type fileStamp struct {
	mtime time.Time
	size  int64
}

func stampOf(path string) fileStamp {
	fi, err := os.Stat(path)
	if err != nil {
		return fileStamp{}
	}
	return fileStamp{mtime: fi.ModTime(), size: fi.Size()}
}

func (f *confFile) get() (*Config, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := f.now()
	// The first call (checked is the zero time), or a clock that went
	// backwards, forces a check. A failed read is kept until the next one.
	if since := now.Sub(f.checked); since >= 0 && since < recheckInterval {
		return f.conf, f.err
	}
	f.checked = now
	st := stampOf(f.path)
	if f.conf != nil && st == f.stat {
		return f.conf, nil
	}
	f.conf, f.err = ReadConfig(f.path)
	f.stat = st
	return f.conf, f.err
}

// systemConfig returns /etc/resolv.conf, reloaded when it changes.
var systemConfig = (&confFile{path: "/etc/resolv.conf", now: time.Now}).get

// withDefaults returns c with zero Timeout and Attempts filled in.
func (c Config) withDefaults() Config {
	if c.Timeout <= 0 {
		c.Timeout = DefaultTimeout
	}
	if c.Attempts <= 0 {
		c.Attempts = DefaultAttempts
	}
	return c
}

// nameList returns the absolute names to try for host, in order, following
// the standard library's search and ndots rules. It returns nil for a name
// that cannot be a DNS name.
func (c Config) nameList(host string) []string {
	if !validName(host) {
		return nil
	}
	if strings.HasSuffix(host, ".") {
		return []string{host}
	}
	asIs := strings.Count(host, ".") >= c.Ndots
	fqdn := host + "."
	var names []string
	if asIs {
		names = append(names, fqdn)
	}
	for _, s := range c.Search {
		if n := fqdn + s; validName(n) {
			names = append(names, n)
		}
	}
	if !asIs {
		names = append(names, fqdn)
	}
	return names
}

// validName reports whether name is a usable host name: see isHostname.
// It vets user input; isHostname vets names taken from replies.
func validName(name string) bool { return isHostname(name) }

// isHostname reports whether name, with or without the final dot, is a
// host name as the standard library's isDomainName accepts: labels of 1
// to 63 bytes of letters, digits, '_' and '-', no label starting or ending
// with '-', at most 253 bytes without the final dot, and not the root.
func isHostname(name string) bool {
	name = strings.TrimSuffix(name, ".")
	if name == "" || len(name) > 253 {
		return false
	}
	for l := range strings.SplitSeq(name, ".") {
		if l == "" || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
			return false
		}
		for i := range len(l) {
			c := l[i]
			ok := 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_' || c == '-'
			if !ok {
				return false
			}
		}
	}
	return true
}
