// Package problem answers every refused or failed request of the ogen surfaces with the
// contract's Problem (RFC 7807), the `default` response every operation declares. ogen reduces
// that response to one error type per surface (ogen.yml, convenient errors): a handler returns
// its success type or an error, and the surface's NewError hands the error to the function of
// this package named after it (Site, External, ...), which ogen then encodes. The security and
// decoding failures ogen meets before a handler runs reach NewError too; the server's error
// handler gets only what ogen cannot answer with the error type (a response it failed to encode)
// and renders it with Of, so a request is answered alike wherever it failed.
//
// The status and the body are decided here once for every surface (review rule 15): a module's
// refusal (refusal.go), a handler error that knows its own problem (Error), a rate limit (a
// module's refusal with a wait among them), a
// render that could not run, ogen's own errors and the faults that answer a 500.
package problem

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/getsphericon/sphericon/ent"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	formsapi "github.com/getsphericon/sphericon/gen/forms"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/problem/mapping"
	dbpkg "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// CollectRetryAfter is the Retry-After (seconds) of a /collect 503: long enough for a restarting
// database to come back, short enough that a client's events stay fresh.
const CollectRetryAfter = "5"

// UnavailableRetryAfter is the Retry-After (seconds) of a refusal because a service the request
// needs did not answer (validation.KindUnavailable).
const UnavailableRetryAfter = 10

// NextRequestAt is the wire form of the time a verification mail request will be accepted again
// (ADR 0223). The contract's timestamp has whole seconds, so it rounds up: a client never retries
// before the server would accept.
func NextRequestAt(at time.Time) siteapi.OptTimestamp {
	whole := at.Truncate(time.Second)
	if whole.Before(at) {
		whole = whole.Add(time.Second)
	}
	return siteapi.NewOptTimestamp(siteapi.Timestamp(whole))
}

// Error is a handler's answer that no refusal kind gives (a development server's page): its
// status and its detail. A refusal a
// module decides is the module's sentinel, never an Error (ast-grep rule
// no-hand-written-problem-in-handlers).
type Error struct {
	Status int
	Detail string
}

func (e *Error) Error() string { return e.Detail }

type exchangeKey struct{}

// exchange is the request a problem answers and its writer: the log line names the request, a
// development server's debug block reads both, and a rate limit has put its headers on the writer.
type exchange struct {
	w http.ResponseWriter
	r *http.Request
	// decoders are the request body decoders of the surface by operation name, with which a body
	// that does not decode is decoded again to place the failure in its arrays.
	decoders map[string]bodyDecoder
}

// Middleware keeps the request and its writer for Of, and the request body decoders of the
// surface whose Handler interface is H. It wraps every ogen server, so the in-process dispatch of
// /mcp has them too. The request kept is the one the server is handed, on which ogen sets the
// matched route and puts back the body it read.
func Middleware[H any](next http.Handler) http.Handler {
	decoders := requestDecoders[H]()
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ex := &exchange{w: w, decoders: decoders}
		ex.r = r.WithContext(context.WithValue(r.Context(), exchangeKey{}, ex))
		next.ServeHTTP(w, ex.r)
	})
}

// Request is the request an ogen server under Middleware is handling, for a NewError that needs
// more than the error: the body of a request ogen could not decode. Nil outside Middleware.
func Request(ctx context.Context) *http.Request {
	if ex, ok := ctx.Value(exchangeKey{}).(*exchange); ok {
		return ex.r
	}
	return nil
}

// Of is the status and the body err is answered with, and it logs the answer: a refusal at warn
// level with its detail, a server fault at error level, whose detail the client never sees.
func Of(ctx context.Context, err error) (int, *siteapi.ProblemDetails) {
	ex, _ := ctx.Value(exchangeKey{}).(*exchange)
	status, body := decide(ctx, ex, err)
	retryable.Note(ctx, err)
	method, path := "", ""
	if ex != nil {
		method, path = ex.r.Method, logging.RedactedPath(ex.r.URL.Path)
	}
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(ctx, "request failed", "method", method, "path", path, "error", err)
	} else {
		slog.WarnContext(ctx, "request refused", "method", method, "path", path, "status", status, "detail", err.Error())
	}
	return status, body
}

