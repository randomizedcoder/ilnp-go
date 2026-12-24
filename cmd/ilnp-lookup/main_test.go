package main

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go"
	"github.com/randomizedcoder/ilnp-go/dnsrr"
	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

func zone(t *testing.T) []dnsmessage.Resource {
	t.Helper()
	nid, _ := ilnp.ParseNodeID("0014:4fff:ff20:ee64")
	l1, _ := ilnp.ParseLocator64("2001:db8:1140:1000")
	l2, _ := ilnp.ParseLocator64("2001:db8:8140:8000")
	v4, _ := ilnp.ParseLocator32("192.0.2.1")
	rr := func(name string, r dnsrr.Resource) dnsmessage.Resource {
		u, err := r.Pack()
		if err != nil {
			t.Fatal(err)
		}
		return dnstest.RR(name, 60, &u)
	}
	return []dnsmessage.Resource{
		rr("node.ilnp.test.", dnsrr.NIDResource{Preference: 10, NodeID: nid}),
		rr("node.ilnp.test.", dnsrr.L64Resource{Preference: 10, Locator: l1}),
		rr("node.ilnp.test.", dnsrr.L32Resource{Preference: 10, Locator: v4}),
		rr("mobile.ilnp.test.", dnsrr.NIDResource{Preference: 10, NodeID: nid}),
		rr("mobile.ilnp.test.", dnsrr.LPResource{Preference: 10, FQDN: dnsmessage.MustNewName("site.ilnp.test.")}),
		rr("site.ilnp.test.", dnsrr.L64Resource{Preference: 10, Locator: l2}),
		rr("noloc.ilnp.test.", dnsrr.NIDResource{Preference: 10, NodeID: nid}),
	}
}

func TestRun(t *testing.T) {
	srv := dnstest.NewServer(t, dnstest.Zone(zone(t)))
	tests := []struct {
		description    string
		args           []string
		expected       int
		expectedStdout string
		expectedStderr string
	}{
		{
			description: "node: records and candidate",
			args:        []string{"-server", srv.Addr, "node.ilnp.test"},
			expected:    0,
			expectedStdout: "node.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64\n" +
				"node.ilnp.test. 60 L64 10 2001:0db8:1140:1000\n" +
				"node.ilnp.test. 60 L32 10 192.0.2.1\n" +
				"\n;; ILNPv6 candidates for node.ilnp.test.\n" +
				"2001:db8:1140:1000:14:4fff:ff20:ee64\t; L64 10, NID 10\n",
		},
		{
			description: "search list and LP",
			args:        []string{"-server", srv.Addr, "-search", "ilnp.test", "mobile"},
			expected:    0,
			expectedStdout: "mobile.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64\n" +
				"mobile.ilnp.test. 60 LP  10 site.ilnp.test.\n" +
				"  site.ilnp.test. 60 L64 10 2001:0db8:8140:8000\n" +
				"\n;; ILNPv6 candidates for mobile.ilnp.test.\n" +
				"2001:db8:8140:8000:14:4fff:ff20:ee64\t; L64 10, NID 10 via LP 10 site.ilnp.test.\n",
		},
		{
			description:    "maxlp 0 follows no LP: incomplete node",
			args:           []string{"-server", srv.Addr, "-maxlp", "0", "mobile.ilnp.test"},
			expected:       1,
			expectedStdout: "mobile.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64\n",
			expectedStderr: "ILNP node has no locators",
		},
		{
			description:    "NID only prints the NID and fails",
			args:           []string{"-server", srv.Addr, "noloc.ilnp.test"},
			expected:       1,
			expectedStdout: "noloc.ilnp.test. 60 NID 10 0014:4fff:ff20:ee64\n",
			expectedStderr: "ILNP node has no locators",
		},
		{
			description:    "NXDOMAIN",
			args:           []string{"-server", srv.Addr, "absent.ilnp.test"},
			expected:       1,
			expectedStderr: "no such host",
		},
		{
			description:    "no host",
			args:           []string{"-server", srv.Addr},
			expected:       2,
			expectedStderr: "usage: ilnp-lookup",
		},
		{
			description:    "two hosts",
			args:           []string{"a", "b"},
			expected:       2,
			expectedStderr: "usage: ilnp-lookup",
		},
		{
			description:    "unknown flag",
			args:           []string{"-bogus", "a"},
			expected:       2,
			expectedStderr: "flag provided but not defined",
		},
		{
			description:    "help",
			args:           []string{"-h"},
			expected:       0,
			expectedStderr: "usage: ilnp-lookup",
		},
		{
			description:    "version",
			args:           []string{"-version"},
			expected:       0,
			expectedStdout: "ilnp-lookup dev\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			got := run(context.Background(), tt.args, &stdout, &stderr)
			if got != tt.expected {
				t.Errorf("exit %d, expected %d; stderr %q", got, tt.expected, stderr.String())
			}
			if stdout.String() != tt.expectedStdout {
				t.Errorf("stdout\n%q\nexpected\n%q", stdout.String(), tt.expectedStdout)
			}
			if !strings.Contains(stderr.String(), tt.expectedStderr) {
				t.Errorf("stderr %q, expected to contain %q", stderr.String(), tt.expectedStderr)
			}
		})
	}
}

