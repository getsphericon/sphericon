// Package sources is the intake of the Event sources (ADR 0236), a driver beside the API surfaces
// like the Ingest hook (ADR 0111): `POST /sources/segment` and `POST /sources/rudderstack`, each the
// webhook destination of a customer data platform. Send a single message or a batch with the Event
// source's Key as `Authorization: Bearer`. Each adapter defines its platform's body format.
//
// A request is authenticated first (a failed-auth block, the Key, the Workspace's budget of the
// Event sources: auth.EventSourceSecurity), then the adapter normalizes the body. The intake
// applies operations in input order. A request with at least one accepted or ignored operation
// answers 200 once every operation has a final outcome. A wholly invalid request answers 400.
// A temporary failure interrupts processing and returns 5xx for a retry. The handler records
// each processed operation in Live Events and omits the Authorization header.
//
// Append /test-auth to check access and adapter availability, or /test to parse a
// sample. Neither endpoint passes messages to live intake or records live Key use.
package sources

import (
	"net/http"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsourceintake"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// New is the handler of the Event sources' paths.
func New(keys *auth.EventSourceSecurity, intake *eventsourceintake.Module) http.Handler {
	h := &handler{keys: keys, intake: intake}
	mux := http.NewServeMux()
	for mode, endpoint := range map[eventsourceintake.Mode]applink.Endpoint{
		eventsourceintake.Live: paths.EventSourceDelivery, eventsourceintake.TestAuthentication: paths.EventSourceTestAuth, eventsourceintake.Sample: paths.EventSourceTestDelivery,
	} {
		mux.HandleFunc(endpoint.Pattern(http.MethodPost), func(w http.ResponseWriter, r *http.Request) {
			platform := r.PathValue("platform")
			if !visitornamespace.ValidPlatformID(platform) {
				http.NotFound(w, r)
				return
			}
			h.serve(platform, mode, w, r)
		})
	}
	return mux
}

type handler struct {
	keys   *auth.EventSourceSecurity
	intake *eventsourceintake.Module
}

func (h *handler) serve(platform eventsources.Platform, mode eventsourceintake.Mode, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	authorization := r.Header.Get("Authorization")
	authed, err := h.keys.Authenticate(ctx, platform, authorization, mode == eventsourceintake.Live)
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	answer, err := h.intake.Receive(ctx, authed.Scoped, eventsourceintake.Request{
		Source: authed.Source, Input: authed.Input, KeyID: authed.KeyID(),
		Credential: auth.Bearer(authorization), Mode: mode, Body: r.Body,
	})
	if err != nil {
		problem.ErrorHandler(ctx, w, r, err)
		return
	}
	if answer.Refusal != nil {
		failure := response.Of(ctx, answer.Refusal)
		if failure.Status != http.StatusBadRequest {
			failure = response.Body(http.StatusBadRequest, lo.FromPtr(failure.Detail))
		}
		problem.WriteFailure(ctx, w, failure)
		return
	}
	w.WriteHeader(http.StatusOK)
}
