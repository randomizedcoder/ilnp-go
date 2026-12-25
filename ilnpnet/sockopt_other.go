//go:build !linux

package ilnpnet

import (
	"context"
	"net"
	"net/netip"
)

func dialStrict(context.Context, netip.AddrPort, int) (net.Conn, Info, error) {
	return nil, Info{}, ErrUnsupported
}

// ConnInfo reports the ILNP state of a connection from a Dialer. Only
// Linux supports ILNP, so here it returns ErrUnsupported.
func ConnInfo(net.Conn) (Info, error) { return Info{}, ErrUnsupported }