func TestRunJSON(t *testing.T) {
	srv := dnstest.NewServer(t, dnstest.Zone(zone(t)))
	tests := []struct {
		description string
		host        string
		expected    int
		expectedILV []string
		expectedErr bool
	}{
		{description: "complete node", host: "mobile.ilnp.test", expected: 0, expectedILV: []string{"2001:db8:8140:8000:14:4fff:ff20:ee64"}},
		{description: "incomplete node carries error", host: "noloc.ilnp.test", expected: 1, expectedErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if got := run(context.Background(), []string{"-json", "-server", srv.Addr, tt.host}, &stdout, &stderr); got != tt.expected {
				t.Fatalf("exit %d, expected %d", got, tt.expected)
			}
			var out struct {
				Name       string                         `json:"name"`
				NIDs       []struct{ NodeID ilnp.NodeID } `json:"nids"`
				Candidates []struct {
					ILV string `json:"ilv"`
				} `json:"candidates"`
				Error string `json:"error"`
			}
			if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
				t.Fatalf("%v in %s", err, stdout.String())
			}
			if out.Name != tt.host+"." || len(out.NIDs) != 1 || out.NIDs[0].NodeID.String() != "0014:4fff:ff20:ee64" {
				t.Errorf("name/NIDs %q %+v", out.Name, out.NIDs)
			}
			var ilvs []string
			for _, c := range out.Candidates {
				ilvs = append(ilvs, c.ILV)
			}
			if strings.Join(ilvs, ",") != strings.Join(tt.expectedILV, ",") {
				t.Errorf("candidates %q, expected %q", ilvs, tt.expectedILV)
			}
			if (out.Error != "") != tt.expectedErr {
				t.Errorf("error %q, expectedErr %v", out.Error, tt.expectedErr)
			}
		})
	}
}

func TestRunAdditional(t *testing.T) {
	// The server adds an L64 for node.ilnp.test, not in the zone, to its
	// NID reply's additional section.
	l, _ := ilnp.ParseLocator64("2001:db8:3140:3000")
	u, err := dnsrr.L64Resource{Preference: 30, Locator: l}.Pack()
	if err != nil {
		t.Fatal(err)
	}
	extra := dnstest.RR("node.ilnp.test.", 60, &u)
	z := dnstest.Zone(zone(t))
	srv := dnstest.NewServer(t, func(network string, req dnsmessage.Message) dnstest.Reply {
		reply := z(network, req)
		if req.Questions[0].Type == dnsrr.TypeNID {
			reply.Msg.Additionals = append(reply.Msg.Additionals, extra)
		}
		return reply
	})
	tests := []struct {
		description string
		args        []string
		expected    string
	}{
		{
			description: "additional L64 is used",
			args:        []string{"-server", srv.Addr, "node.ilnp.test"},
			expected:    "node.ilnp.test. 60 L64 30 2001:0db8:3140:3000\n",
		},
		{
			description: "-noadditional queries the L64s",
			args:        []string{"-server", srv.Addr, "-noadditional", "node.ilnp.test"},
			expected:    "node.ilnp.test. 60 L64 10 2001:0db8:1140:1000\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			if rc := run(context.Background(), tt.args, &stdout, &stderr); rc != 0 {
				t.Fatalf("exit %d, stderr %q", rc, stderr.String())
			}
			if !strings.Contains(stdout.String(), tt.expected) {
				t.Errorf("stdout %q, expected it to contain %q", stdout.String(), tt.expected)
			}
		})
	}
}
