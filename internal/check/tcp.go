package check

import (
	"context"
	"net"
)

// checkTCP is up when a connection to host:port opens.
func checkTCP(ctx context.Context, addr string) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return err
	}
	return conn.Close()
}
