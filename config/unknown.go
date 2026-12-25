package config

import (
	"os"
	"regexp"
	"slices"
	"strings"
)

// readElsewhere are the variables under our prefix that Load does not read and that may still stand in
// an Instance's environment: the environment's name, the image tag of compose.yaml, and what the
// Analytics store, a process of its own, reads from an environment it may share with the app.
var readElsewhere = []string{
	EnvVar,
	"SPHERICON_VERSION",
	"SPHERICON_ANALYTICS_STORE_ADDR",
	"SPHERICON_ANALYTICS_STORE_DIR",
	"SPHERICON_ANALYTICS_STORE_MAX_OPEN_FILES",
	"SPHERICON_ANALYTICS_STORE_MEMORY_LIMIT",
	"SPHERICON_ANALYTICS_STORE_SWEEP",
	"SPHERICON_ANALYTICS_STORE_THREADS",
}

// serviceLink matches the variables Kubernetes adds to every container for a Service named `sphericon` or
// `sphericon-…`, such as SPHERICON_SERVICE_HOST and SPHERICON_PORT_3000_TCP_ADDR.
var serviceLink = regexp.MustCompile(`_SERVICE_(HOST|PORT)|_PORT(_\d+_(TCP|UDP|SCTP)(_|$)|$)`)

// UnknownVariables are the names in the process environment, sorted, that carry our prefix and that
// nothing reads: a typo, or a variable a release removed or renamed.
func UnknownVariables() []string {
	known := append(Variables(), readElsewhere...)
	var unknown []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "SPHERICON_") && !slices.Contains(known, name) && !serviceLink.MatchString(name) {
			unknown = append(unknown, name)
		}
	}
	slices.Sort(unknown)
	return unknown
}
