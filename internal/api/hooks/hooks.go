// Package hooks is the Ingest hook (ADR 0254), a driver beside the API surfaces (ADR 0111): it
// serves the inbound provider callbacks `POST /hooks/{key}`, hands each one to the Callback
// interpretation (internal/domain/sending/callbackinterpretation) and answers what became of it. A
// bad signature or a wrong source is 4xx; our own failure is 5xx, so the provider retries; a valid
// request the adapter does not handle is 2xx with nothing recorded.
package hooks

import (
	"errors"
	"io"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// New is the handler of `POST /hooks/{key}`.
func New(ingest *callbackinterpretation.Module) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc(paths.HookEndpoint.Pattern(http.MethodPost), func(w http.ResponseWriter, r *http.Request) {
		// Bounded to what the engine parses, so an oversized body is never held in memory.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, inbound.MaxBodyBytes))
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
			// Answered as on every surface, with the cap in its words.
			problem.ErrorHandler(r.Context(), w, r, err)
			return
		}
		if err != nil {
			problem.WriteDetail(r.Context(), w, http.StatusBadRequest, "read body")
			return
		}
		err = ingest.Receive(r.Context(), callbackinterpretation.Callback{
			Key: r.PathValue("key"), Query: r.URL.RawQuery, Header: r.Header, Body: body,
		})
		switch {
		case err == nil:
			w.WriteHeader(http.StatusOK)
		case errors.Is(err, callbackinterpretation.ErrNoHook):
			problem.WriteDetail(r.Context(), w, http.StatusNotFound, "no such hook")
		case errors.Is(err, inbound.ErrUnauthentic):
			problem.WriteDetail(r.Context(), w, http.StatusForbidden, "the request is not authentic")
		case errors.Is(err, inbound.ErrUnavailable):
			problem.WriteDetail(r.Context(), w, http.StatusBadGateway, "the request could not be verified right now")
		case errors.Is(err, inbound.ErrMalformed):
			problem.WriteDetail(r.Context(), w, http.StatusBadRequest, "the request is malformed")
		case errors.Is(err, inbound.ErrUnreadable):
			problem.WriteDetail(r.Context(), w, http.StatusInternalServerError, "the request could not be read")
		case errors.Is(err, callbackinterpretation.ErrUnconfirmed):
			problem.WriteDetail(r.Context(), w, http.StatusBadGateway, "subscription confirmation failed")
		default:
			problem.WriteDetail(r.Context(), w, http.StatusInternalServerError, "processing failed")
		}
	})
	return mux
}
