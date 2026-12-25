package resolver

import (
	"context"
	"errors"
	"net"
	"os"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/randomizedcoder/ilnp-go/internal/dnstest"
)

// failingUDP is a UDP connection whose reads fail at once with readErr,
// after calling onRead. A socket deadline error that arrives before the
// context's own timer has fired, as happens when the two deadlines are the
// same instant, looks exactly like this.
type failingUDP struct {
	*net.UDPConn
	onRead  func()
	readErr error
}

func (c failingUDP) Read([]byte) (int, error) {
	if c.onRead != nil {
		c.onRead()
	}
	return 0, &net.OpError{Op: "read", Net: "udp", Err: c.readErr}
}

// TestDeadlineAttribution checks which deadline a socket timeout is blamed
// on. The socket deadline is the earlier of the caller's deadline and the
// per-query timeout, so the error must follow whichever of those binds,
// not whether the context has noticed yet.
func TestDeadlineAttribution(t *testing.T) {
	tests := []struct {
		description string
		// parent, when nonzero, is the caller's deadline from now.
		parent  time.Duration
		timeout time.Duration
		readErr error
		// cancel cancels the caller's context inside the read.
		cancel bool

		expectedDials     int32
		expectedErr       error
		expectedTimeout   bool
		expectedTemporary bool
	}{
		{
			description: "caller deadline binds: not retried, DeadlineExceeded",
			parent:      time.Hour, timeout: 2 * time.Hour, readErr: os.ErrDeadlineExceeded,
			expectedDials: 1, expectedErr: context.DeadlineExceeded, expectedTimeout: true,
		},
		{
			description: "per-query timeout binds: retried, temporary timeout",
			timeout:     time.Hour, readErr: os.ErrDeadlineExceeded,
			expectedDials: 2, expectedTimeout: true, expectedTemporary: true,
		},
		{
			description: "per-query timeout binds under a later caller deadline: retried",
			parent:      2 * time.Hour, timeout: time.Hour, readErr: os.ErrDeadlineExceeded,
			expectedDials: 2, expectedTimeout: true, expectedTemporary: true,
		},
		{
			description: "caller cancels during the read: Canceled, not retried",
			timeout:     time.Hour, readErr: os.ErrDeadlineExceeded, cancel: true,
			expectedDials: 1, expectedErr: context.Canceled,
		},
		{
			description: "connection refused: retried, not a timeout",
			timeout:     time.Hour, readErr: syscall.ECONNREFUSED,
			expectedDials: 2, expectedErr: syscall.ECONNREFUSED,
		},
	}
	s := dnstest.NewServer(t, func(string, dnsmessage.Message) dnstest.Reply { return dnstest.Reply{Drop: true} })
	for _, tt := range tests {
		t.Run(tt.description, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			if tt.parent != 0 {
				ctx, cancel = context.WithTimeout(context.Background(), tt.parent)
			}
			defer cancel()
			var dials atomic.Int32
			r := &Resolver{
				Config: &Config{Servers: []string{s.Addr}, Ndots: 1, Timeout: tt.timeout, Attempts: 2},
				Dial: func(ctx context.Context, _, address string) (net.Conn, error) {
					dials.Add(1)
					var d net.Dialer
					c, err := d.DialContext(ctx, "udp", address)
					if err != nil {
						return nil, err
					}
					fc := failingUDP{UDPConn: c.(*net.UDPConn), readErr: tt.readErr}
					if tt.cancel {
						fc.onRead = cancel
					}
					return fc, nil
				},
			}
			_, err := r.LookupILNP(ctx, "node.ilnp.test")
			var de *net.DNSError
			if !errors.As(err, &de) {
				t.Fatalf("got %T %v, expected *net.DNSError", err, err)
			}
			if got := dials.Load(); got != tt.expectedDials {
				t.Errorf("dials = %d, expected %d", got, tt.expectedDials)
			}
			if tt.expectedErr != nil && !errors.Is(err, tt.expectedErr) {
				t.Errorf("got %v, expected errors.Is %v", err, tt.expectedErr)
			}
			if de.IsTimeout != tt.expectedTimeout || de.IsTemporary != tt.expectedTemporary {
				t.Errorf("timeout/temporary = %v/%v, expected %v/%v (%v)",
					de.IsTimeout, de.IsTemporary, tt.expectedTimeout, tt.expectedTemporary, err)
			}
		})
	}
}