func decide(ctx context.Context, ex *exchange, err error) (int, *siteapi.ProblemDetails) {
	// A budget a module keeps refused with a wait: answered like every rate limit, its headers set,
	// counted and logged here, where the request's writer is.
	wait, timedRefusal := errors.AsType[*ratelimit.WaitError](err)
	if timedRefusal {
		err = ratelimit.FromContext(ctx).Delay(ctx, wait.Policy, wait.Limit, wait.Wait)
	}
	// A rate limit rejection already set its headers on the shared writer and was counted and
	// logged where it was decided (ratelimit.LimitedError); the body repeats the wait.
	if _, ok := errors.AsType[*ratelimit.LimitedError](err); ok {
		var headers http.Header
		if ex != nil {
			headers = ex.w.Header()
		}
		p := RateLimited(headers)
		if ex != nil && timedRefusal && wait.Policy == ratelimit.PolicyVerificationAddress {
			p.NextRequestAt = NextRequestAt(wait.At.Add(wait.Wait))
		}
		return http.StatusTooManyRequests, p
	}
	// A handler error that knows its own problem (a page outside the contract) is answered as it says.
	if known, ok := errors.AsType[*Error](err); ok {
		return known.Status, Body(known.Status, known.Detail)
	}
	// A write that requires If-Match and has none: the contract declares the header, so ogen refuses
	// the request before a handler runs (ADR 0222).
	if missingIfMatch(err) {
		p := Body(http.StatusPreconditionRequired, "this write is conditional: send the ETag of the resource as you read it in If-Match")
		p.Code = mapper.Code(validation.CodePreconditionRequired)
		return http.StatusPreconditionRequired, p
	}
	// A Revision the resource has moved past, named by the request's If-Match, is a failed precondition
	// (RFC 9110 section 13.1.1, ADR 0222). The same refusal named in a body (the console's edits, ADR
	// 0119) stays the conflict its kind makes. The header decides, not the surface.
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Code() == validation.CodeRevisionChanged &&
		ex != nil && ex.r.Header.Get(ifMatch) != "" {
		return http.StatusPreconditionFailed, Body(http.StatusPreconditionFailed, validation.Message(err))
	}
	// A refusal of a module that every surface answers alike (review rule 15).
	if status, body, ok := refusal(err); ok {
		if status == http.StatusServiceUnavailable {
			// A refusal because a service did not answer: the request may be sent again shortly.
			if ex != nil {
				ex.w.Header().Set("Retry-After", strconv.Itoa(UnavailableRetryAfter))
			}
			body.RetryAfter = siteapi.NewOptInt32(UnavailableRetryAfter)
		}
		return status, body
	}
	code := http.StatusInternalServerError
	mbe, tooBig := errors.AsType[*http.MaxBytesError](err)
	oe, fromOgen := errors.AsType[ogenerrors.Error](err)
	switch {
	case tooBig:
		code = http.StatusRequestEntityTooLarge
	case fromOgen:
		code = oe.Code()
	case errors.Is(err, lifecycle.ErrInvalidTransition):
		// A move the entity's lifecycle refuses, or lost to a concurrent writer (ADR 0046).
		code = http.StatusConflict
	case errors.Is(err, ent.ErrNotInWorkspace):
		// A reference id from another Workspace (the scoped client's ErrNotInWorkspace, ADR 0017):
		// an input the request holds that does not stand.
		code = http.StatusBadRequest
	}
	// A value ent's validators refuse is not here: they are a backstop behind the module's own
	// checks (ADR 0107), so one that fires is a missed check, a fault.
	p := Body(code, "")
	p.Detail = siteapi.OptString{}
	if code < http.StatusInternalServerError {
		// The client gets this text as the problem's detail; the log keeps it beside the access line.
		p.Detail = siteapi.NewOptString(err.Error())
		if tooBig {
			// A body over its cap says the cap, so the client knows how much to send at most (a
			// CSV import's file, which it may split).
			p.Detail = siteapi.NewOptString(fmt.Sprintf("the request body is larger than the limit of %d bytes", mbe.Limit))
		}
		// A body that does not decode names the property it fails at (ADR 0148).
		if bad := undecodedProperty(ctx, err); bad != nil && code == http.StatusBadRequest {
			p.Errors = fieldProblems([]fieldFailure{*bad})
		}
		// A body that decodes but holds a value the contract does not take names it the same way.
		if invalid := invalidProperties(err); len(invalid) > 0 && code == http.StatusBadRequest {
			p.Errors = fieldProblems(invalid)
		}
	} else if ex != nil {
		// The client is told nothing about a server fault, so the log is the only place it shows.
		if dbg := Debug(ex.r, ex.w, err.Error(), ""); dbg != nil {
			p.Debug = siteapi.NewOptProblemDebug(*dbg)
		}
	}
	return code, p
}

// Body is the plain problem of status: the status, its generic code (StatusCode), its text as
// title, and detail.
func Body(status int, detail string) *siteapi.ProblemDetails {
	return &siteapi.ProblemDetails{
		Code:   mapper.Code(StatusCode(status)),
		Status: siteapi.NewOptInt32(narrow.Int32(status)),
		Title:  siteapi.NewOptString(http.StatusText(status)),
		Detail: siteapi.NewOptString(detail),
	}
}

