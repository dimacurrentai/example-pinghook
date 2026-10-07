package check

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
)

// checkICMP sends one echo request and waits for any reply. It needs a raw
// socket, so it only works as root (or with CAP_NET_RAW).
func checkICMP(ctx context.Context, host string) error {
	var d net.Dialer
	conn, err := d.DialContext(ctx, "ip4:icmp", host)

	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("icmp needs root or CAP_NET_RAW: %w", err)
		}
		return err
	}

	defer conn.Close()
	if dl, ok := ctx.Deadline(); ok {
		conn.SetDeadline(dl)
	}
	msg := []byte{8, 0, 0, 0, 0, 1, 0, 1} // echo request, id 1, seq 1
	cs := checksum(msg)
	msg[2], msg[3] = byte(cs>>8), byte(cs)
	if _, err := conn.Write(msg); err != nil {
		return err
	}
	buf := make([]byte, 128)
	_, err = conn.Read(buf)
	return err
}

func checksum(b []byte) uint16 {
	var sum uint32
	for i := 0; i+1 < len(b); i += 2 {
		sum += uint32(b[i])<<8 | uint32(b[i+1])
	}
	if len(b)%2 == 1 {
		sum += uint32(b[len(b)-1]) << 8
	}
	for sum>>16 != 0 {
		sum = sum&0xffff + sum>>16
	}
	return ^uint16(sum)
}
