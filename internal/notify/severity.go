package notify

import (
	"fmt"
	"strings"
)

// Severity says how loudly a target's state changes are reported. Config
// files use the string values.
type Severity string

const (
	SeverityInfo Severity = "info"
	SeverityWarn Severity = "warn"
	SeverityPage Severity = "page"
)

// Severities lists every supported severity, quietest first.
var Severities = []Severity{SeverityInfo, SeverityWarn, SeverityPage}

// ParseSeverity turns a config value into a Severity. Unknown values are an
// error on purpose, same as for check kinds.
func ParseSeverity(s string) (Severity, error) {
	names := make([]string, 0, len(Severities))
	for _, v := range Severities {
		if string(v) == s {
			return v, nil
		}
		names = append(names, string(v))
	}
	return "", fmt.Errorf("unknown severity %q (supported: %s)", s, strings.Join(names, ", "))
}

// Immediate reports whether an alert at this severity is sent the moment a
// target changes state. Only page is: it means wake someone up. warn alerts
// are batched, and info alerts are only logged.
func (s Severity) Immediate() bool {
	return s == SeverityPage
}
