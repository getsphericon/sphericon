// Package response classifies request errors and retains the information a surface needs to render them.
package response

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"syscall"
	"time"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// UnavailableRetryAfter is the Retry-After (seconds) of a refusal because a service the request
// needs did not answer (validation.KindUnavailable).
const UnavailableRetryAfter = 10

// NextRequestAt is the wire form of the time a verification mail request will be accepted again
// (ADR 0223). The contract's timestamp has whole seconds, so it rounds up: a client never retries
// before the server would accept.
func NextRequestAt(at time.Time) time.Time {
	whole := at.Truncate(time.Second)
	if whole.Before(at) {
		whole = whole.Add(time.Second)
	}
	return whole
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

// SetRetryHeader sets the Retry-After header of an ogen request, if there is an active exchange.
func SetRetryHeader(ctx context.Context, after string) {
	if ex, ok := ctx.Value(exchangeKey{}).(*exchange); ok {
		ex.w.Header().Set("Retry-After", after)
	}
}

// Request is the request an ogen server under Middleware is handling, for a NewError that needs
// more than the error: the body of a request ogen could not decode. Nil outside Middleware.
func Request(ctx context.Context) *http.Request {
	if ex, ok := ctx.Value(exchangeKey{}).(*exchange); ok {
		return ex.r
	}
	return nil
}

// Failure holds the result of classifying a refusal, before a surface writes its own contract.
type Failure struct {
	Status     int
	Code       validation.Code
	Detail     *string
	Fields     []FieldFailure
	UsedBy     []liveuse.User
	Workspaces []*ent.Workspace
	// Organizations is what the frontend's refused User deletion lists beside them (ADR 0411).
	Organizations []*ent.Organization
	RetryAfter    *int32
	NextRequestAt *time.Time
	Via           string
	Debug         *Diagnostics
}

// Of is the status and the body err is answered with, and it logs the answer: a server fault at
// error level, whose detail the client never sees, and a refusal, which is no fault of the
// application, at debug level with its detail. Work that stopped because the client hung up is no
// fault either, and nobody reads its answer: debug too.
func Of(ctx context.Context, err error) Failure {
	ex, _ := ctx.Value(exchangeKey{}).(*exchange)
	body := decide(ctx, ex, err)
	status := body.Status
	retryable.Note(ctx, err)
	method, path := "", ""
	if ex != nil {
		method, path = ex.r.Method, logging.RedactedPath(ex.r.URL.Path)
	}
	switch {
	case hungUp(ctx, err):
		slog.DebugContext(ctx, "request canceled by the client", "method", method, "path", path, "error", err)
	case errors.Is(err, batch.ErrNotProcessed):
		// One per item left of a batch, which InTime logs once.
		slog.DebugContext(ctx, "batch item not processed", "method", method, "path", path)
	case status >= http.StatusInternalServerError:
		slog.ErrorContext(ctx, "request failed", "method", method, "path", path, "error", err)
	default:
		slog.DebugContext(ctx, "request refused", "method", method, "path", path, "status", status, "detail", err.Error())
	}
	return body
}

// hungUp tells work that stopped with err because the client left from a fault that happened to come
// after it did. The transaction of a cancelled request is rolled back at once, and its next
// statement or its commit reports only that it is done. A client that leaves while the answer is
// written fails the write, which cancels the request, and one that leaves while its body is read cuts
// the body short.
func hungUp(ctx context.Context, err error) bool {
	return errors.Is(ctx.Err(), context.Canceled) &&
		(errors.Is(err, context.Canceled) || errors.Is(err, sql.ErrTxDone) ||
			errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, syscall.EPIPE) ||
			errors.Is(err, syscall.ECONNRESET))
}

