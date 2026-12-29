package external

import (
	"github.com/ogen-go/ogen/middleware"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
)

// BackfillPlace runs a batch of history in one of its Workspace's places (ADR 0414), and refuses it
// while every place is taken. It runs before anything is kept of the request, the attempts of Live
// events too, so a refused batch can be sent again as it is.
func BackfillPlace(req middleware.Request, next middleware.Next) (middleware.Response, error) {
	// An operation of an Organization token has no Workspace, and takes no batch.
	s := auth.TokenScoped(req.Context)
	if s == nil || !isBackfill(req.Body) {
		return next(req)
	}
	done, err := ratelimit.FromContext(req.Context).StartBackfill(req.Context, s.WorkspaceID())
	if err != nil {
		return middleware.Response{}, err
	}
	// Deferred: the place is freed on a panic too, and before the answer is written, so the client's
	// next batch finds it free.
	defer done()
	return next(req)
}

// isBackfill reports whether body is a batch of history.
func isBackfill(body any) bool {
	switch req := body.(type) {
	case *externalapi.RecordEventsInput:
		return req.Backfill.Or(false)
	case *externalapi.UpsertContactsInput:
		return req.Backfill.Or(false)
	}
	return false
}
