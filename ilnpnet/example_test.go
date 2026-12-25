package ilnpnet_test

import (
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
