package webhook

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"

	"github.com/doyensec/safeurl"
)

// DeliveryError is a failed delivery with its closed kind. Status is set only for
// webhookerror.HTTPStatus. RetryAfter is the receiver's Retry-After header, verbatim, when it sent one
// (ParseRetryAfter reads it).
type DeliveryError struct {
	Kind       webhookerror.Kind
	Status     int
	RetryAfter string
	// Excerpt is the first ExcerptBytes of the receiver's answer to a webhookerror.HTTPStatus failure.
	Excerpt string
	cause   error
}

func (e *DeliveryError) Error() string {
	if e.Kind == webhookerror.HTTPStatus {
		return fmt.Sprintf("webhook endpoint returned status %d", e.Status)
	}
	return fmt.Sprintf("webhook delivery failed (%s): %v", e.Kind, e.cause)
}

func (e *DeliveryError) Unwrap() error { return e.cause }

func statusError(status int, retryAfter string) *DeliveryError {
	return &DeliveryError{Kind: webhookerror.HTTPStatus, Status: status, RetryAfter: retryAfter}
}

// AsDeliveryError is the *DeliveryError of a failed call; an error that is none is a Network
// failure.
func AsDeliveryError(err error) *DeliveryError {
	if d, ok := errors.AsType[*DeliveryError](err); ok {
		return d
	}
	return &DeliveryError{Kind: webhookerror.Network, cause: err}
}

// ParseRetryAfter reads a Retry-After value (RFC 9110: delta-seconds or an HTTP-date) as the
// wait from now. ok is false for an absent or unreadable value; a date already past is a
// zero wait.
func ParseRetryAfter(value string, now time.Time) (wait time.Duration, ok bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, false
	}
	if secs, err := strconv.ParseUint(value, 10, 31); err == nil {
		return time.Duration(secs) * time.Second, true
	}
	if at, err := http.ParseTime(value); err == nil {
		return max(at.Sub(now), 0), true
	}
	return 0, false
}

// progress is how far a call got, which tells a failed TLS handshake, and an answer that is not
// HTTP, from the other transport failures: net/http reports most of both with errors that carry no
// type to match. The fields are atomic, as the dial runs on a goroutine of the transport.
type progress struct{ handshakeFailed, answerBegan atomic.Bool }

// trace records the progress of the call made with the returned context.
func (p *progress) trace(ctx context.Context) context.Context {
	return httptrace.WithClientTrace(ctx, &httptrace.ClientTrace{
		TLSHandshakeDone: func(_ tls.ConnectionState, err error) {
			if err != nil {
				p.handshakeFailed.Store(true)
			}
		},
		GotFirstResponseByte: func() { p.answerBegan.Store(true) },
	})
}

// transportError classifies an error from the client's Do, of a call that got as far as seen says.
// The order matters: a connection that timed out, was refused or dropped is named for that, in the
// handshake or inside the answer too.
func transportError(err error, seen *progress) *DeliveryError {
	return &DeliveryError{Kind: transportKind(err, seen), cause: err}
}

func transportKind(err error, seen *progress) webhookerror.Kind {
	if blockedAddress(err) {
		return webhookerror.BlockedAddress
	}
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return webhookerror.Timeout
	}
	if carries[*net.DNSError](err) {
		return webhookerror.DNS
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return webhookerror.ConnectionRefused
	}
	if errors.Is(err, syscall.ECONNRESET) || errors.Is(err, syscall.EPIPE) || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return webhookerror.ConnectionReset
	}
	// A receiver may refuse the handshake after the client has finished its side of it (TLS 1.3 and
	// a missing client certificate): its alert arrives as a "remote error".
	opErr, isOp := errors.AsType[*net.OpError](err)
	if seen.handshakeFailed.Load() || (isOp && opErr.Op == "remote error") {
		return webhookerror.TLS
	}
	if seen.answerBegan.Load() {
		return webhookerror.Protocol
	}
	return webhookerror.Network
}

// blockedAddress reports whether err is safeurl's refusal of the address the request went to.
func blockedAddress(err error) bool {
	return carries[*safeurl.AllowedPortError](err) || carries[*safeurl.AllowedSchemeError](err) ||
		carries[*safeurl.InvalidHostError](err) || carries[*safeurl.AllowedHostError](err) ||
		carries[*safeurl.AllowedIPError](err) || carries[*safeurl.IPv6BlockedError](err) ||
		carries[*safeurl.SendingCredentialsBlockedError](err)
}

// carries reports whether err's tree holds an error of type E.
func carries[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

// Retryable reports whether another attempt can succeed where this failure did not: a timeout, a
// transport error of any kind, a 5xx, a 408 or a 429. A blocked address, and any other status (a 400, a 401, a
// 404, a 410), would answer the same however long the retries run (ADR 0039).
func Retryable(sendErr error) bool {
	d, ok := errors.AsType[*DeliveryError](sendErr)
	if !ok {
		return true
	}
	switch d.Kind {
	case webhookerror.Timeout, webhookerror.DNS, webhookerror.ConnectionRefused, webhookerror.ConnectionReset,
		webhookerror.TLS, webhookerror.Protocol, webhookerror.Network:
		return true
	case webhookerror.HTTPStatus:
		return d.Status >= http.StatusInternalServerError || d.Status == http.StatusRequestTimeout || d.Status == http.StatusTooManyRequests
	case webhookerror.BlockedAddress:
		return false
	}
	return false
}

// RateLimited returns the receiver's 429 answer, or nil for any other outcome. A 429 is
// neither a success nor a failure: the receiver is alive and asking us to slow down.
func RateLimited(sendErr error) *DeliveryError {
	if deliveryErr, ok := errors.AsType[*DeliveryError](sendErr); ok && deliveryErr.Kind == webhookerror.HTTPStatus &&
		deliveryErr.Status == http.StatusTooManyRequests {
		return deliveryErr
	}
	return nil
}

// LogFailure writes to the log why a call got no answer, with attrs saying which call it was. The
// text of the error may name an address of the Instance's own network, so the log is the one place it
// goes (ADR 0039). The URL, which is a secret, is left out, and the text is cut as an excerpt is: a
// receiver chooses part of it. An error that is no delivery error, and an answer with a status, which
// the attempt shows, write nothing.
func LogFailure(ctx context.Context, sendErr error, attrs ...slog.Attr) {
	failure, ok := errors.AsType[*DeliveryError](sendErr)
	if !ok || failure.Kind == webhookerror.HTTPStatus {
		return
	}
	cause := failure.cause
	if wrapped, ok := errors.AsType[*url.Error](cause); ok {
		cause = wrapped.Err
	}
	text := excerpt([]byte(fmt.Sprint(cause)))
	slog.LogAttrs(ctx, slog.LevelWarn, "outbound call got no answer",
		append(attrs, slog.String("kind", string(failure.Kind)), slog.String("error", text))...)
}
