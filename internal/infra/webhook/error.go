package webhook

import (
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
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

// transportError classifies an error from the client's Do.
func transportError(err error) *DeliveryError {
	if blockedAddress(err) {
		return &DeliveryError{Kind: webhookerror.BlockedAddress, cause: err}
	}
	if netErr, ok := errors.AsType[net.Error](err); ok && netErr.Timeout() {
		return &DeliveryError{Kind: webhookerror.Timeout, cause: err}
	}
	return &DeliveryError{Kind: webhookerror.Network, cause: err}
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
// transport error, a 5xx, a 408 or a 429. A blocked address, and any other status (a 400, a 401, a
// 404, a 410), would answer the same however long the retries run (ADR 0039).
func Retryable(sendErr error) bool {
	d, ok := errors.AsType[*DeliveryError](sendErr)
	if !ok {
		return true
	}
	switch d.Kind {
	case webhookerror.Timeout, webhookerror.Network:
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
