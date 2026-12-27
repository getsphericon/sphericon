// Package hooks is the Ingest hook (ADR 0254), a driver beside the API surfaces (ADR 0111): it
// serves the inbound provider callbacks, hands each one at `/hooks/{key}` to the Callback interpretation
// (internal/domain/sending/callbackinterpretation) and each one at a Connection's address to the intake of Business
// events (internal/domain/sending/businesseventintake) or, where the address also takes what a
// Provider sends to no sender's own (ADR 0309), to the Callback interpretation, and answers what became of it. A
// bad signature or a wrong source is 4xx; our own failure is 5xx, so the provider retries; a valid
// request the adapter does not handle is 2xx with nothing recorded.
package hooks

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventintake"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// New serves callbacks and lets each adapter verify its request method. A hook's address is on
// ingestURL; one given to a provider before the deployment had that origin is on appURL.
func New(ingest *callbackinterpretation.Receiver, businessEvents *businesseventintake.Module, ingestURL, appURL origin.Origin) http.Handler {
	mux := http.NewServeMux()
	receiveAt := func(w http.ResponseWriter, r *http.Request, receive func(context.Context, inboundfacts.Callback) (inboundfacts.Answer, error)) {
		// Bounded to what the engine parses, so an oversized body is never held in memory.
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, inboundfacts.MaxBodyBytes))
		if _, tooBig := errors.AsType[*http.MaxBytesError](err); tooBig {
			// Answered as on every surface, with the cap in its words.
			problem.ErrorHandler(r.Context(), w, r, err)
			return
		}
		if err != nil {
			problem.WriteDetail(r.Context(), w, http.StatusBadRequest, "read body")
			return
		}
		callback := inboundfacts.Callback{
			Key: r.PathValue("key"), URL: postedTo(r, ingestURL, appURL).String() + r.URL.RequestURI(),
			Method: r.Method, Header: r.Header, Body: body,
		}
		answer, err := receive(r.Context(), callback)
		switch {
		case err == nil:
			if answer.ContentType != "" {
				w.Header().Set("Content-Type", answer.ContentType)
				w.Header().Set("X-Content-Type-Options", "nosniff")
			}
			status := answer.StatusCode
			if status == 0 {
				status = http.StatusOK
			}
			w.WriteHeader(status)
			if len(answer.Body) != 0 {
				_, _ = w.Write(answer.Body)
			}
		case errors.Is(err, inboundfacts.ErrNoHook):
			problem.WriteDetail(r.Context(), w, http.StatusNotFound, "no such hook")
		case errors.Is(err, inboundfacts.ErrUnauthentic):
			problem.WriteDetail(r.Context(), w, http.StatusForbidden, "the request is not authentic")
		case errors.Is(err, inboundfacts.ErrUnavailable):
			problem.WriteDetail(r.Context(), w, http.StatusBadGateway, "the request could not be verified right now")
		case errors.Is(err, inboundfacts.ErrMalformed):
			problem.WriteDetail(r.Context(), w, http.StatusBadRequest, "the request is malformed")
		case errors.Is(err, inboundfacts.ErrUnreadable):
			problem.WriteDetail(r.Context(), w, http.StatusInternalServerError, "the request could not be read")
		case errors.Is(err, callbackinterpretation.ErrUnconfirmed):
			problem.WriteDetail(r.Context(), w, http.StatusBadGateway, "subscription confirmation failed")
		default:
			problem.WriteDetail(r.Context(), w, http.StatusInternalServerError, "processing failed")
		}
	}
	mux.HandleFunc(paths.HookEndpoint.Pattern(""), func(w http.ResponseWriter, r *http.Request) {
		receiveAt(w, r, ingest.Receive)
	})
	mux.HandleFunc(paths.ConnectionHookEndpoint.Pattern(""), func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		// The address is also where a Provider posts what it sends to no sender's own (ADR 0309).
		receiveAt(w, r, func(ctx context.Context, in inboundfacts.Callback) (inboundfacts.Answer, error) {
			answer, err := ingest.ReceiveAccount(ctx, in)
			if errors.Is(err, callbackinterpretation.ErrNotAccountHook) {
				return businessEvents.ReceiveDirect(ctx, in)
			}
			return answer, err
		})
	})
	return mux
}

// postedTo is the origin of the address the provider posted to, which some providers sign (Twilio). The
// request's Host only chooses between the Instance's own origins, since a reverse proxy may rewrite it.
func postedTo(r *http.Request, ingestURL, appURL origin.Origin) origin.Origin {
	if host, err := origin.Parse("https://" + r.Host); err == nil && host.Host() == appURL.Host() {
		return appURL
	}
	return ingestURL
}