func decide(ctx context.Context, ex *exchange, err error) Failure {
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
		p := RateLimited(ctx, headers)
		if ex != nil && timedRefusal && wait.Policy == ratelimit.PolicyVerificationAddress {
			p.NextRequestAt = new(NextRequestAt(wait.At.Add(wait.Wait)))
		}
		return p
	}
	// A batch of history sent while another one runs (ADR 0414): no window, so only Retry-After.
	if busy, ok := errors.AsType[*ratelimit.BackfillBusyError](err); ok {
		return backfillBusy(ctx, ex, busy)
	}
	// A handler error that knows its own problem (a page outside the contract) is answered as it says.
	if known, ok := errors.AsType[*Error](err); ok {
		return Body(known.Status, known.Detail)
	}
	// A write that requires If-Match and has none: the contract declares the header, so ogen refuses
	// the request before a handler runs (ADR 0222).
	if missingIfMatch(err) {
		p := Body(http.StatusPreconditionRequired, i18n.TIn(i18n.Of(ctx), i18n.ProblemIfMatchRequired, nil))
		p.Code = validation.CodePreconditionRequired
		return p
	}
	// A Revision the resource has moved past, named by the request's If-Match, is a failed precondition
	// (RFC 9110 section 13.1.1, ADR 0222). The same refusal named in a body (the frontend's edits, ADR
	// 0119) stays the conflict its kind makes. The header decides, not the surface.
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok && refused.Code() == validation.CodeRevisionChanged &&
		ex != nil && ex.r.Header.Get(ifMatch) != "" {
		return Body(http.StatusPreconditionFailed, validation.MessageIn(i18n.Of(ctx), err))
	}
	// A refusal of a module that every surface answers alike (review rule 15).
	if body, ok := Refusal(i18n.Of(ctx), err); ok {
		withoutDetail(ctx, err, &body)
		if body.Status == http.StatusServiceUnavailable {
			// A refusal because a service did not answer: the request may be sent again shortly.
			if ex != nil {
				ex.w.Header().Set("Retry-After", strconv.Itoa(UnavailableRetryAfter))
			}
			body.RetryAfter = new(int32(UnavailableRetryAfter))
		}
		return body
	}
	// What is left of a security handler's error is no refusal of the credential, which the modules
	// word themselves: the request carries none, or the check itself failed, a fault of the server
	// that ogen's own status would answer as a 401 with the fault's text.
	if _, ok := errors.AsType[*ogenerrors.SecurityError](err); ok {
		if errors.Is(err, ogenerrors.ErrSecurityRequirementIsNotSatisfied) {
			return Body(http.StatusUnauthorized, i18n.TIn(i18n.Of(ctx), i18n.ProblemAuthenticationRequired, nil))
		}
		return fault(ctx, ex, http.StatusInternalServerError, err)
	}
	code := http.StatusInternalServerError
	_, tooBig := errors.AsType[*http.MaxBytesError](err)
	_, fromOgen := errors.AsType[ogenerrors.Error](err)
	outsideWorkspace := errors.Is(err, scoped.ErrNotInWorkspace)
	switch {
	case tooBig:
		code = http.StatusRequestEntityTooLarge
	case fromOgen:
		// ogen's own status for its error: a 415 for a body of a media type the operation does not
		// take, which its Error's Code alone answers as a 400.
		code = ogenerrors.ErrorCode(err)
	case errors.Is(err, lifecycle.ErrInvalidTransition):
		// A move the entity's lifecycle refuses, or lost to a concurrent writer (ADR 0046).
		code = http.StatusConflict
	case outsideWorkspace:
		// A reference id from another Workspace (the scoped client's ErrNotInWorkspace, ADR 0017):
		// an input the request holds that does not stand.
		code = http.StatusBadRequest
	}
	// A value ent's validators refuse is not here: they are a backstop behind the module's own
	// checks (ADR 0107), so one that fires is a missed check, a fault.
	if code >= http.StatusInternalServerError {
		return fault(ctx, ex, code, err)
	}
	p := Failure{Status: code, Code: StatusCode(code)}
	// The client gets this text as the problem's detail; the log keeps it beside the access line.
	p.Detail = new(unnamedDetail(i18n.Of(ctx), err))
	// A body that does not decode names the property it fails at (ADR 0148).
	if bad := undecodedProperty(ctx, err); bad != nil && code == http.StatusBadRequest {
		p.Fields = []FieldFailure{*bad}
	}
	// A body that decodes but holds a value the contract does not take names it the same way.
	if invalid := invalidProperties(err); len(invalid) > 0 && code == http.StatusBadRequest {
		p.Fields = invalid
	}
	return p
}

