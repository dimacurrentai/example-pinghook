package check

import (
	"fmt"
	"strings"
)

// CheckKind says how a target is probed. Config files use the string values.
type CheckKind string

const (
	KindHTTP CheckKind = "http"
	KindTCP  CheckKind = "tcp"
	KindDNS  CheckKind = "dns"
)

// CheckKinds lists every supported kind.
var CheckKinds = []CheckKind{KindHTTP, KindTCP, KindDNS}

// ParseCheckKind turns a config value into a CheckKind. Unknown values are an
// error on purpose: a typo must stop the daemon at startup instead of
// silently turning a check off.
func ParseCheckKind(s string) (CheckKind, error) {
	names := make([]string, 0, len(CheckKinds))
	for _, k := range CheckKinds {
		if string(k) == s {
			return k, nil
		}
		names = append(names, string(k))
	}

	if s == "icmp" {
		return "", fmt.Errorf("check kind %q was removed: it needs raw sockets, and so root (see docs/decisions.md, ADR-003); use tcp or http instead", s)
	}

	return "", fmt.Errorf("unknown check kind %q (supported: %s)", s, strings.Join(names, ", "))
}
