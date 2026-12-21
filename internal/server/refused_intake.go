package server

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// A request an intake path refuses before a module reads it (a body over its cap or with a NUL, a
// batch outside the contract's bounds, a field of the wrong shape) is counted here (ADR 0260): the
// Events it holds, received and refused as invalid, under the entry its path belongs to. The
// modules count the rest.

// entryOfRequest is the entry of the intake path a request is for; ok is false for any other.
func entryOfRequest(r *http.Request) (_ intakemetrics.Entry, ok bool) {
	if r.Method != http.MethodPost {
		return intakemetrics.Entry{}, false
	}
	switch r.URL.Path {
	case paths.Collect + "/events", paths.Collect + "/identify":
		return intakemetrics.TrackerEntry, true
	case paths.API + "/events":
		return intakemetrics.APIEntry, true
	}
	if name, found := strings.CutPrefix(r.URL.Path, paths.Sources); found && visitornamespace.ValidPlatformID(name) {
		return intakemetrics.SourceEntry, true
	}
	return intakemetrics.Entry{}, false
}

// entryOfOperation is the entry of an ogen operation that takes Events or an Identify; ok is false
// for any other.
func entryOfOperation(operation string) (_ intakemetrics.Entry, ok bool) {
	switch operation {
	case collectapi.CollectEventsCreateOperation, collectapi.CollectIdentifyCreateOperation:
		return intakemetrics.TrackerEntry, true
	case externalapi.EventsCreateOperation:
		return intakemetrics.APIEntry, true
	}
	return intakemetrics.Entry{}, false
}

type eventsKey struct{}

// withEventsOf is ctx marked with how many Events the body of the intake request r holds, which
// ogen's decoder consumes when it refuses the body: noNUL, which reads every body, marks it.
func withEventsOf(ctx context.Context, r *http.Request, raw []byte) context.Context {
	if entry, ok := entryOfRequest(r); !ok || entry == intakemetrics.SourceEntry {
		return ctx
	}
	return context.WithValue(ctx, eventsKey{}, eventsIn(raw))
}

// eventsOfRequest is how many Events the request ctx belongs to holds, fallback when its body
// was not read.
func eventsOfRequest(ctx context.Context, fallback int) int {
	if n, ok := ctx.Value(eventsKey{}).(int); ok {
		return n
	}
	return fallback
}

// countRefusedRequest counts the Events of the request r, whose body is raw (what was read of it),
// as refused as invalid. A body that is no batch holds one.
func countRefusedRequest(ctx context.Context, r *http.Request, raw []byte) {
	if entry, ok := entryOfRequest(r); ok {
		count := 1
		if entry != intakemetrics.SourceEntry {
			count = eventsIn(raw)
		}
		eventintake.Unread(ctx, entry, count)
	}
}

// eventsIn is how many Events a body holds: the length of its "events" array, and one for a body
// without one, one that is not JSON or one cut short.
func eventsIn(raw []byte) int {
	var batch struct {
		Events []json.RawMessage `json:"events"`
	}
	if json.Unmarshal(raw, &batch) != nil || len(batch.Events) == 0 {
		return 1
	}
	return len(batch.Events)
}