// unnamedDetail is the detail of a refusal no module words, in l.
func unnamedDetail(l i18n.Language, err error) string {
	// A body over its cap says the cap, so the client knows how much to send at most (a CSV
	// import's file, which it may split).
	if tooBig, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return i18n.TIn(l, i18n.ProblemBodyTooLarge, map[string]any{"Limit": tooBig.Limit})
	}
	if errors.Is(err, scoped.ErrNotInWorkspace) {
		return i18n.TIn(l, i18n.ProblemResourceUnavailable, nil)
	}
	// The words of a library or of a move the lifecycle refuses are English alone: another
	// language's reader is told in the catalog's words what failed.
	if l == i18n.English {
		return err.Error()
	}
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return i18n.TIn(l, i18n.ProblemTransition, nil)
	}
	if _, decoding := errors.AsType[ogenerrors.Error](err); decoding {
		return i18n.TIn(l, i18n.ProblemUnreadable, nil)
	}
	return err.Error()
}

// withoutDetail leaves a recipient who reads another language the sentinel's message alone: what a
// refusal adds to it is written in English, for whoever builds the request.
func withoutDetail(ctx context.Context, err error, body *Failure) {
	l, recipient := i18n.Requested(ctx)
	if refused, ok := errors.AsType[*validation.RefusalError](err); ok && recipient && l != i18n.English {
		body.Detail = new(refused.MessageIn(l))
	}
}

// fault is the answer to the server fault err. The client is told nothing about it, so the log is
// the only place it shows.
func fault(ctx context.Context, ex *exchange, status int, err error) Failure {
	p := Failure{Status: status, Code: StatusCode(status)}
	if ex != nil {
		// A recipient is shown the answer as it is, so it says what failed in their language rather
		// than with the status's own English words.
		if l, ok := i18n.Requested(ctx); ok {
			p.Detail = new(i18n.TIn(l, i18n.ErrorsServerFault, nil))
		}
		p.Debug = Debug(ex.r, ex.w, err.Error(), "")
	}
	return p
}

// Body describes a response with the generic code of its status and the given detail.
func Body(status int, detail string) Failure {
	return Failure{Status: status, Code: StatusCode(status), Detail: &detail}
}

// RateLimited is the 429 body of a request a rate limit refused: the Retry-After seconds on the
// response's headers, which the limit set, are repeated as retryAfter, so a client that only sees the
// body can show the wait.
func RateLimited(ctx context.Context, headers http.Header) Failure {
	p := Body(http.StatusTooManyRequests, i18n.TIn(i18n.Of(ctx), i18n.ErrorsRateLimited, nil))
	if secs, err := strconv.Atoi(headers.Get("Retry-After")); err == nil {
		p.RetryAfter = new(narrow.Int32(secs))
	}
	return p
}

// backfillBusy is the 429 of a batch of history that waits for its turn.
func backfillBusy(ctx context.Context, ex *exchange, busy *ratelimit.BackfillBusyError) Failure {
	wait := int(busy.Wait / time.Second)
	if ex != nil {
		ex.w.Header().Set("Retry-After", strconv.Itoa(wait))
	}
	p := Body(http.StatusTooManyRequests, i18n.TIn(i18n.Of(ctx), i18n.ErrorsBackfillInProgress, map[string]any{"Count": busy.Limit}))
	p.Code = validation.CodeBackfillInProgress
	p.RetryAfter = new(narrow.Int32(wait))
	return p
}

// setRetryAfter puts the delay on a writer outside the ogen middleware when it has no header yet.
func setRetryAfter(w http.ResponseWriter, after *int32) {
	if after != nil && w.Header().Get("Retry-After") == "" {
		w.Header().Set("Retry-After", strconv.FormatInt(int64(*after), 10))
	}
}

// Write sends f encoded as the surface's problem body, with f's status and Retry-After.
func Write(ctx context.Context, w http.ResponseWriter, f Failure, body interface{ MarshalJSON() ([]byte, error) }) {
	WriteJSON(ctx, w, f, "application/problem+json", body)
}

// WriteJSON is Write under the response media type of its surface.
func WriteJSON(ctx context.Context, w http.ResponseWriter, f Failure, mediaType string, body interface{ MarshalJSON() ([]byte, error) }) {
	setRetryAfter(w, f.RetryAfter)
	data, err := body.MarshalJSON()
	if err != nil {
		slog.WarnContext(ctx, "encode problem", "error", err)
	}
	w.Header().Set("Content-Type", mediaType)
	w.WriteHeader(f.Status)
	if _, err := w.Write(data); err != nil && !hungUp(ctx, err) {
		slog.WarnContext(ctx, "write json response", "error", err)
	}
}
