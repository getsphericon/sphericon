package logging

import (
	"regexp"
	"slices"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// secretPathPrefixes are the routes where everything after the prefix is the credential: the
// signed tracking, unsubscribe and confirm tokens, the short link token and the ingest hook key.
var secretPathPrefixes = append(slices.Clone(paths.LinkPrefixes), paths.Hooks)

// secretSegment is the routes of the site API and of the app's pages where one segment is the
// credential: what precedes it is captured, what follows it stays. The test beside this file fails
// on a contract path or a page with a credential parameter that no pattern here covers.
var secretSegment = regexp.MustCompile(`^(` +
	paths.Site + `/(?:confirmations|preferences|invitations|join-links)/|` +
	paths.Site + `/workspaces/[^/]+/(?:csv-exports|contact-imports/[^/]+/report)/|` +
	`/(?:invitations|join)/)[^/]+`)

// RedactedPath is the request path as it may appear in a log line or a span: the credential in it
// is replaced, the rest is kept.
func RedactedPath(path string) string {
	for _, prefix := range secretPathPrefixes {
		if strings.HasPrefix(path, prefix) {
			return prefix + "{redacted}"
		}
	}
	return secretSegment.ReplaceAllString(path, "${1}{redacted}")
}
