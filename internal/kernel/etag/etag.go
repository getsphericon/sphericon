// Package etag is the ETag of a resource of the external API (ADR 0222): its Revision in double
// quotes (`"3"`). It is the one place the format is written and read, so the ETag an answer carries
// and the If-Match a conditional write names cannot drift apart.
package etag

import (
	"strconv"
	"strings"
)

// Of is the ETag of a resource at revision.
func Of(revision int64) string {
	return `"` + strconv.FormatInt(revision, 10) + `"`
}

// Revision is the Revision the ETag names, and false for a value that is no ETag of this API (a weak
// one, a list, `*`, an unquoted number, a revision below 1).
func Revision(etag string) (int64, bool) {
	quoted, ok := strings.CutPrefix(etag, `"`)
	digits, closed := strings.CutSuffix(quoted, `"`)
	revision, err := strconv.ParseInt(digits, 10, 64)
	return revision, ok && closed && err == nil && revision >= 1
}
