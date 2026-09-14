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
	KindICMP CheckKind = "icmp"
)

// CheckKinds lists every supported kind.
var CheckKinds = []CheckKind{KindHTTP, KindTCP, KindICMP}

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

	return "", fmt.Errorf("unknown check kind %q (supported: %s)", s, strings.Join(names, ", "))
}