// RateLimited is the 429 body of a request a rate limit refused: the Retry-After seconds on the
// response's headers, which the limit set, are repeated as retryAfter, so a client that only sees the
// body can show the wait.
func RateLimited(headers http.Header) *siteapi.ProblemDetails {
	p := Body(http.StatusTooManyRequests, "rate limit exceeded, retry later")
	if secs, err := strconv.Atoi(headers.Get("Retry-After")); err == nil {
		p.RetryAfter = siteapi.NewOptInt32(narrow.Int32(secs))
	}
	return p
}

// WriteRateLimited renders RateLimited on w, for the limiter's middleware (ratelimit.Answer).
func WriteRateLimited(ctx context.Context, w http.ResponseWriter) {
	Write(ctx, w, http.StatusTooManyRequests, RateLimited(w.Header()))
}

// ErrorHandler renders, as the contract's Problem, what an ogen server cannot hand to NewError (a
// response it failed to encode), and the refusals of /mcp's own token check. A handler's own error
// and a request ogen cannot decode go through the surface's NewError, which answers through the
// same Of.
func ErrorHandler(ctx context.Context, w http.ResponseWriter, _ *http.Request, err error) {
	status, body := Of(ctx, err)
	Write(ctx, w, status, body)
}

// Write renders body as application/problem+json with status.
func Write(ctx context.Context, w http.ResponseWriter, status int, body *siteapi.ProblemDetails) {
	data, err := body.MarshalJSON()
	if err != nil {
		// The generated encoders do not fail on these bodies; a failure still answers the status.
		slog.WarnContext(ctx, "encode problem", "error", err)
	}
	// Hand-written routes have no ogen exchange, so the mapped body carries the retry delay.
	if after, ok := body.RetryAfter.Get(); ok && w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(after), 10))
	}
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	if _, err := w.Write(data); err != nil {
		slog.WarnContext(ctx, "write json response", "error", err)
	}
}

// WriteDetail renders the plain problem of status (Body) with detail, for an answer made outside a
// surface's handlers: a middleware, a route of its own.
func WriteDetail(ctx context.Context, w http.ResponseWriter, status int, detail string) {
	Write(ctx, w, status, Body(status, detail))
}

// mapper maps what a refusal names to the problem models' members, and the site's problem to
// the other surfaces' (the goverter converter of converter.go).
var mapper mapping.Converter = &mapping.ConverterImpl{}

// Site is the NewError of /site.
func Site(ctx context.Context, err error) *siteapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &siteapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: *body}
}

// External is the NewError of /api.
func External(ctx context.Context, err error) *externalapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &externalapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.External(body)}
}

// ExternalItem is the problem a failed item of a batch of /api carries (ADR 0222): the one the item
// alone would have been answered with, and its field pointers, which the answer makes into the
// request's, put under at, the JSON Pointer of the item in the request body (`/events/3`).
func ExternalItem(ctx context.Context, err error, at string) externalapi.ProblemDetails {
	_, body := Of(ctx, err)
	for i := range body.Errors {
		body.Errors[i].Pointer = at + body.Errors[i].Pointer
	}
	return mapper.External(body)
}

// Forms renders the common Problem on the Form host.
func Forms(ctx context.Context, err error) *formsapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &formsapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Forms(body)}
}

// Collect is the NewError of /collect, which also tells its client to retry: a database that
// cannot be reached, or a connection lost while the event was being written, is a 503 with
// Retry-After, because a retried event is counted once (clientEventId) and a client can send it
// again safely whether or not the first attempt took effect.
func Collect(ctx context.Context, err error) *collectapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := http.StatusServiceUnavailable, Body(http.StatusServiceUnavailable, "database unavailable, retry later")
	if dbpkg.IsUnavailable(err) || dbpkg.IsConnectionLost(err) {
		if ex, ok := ctx.Value(exchangeKey{}).(*exchange); ok {
			ex.w.Header().Set("Retry-After", CollectRetryAfter)
		}
	} else {
		status, body = Of(ctx, err)
	}
	return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Collect(body)}
}

// Staff is the NewError of the core Staff surface.
func Staff(ctx context.Context, err error) *staffapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &staffapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Staff(body)}
}

// Staffee is the NewError of the Staff console's Enterprise sections.
func Staffee(ctx context.Context, err error) *staffeeapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &staffeeapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Staffee(body)}
}

// Service is the NewError of the service endpoints.
func Service(ctx context.Context, err error) *serviceapi.ProblemDetailsStatusCodeWithHeaders {
	status, body := Of(ctx, err)
	return &serviceapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: status, Response: mapper.Service(body)}
}
