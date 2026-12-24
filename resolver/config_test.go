package resolver

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestParseConfig(t *testing.T) {
	def := Config{Servers: defaultServers, Ndots: DefaultNdots, Timeout: DefaultTimeout, Attempts: DefaultAttempts}
	with := func(f func(*Config)) Config {
		c := def
		c.Servers = append([]string(nil), def.Servers...)
		f(&c)
		return c
	}
	tests := []struct {
		description string
		input       string
		expected    Config
	}{
		{
			description: "empty file gives defaults",
			input:       "",
			expected:    def,
		},
		{
			description: "IPv4 and IPv6 nameservers get port 53",
			input:       "nameserver 192.0.2.1\nnameserver 2001:db8::1\n",
			expected:    with(func(c *Config) { c.Servers = []string{"192.0.2.1:53", "[2001:db8::1]:53"} }),
		},
		{
			description: "at most three nameservers, as glibc",
			input:       "nameserver 192.0.2.1\nnameserver 192.0.2.2\nnameserver 192.0.2.3\nnameserver 192.0.2.4\n",
			expected:    with(func(c *Config) { c.Servers = []string{"192.0.2.1:53", "192.0.2.2:53", "192.0.2.3:53"} }),
		},
		{
			description: "nameserver that is not an IP address is skipped",
			input:       "nameserver dns.example\nnameserver 192.0.2.1\n",
			expected:    with(func(c *Config) { c.Servers = []string{"192.0.2.1:53"} }),
		},
		{
			description: "search suffixes made absolute, root dropped",
			input:       "search ilnp.test example.org. .\n",
			expected:    with(func(c *Config) { c.Search = []string{"ilnp.test.", "example.org."} }),
		},
		{
			description: "later search replaces earlier domain",
			input:       "domain a.test\nsearch b.test\n",
			expected:    with(func(c *Config) { c.Search = []string{"b.test."} }),
		},
		{
			description: "later domain replaces earlier search",
			input:       "search b.test c.test\ndomain a.test\n",
			expected:    with(func(c *Config) { c.Search = []string{"a.test."} }),
		},
		{
			description: "options parsed",
			input:       "options ndots:3 timeout:2 attempts:4 rotate edns0\n",
			expected: with(func(c *Config) {
				c.Ndots, c.Timeout, c.Attempts = 3, 2*time.Second, 4
			}),
		},
		{
			description: "options clamped at upper bounds",
			input:       "options ndots:99 timeout:99 attempts:99\n",
			expected: with(func(c *Config) {
				c.Ndots, c.Timeout, c.Attempts = maxNdots, maxTimeout, maxAttempts
			}),
		},
		{
			description: "timeout too large for time.Duration clamps, not overflows",
			input:       "options timeout:9223372036854775807\n",
			expected:    with(func(c *Config) { c.Timeout = maxTimeout }),
		},
		{
			description: "zero timeout and attempts clamp to one, ndots zero allowed",
			input:       "options ndots:0 timeout:0 attempts:0\n",
			expected: with(func(c *Config) {
				c.Ndots, c.Timeout, c.Attempts = 0, time.Second, 1
			}),
		},
		{
			description: "malformed and negative options ignored",
			input:       "options ndots:x timeout:-1 attempts\n",
			expected:    def,
		},
		{
			description: "comments with # and ; stripped",
			input:       "# comment\nnameserver 192.0.2.1 # trailing\n; other\nsearch a.test;b.test\n",
			expected: with(func(c *Config) {
				c.Servers = []string{"192.0.2.1:53"}
				c.Search = []string{"a.test."}
			}),
		},
		{
			description: "unknown and short lines ignored",
			input:       "sortlist 192.0.2.0/24\nnameserver\nlookup file bind\n",
			expected:    def,
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			got, err := ParseConfig(strings.NewReader(tt.input))
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(*got, tt.expected) {
				t.Errorf("got %+v, expected %+v", *got, tt.expected)
			}
		})
	}
}

func TestReadConfigMissingFile(t *testing.T) {
	c, err := ReadConfig(filepath.Join(t.TempDir(), "absent"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(c.Servers, defaultServers) || c.Ndots != DefaultNdots {
		t.Errorf("got %+v, expected defaults", c)
	}
}

func TestNameList(t *testing.T) {
	long := strings.Repeat("a", 63)
	tests := []struct {
		description string
		host        string
		search      []string
		ndots       int
		expected    []string
	}{
		{
			description: "rooted name is used alone",
			host:        "node.ilnp.test.",
			search:      []string{"x.test."},
			ndots:       1,
			expected:    []string{"node.ilnp.test."},
		},
		{
			description: "fewer dots than ndots: search first, then as-is",
			host:        "node",
			search:      []string{"ilnp.test.", "x.test."},
			ndots:       1,
			expected:    []string{"node.ilnp.test.", "node.x.test.", "node."},
		},
		{
			description: "dots equal to ndots: as-is first",
			host:        "node.ilnp",
			search:      []string{"test."},
			ndots:       1,
			expected:    []string{"node.ilnp.", "node.ilnp.test."},
		},
		{
			description: "ndots zero: single label tried as-is first",
			host:        "node",
			search:      []string{"ilnp.test."},
			ndots:       0,
			expected:    []string{"node.", "node.ilnp.test."},
		},
		{
			description: "no search list",
			host:        "node",
			ndots:       1,
			expected:    []string{"node."},
		},
		{
			description: "suffix that makes the name too long is skipped",
			host:        long + "." + long + "." + long,
			search:      []string{long + ".", "t."},
			ndots:       5,
			expected:    []string{long + "." + long + "." + long + ".t.", long + "." + long + "." + long + "."},
		},
		{
			description: "empty host",
			host:        "",
			expected:    nil,
		},
		{
			description: "root alone",
			host:        ".",
			expected:    nil,
		},
		{
			description: "empty label",
			host:        "node..test",
			expected:    nil,
		},
		{
			description: "64-byte label",
			host:        long + "a.test",
			expected:    nil,
		},
		{
			description: "254-byte name",
			host:        strings.Repeat("a.", 127) + "a",
			expected:    nil,
		},
		{
			description: "253-byte name accepted",
			host:        strings.Repeat("a.", 126) + "a",
			ndots:       1,
			expected:    []string{strings.Repeat("a.", 126) + "a."},
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			c := Config{Search: tt.search, Ndots: tt.ndots}
			if got := c.nameList(tt.host); !reflect.DeepEqual(got, tt.expected) {
				t.Errorf("got %q, expected %q", got, tt.expected)
			}
		})
	}
}
