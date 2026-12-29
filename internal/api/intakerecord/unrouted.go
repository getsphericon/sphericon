package intakerecord

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// collectRoutes finds the /collect operation a request is for: the contract's router.
type collectRoutes interface {
	FindPath(method string, u *url.URL) (collectapi.Route, bool)
}

// externalRoutes finds the /api operation a request is for.
type externalRoutes interface {
	FindPath(method string, u *url.URL) (externalapi.Route, bool)
}

// Unrouted counts the requests refused before the router (a NUL, a body over its cap or nested too
// deep). The zero value serves no surface with a contract and knows only the Event sources, which
// have none.
type Unrouted struct {
	collect  collectRoutes
	external externalRoutes
}

// NewUnrouted counts the requests for the operations collect and external find.
func NewUnrouted(collect collectRoutes, external externalRoutes) Unrouted {
	return Unrouted{collect: collect, external: external}
}

// Refused counts the Events of the refused request r, whose body is raw (what was read of it), as
// refused as invalid. A request for no intake counts nothing.
func (u Unrouted) Refused(ctx context.Context, r *http.Request, raw []byte) {
	if op, ok := operations[u.operationOf(r)]; ok {
		eventintake.Unread(ctx, op.entry, eventsIn(raw))
		return
	}
	// A delivery to an Event source is one Event, whatever its body holds.
	name, found := strings.CutPrefix(r.URL.Path, paths.Sources)
	if r.Method == http.MethodPost && found && visitornamespace.ValidPlatformID(name) {
		eventintake.Unread(ctx, intakemetrics.SourceEntry, 1)
	}
}

// operationOf is the operation of a contract r is for, empty when it is none.
func (u Unrouted) operationOf(r *http.Request) string {
	if u.collect != nil {
		if route, ok := u.collect.FindPath(r.Method, r.URL); ok {
			return route.Name()
		}
	}
	if u.external != nil {
		if route, ok := u.external.FindPath(r.Method, r.URL); ok {
			return route.Name()
		}
	}
	return ""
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
