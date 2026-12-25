package ilnpnet_test

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/randomizedcoder/ilnp-go/ilnpnet"
)

// An http.Client whose connections use ILNPv6 where the host publishes NID
// and L64 records and the kernel supports it, and ordinary TCP otherwise.
// TLS still verifies the URL's hostname, never the I-LV address. Leave
// Fallback nil to refuse any host that cannot be reached over ILNPv6.
func ExampleDialer_http() {
	d := &ilnpnet.Dialer{
		Timeout:  10 * time.Second,
		Fallback: &net.Dialer{Timeout: 10 * time.Second},
	}
	client := &http.Client{Transport: &http.Transport{DialContext: d.DialContext}}
	_ = client // client.Get("https://node.example/")
}

// An HTTP server that accepts only ILNPv6 clients on the node's I-LV.
// Serve ordinary IPv6 clients from a second listener on another port.
func ExampleListenConfig() {
	lc := &ilnpnet.ListenConfig{
		OnReject: func(remote net.Addr, err error) { log.Printf("rejected %v: %v", remote, err) },
	}
	l, err := lc.Listen(context.Background(), "tcp6", "[2001:db8:1140:1000:14:4fff:ff20:ee64]:8443")
	if err != nil {
		log.Print(err) // errors.Is(err, errors.ErrUnsupported) without an ILNP kernel
		return
	}
	defer l.Close()
	_ = &http.Server{ReadHeaderTimeout: 10 * time.Second} // .ServeTLS(l, cert, key)
}
