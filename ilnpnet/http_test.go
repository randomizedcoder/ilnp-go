package ilnpnet

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
	"github.com/randomizedcoder/ilnp-go/resolver"
)

// certFor returns a self-signed certificate for names and a pool trusting it.
func certFor(t *testing.T, names ...string) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: names[0]},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	for _, name := range names {
		if ip := net.ParseIP(name); ip != nil {
			tmpl.IPAddresses = append(tmpl.IPAddresses, ip)
		} else {
			tmpl.DNSNames = append(tmpl.DNSNames, name)
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key, Leaf: leaf}, pool
}

// TestHTTPTransport drives net/http through Dialer.DialContext. A strict
// ILNP attempt is faked by connecting to the test server, so the I-LV the
// Dialer chose and the TLS name the client verified are both visible.
func TestHTTPTransport(t *testing.T) {
	dns := dnstest.NewServer(t, handler())
	r := &resolver.Resolver{Config: &resolver.Config{Servers: []string{dns.Addr}, Ndots: 1, Timeout: 2 * time.Second, Attempts: 1}}
	viaDNS := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
		var d net.Dialer
		return d.DialContext(ctx, network, dns.Addr)
	}}

	var (
		mu       sync.Mutex
		hosts    []string
		sniNames []string
	)
	for _, tc := range []struct {
		id, class, description string
		host                   string
		// certNames are the names the server's certificate covers.
		certNames []string
		fallback  bool
		// attempts are the strict I-LV attempts, in order.
		attempts []string
		expected func(error) bool
	}{
		{
			id: "GO-005/correct", class: "positive", description: "ILNP connection verifies the hostname, not the I-LV",
			host: "node.ilnp.test", certNames: []string{"node.ilnp.test"},
			attempts: []string{n10},
		},
		{
			id: "GO-005/wrong-name", class: "negative", description: "ILNP connection rejects a certificate for another name",
			host: "node.ilnp.test", certNames: []string{"other.ilnp.test"},
			attempts: []string{n10},
			expected: func(err error) bool {
				var h x509.HostnameError
				return errors.As(err, &h)
			},
		},
		{
			id: "GO-005/address-only", class: "negative", description: "certificate for the I-LV address alone is rejected",
			host: "node.ilnp.test", certNames: []string{n10},
			attempts: []string{n10},
			expected: func(err error) bool {
				var h x509.HostnameError
				return errors.As(err, &h)
			},
		},
		{
			description: "fallback keeps the hostname for TLS",
			host:        "web.ilnp.test", certNames: []string{"web.ilnp.test"},
			fallback: true,
		},
		{
			description: "fallback rejects a certificate for another name",
			host:        "web.ilnp.test", certNames: []string{"other.ilnp.test"},
			fallback: true,
			expected: func(err error) bool {
				var h x509.HostnameError
				return errors.As(err, &h)
			},
		},
		{
			description: "strict dialer does not downgrade a non-ILNP host",
			host:        "web.ilnp.test", certNames: []string{"web.ilnp.test"},
			expected: func(err error) bool { return errors.Is(err, ErrNotILNP) },
		},
	} {
		name := tc.id
		if name == "" {
			name = tc.description
		}
		t.Run(name, func(t *testing.T) {
			if tc.id != "" {
				t.Logf("%s (%s), expected SNI %q, HTTP success %t", tc.description, tc.class, tc.host, tc.expected == nil)
			}
			mu.Lock()
			hosts, sniNames = nil, nil
			mu.Unlock()
			cert, pool := certFor(t, tc.certNames...)
			srv := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				mu.Lock()
				hosts = append(hosts, req.Host)
				mu.Unlock()
				_, _ = io.WriteString(w, "ok")
			}))
			srv.TLS = &tls.Config{
				Certificates: []tls.Certificate{cert},
				GetConfigForClient: func(h *tls.ClientHelloInfo) (*tls.Config, error) {
					mu.Lock()
					sniNames = append(sniNames, h.ServerName)
					mu.Unlock()
					return nil, nil
				},
			}
			srv.StartTLS()
			t.Cleanup(srv.Close)
			target := srv.Listener.Addr().String()
			_, port, _ := net.SplitHostPort(target)

			var attempts []string
			d := &Dialer{Resolver: r}
			if tc.fallback {
				d.Fallback = &net.Dialer{Resolver: viaDNS}
			}
			d.dial = func(ctx context.Context, addr netip.AddrPort, size int) (net.Conn, Info, error) {
				mu.Lock()
				attempts = append(attempts, addr.Addr().String())
				mu.Unlock()
				if p := fmt.Sprint(addr.Port()); p != port {
					return nil, Info{}, fmt.Errorf("dialled port %s, expected %s", p, port)
				}
				var nd net.Dialer
				c, err := nd.DialContext(ctx, "tcp", target)
				return c, Info{NonceSize: size, Peer: addr.Addr()}, err
			}
			client := &http.Client{Transport: &http.Transport{
				DialContext:     d.DialContext,
				TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS13},
			}}
			t.Cleanup(client.CloseIdleConnections)

			url := "https://" + net.JoinHostPort(tc.host, port) + "/"
			resp, err := client.Get(url)
			if resp != nil {
				body, _ := io.ReadAll(resp.Body)
				_ = resp.Body.Close()
				if err == nil && string(body) != "ok" {
					t.Fatalf("body %q", body)
				}
			}
			switch {
			case tc.expected == nil && err != nil:
				t.Fatalf("GET %s: %v", url, err)
			case tc.expected != nil && (err == nil || !tc.expected(err)):
				t.Fatalf("GET %s = %v; not the expected error", url, err)
			}

			mu.Lock()
			defer mu.Unlock()
			if strings.Join(attempts, ",") != strings.Join(tc.attempts, ",") {
				t.Fatalf("strict attempts %v, expected %v", attempts, tc.attempts)
			}
			// Every TLS handshake the server saw named the host, never an
			// address; a refused dial reaches no handshake at all.
			for _, n := range sniNames {
				if n != tc.host {
					t.Fatalf("SNI %q, expected %q", n, tc.host)
				}
			}
			if tc.id != "" && len(sniNames) != 1 {
				t.Fatalf("expected one handshake, got SNI %v", sniNames)
			}
			if tc.expected != nil && len(hosts) != 0 {
				t.Fatalf("HTTP reached handler after a rejected connection: %v", hosts)
			}
			if tc.expected == nil {
				if len(sniNames) == 0 {
					t.Fatal("no TLS handshake reached the server")
				}
				if want := net.JoinHostPort(tc.host, port); len(hosts) != 1 || hosts[0] != want {
					t.Fatalf("Host headers %v, expected [%s]", hosts, want)
				}
			}
		})
	}
}
