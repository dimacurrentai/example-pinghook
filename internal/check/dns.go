package check

import (
	"context"
	"fmt"
	"net"
)

// checkDNS is up when the name resolves to at least one address. It uses the
// system resolver, so it tests what the host running pinghook would see.
func checkDNS(ctx context.Context, name string) error {
	addrs, err := net.DefaultResolver.LookupHost(ctx, name)
	if err != nil {
		return err
	}
	if len(addrs) == 0 {
		return fmt.Errorf("no addresses for %s", name)
	}
	return nil
}
