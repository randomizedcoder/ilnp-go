// Command ilnp-lookup prints the ILNP DNS records of a host (RFC 6742) and
// the ILNPv6 identifier-locator vectors they describe.
//
// Usage:
//
//	ilnp-lookup [flags] host
//
// With no -server it uses the servers and search list in /etc/resolv.conf.
// Against the repository's test server:
//
//	nix run path:.#dns-test-server &
//	ilnp-lookup -server 127.0.0.1:5353 mobile.ilnp.test
//
// Exit status is 0 on success, 1 when the lookup fails or finds an
// incomplete node, and 2 for a usage error.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/signal"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/randomizedcoder/ilnp-go/resolver"
)

// version is set at build time with -ldflags "-X main.version=…".
var version = "dev"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("ilnp-lookup", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(stderr, "usage: ilnp-lookup [flags] host\n\nflags:\n")
		fs.PrintDefaults()
	}
	var (
		servers  = fs.String("server", "", "comma-separated DNS servers, host or host:port (default: /etc/resolv.conf)")
		search   = fs.String("search", "", "comma-separated search domains, used with -server (default: none)")
		ndots    = fs.Int("ndots", resolver.DefaultNdots, "dots needed to try a name as-is first, used with -server")
		timeout  = fs.Duration("timeout", resolver.DefaultTimeout, "per-query timeout, used with -server")
		attempts = fs.Int("attempts", resolver.DefaultAttempts, "rounds over the servers, used with -server")
		maxLP    = fs.Int("maxlp", resolver.DefaultMaxLP, "LP records to follow; 0 or negative for none")
		noAddl   = fs.Bool("noadditional", false, "query L64, L32 and LP even when the NID reply's additional section has them")
		total    = fs.Duration("deadline", 30*time.Second, "overall lookup deadline")
		asJSON   = fs.Bool("json", false, "print JSON")
		showVer  = fs.Bool("version", false, "print the version and exit")
	)
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if *showVer {
		fmt.Fprintln(stdout, "ilnp-lookup", version)
		return 0
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	host := fs.Arg(0)

	r := &resolver.Resolver{MaxLP: *maxLP, IgnoreAdditional: *noAddl}
	if *maxLP == 0 {
		r.MaxLP = -1
	}
	if *servers != "" {
		cfg := &resolver.Config{Ndots: *ndots, Timeout: *timeout, Attempts: *attempts}
		for s := range strings.SplitSeq(*servers, ",") {
			if s = strings.TrimSpace(s); s == "" {
				continue
			}
			if _, _, err := net.SplitHostPort(s); err != nil {
				s = net.JoinHostPort(strings.Trim(s, "[]"), "53")
			}
			cfg.Servers = append(cfg.Servers, s)
		}
		for d := range strings.SplitSeq(*search, ",") {
			if d = strings.TrimSpace(d); d != "" {
				cfg.Search = append(cfg.Search, strings.TrimSuffix(d, ".")+".")
			}
		}
		r.Config = cfg
	}

	ctx, cancel := context.WithTimeout(ctx, *total)
	defer cancel()
	set, err := r.LookupILNP(ctx, host)
	if *asJSON {
		out := struct {
			resolver.RecordSet
			Candidates []resolver.Candidate `json:"candidates"`
			Error      string               `json:"error,omitempty"`
		}{RecordSet: set, Candidates: set.Candidates()}
		if err != nil {
			out.Error = err.Error()
		}
		enc := json.NewEncoder(stdout)
		enc.SetIndent("", "  ")
		if encErr := enc.Encode(out); encErr != nil {
			fmt.Fprintln(stderr, "ilnp-lookup:", encErr)
			return 1
		}
	} else if set.Name != "" {
		printText(stdout, set)
	}
	if err != nil {
		fmt.Fprintln(stderr, "ilnp-lookup:", err)
		return 1
	}
	return 0
}

// printText writes set in zone-file-like columns, LP targets' locators
// indented under their LP, then the ILNPv6 candidates.
func printText(w io.Writer, set resolver.RecordSet) {
	tw := tabwriter.NewWriter(w, 0, 4, 1, ' ', 0)
	row := func(indent, owner string, ttl uint32, typ string, pref uint16, value any) {
		fmt.Fprintf(tw, "%s%s\t%d\t%s\t%d\t%v\n", indent, owner, ttl, typ, pref, value)
	}
	for _, n := range set.NIDs {
		row("", n.Owner, n.TTL, "NID", n.Preference, n.NodeID)
	}
	for _, l := range set.L64s {
		row("", l.Owner, l.TTL, "L64", l.Preference, l.Locator)
	}
	for _, l := range set.L32s {
		row("", l.Owner, l.TTL, "L32", l.Preference, l.Locator)
	}
	for _, p := range set.LPs {
		row("", p.Owner, p.TTL, "LP", p.Preference, p.Target)
		for _, l := range p.L64s {
			row("  ", l.Owner, l.TTL, "L64", l.Preference, l.Locator)
		}
		for _, l := range p.L32s {
			row("  ", l.Owner, l.TTL, "L32", l.Preference, l.Locator)
		}
	}
	_ = tw.Flush()

	cands := set.Candidates()
	if len(cands) == 0 {
		return
	}
	fmt.Fprintf(w, "\n;; ILNPv6 candidates for %s\n", set.Name)
	for _, c := range cands {
		via := ""
		if c.Via != "" {
			via = fmt.Sprintf(" via LP %d %s", c.LPPreference, c.Via)
		}
		fmt.Fprintf(w, "%v\t; L64 %d, NID %d%s\n", c.ILV, c.LocatorPreference, c.NIDPreference, via)
	}
}
