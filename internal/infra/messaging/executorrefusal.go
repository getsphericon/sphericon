package messaging

import (
	"errors"
	"fmt"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// executorRefusal reads the common causes of a definite refusal, with the wait the provider asked
// for, nil when it named none. Recipient facts are interpreted by the corresponding Channel.
func executorRefusal(diagnostic v1.Diagnostic, kind v1.FailureKind, asked *durationpb.Duration) error {
	var cause error
	switch diagnostic {
	case v1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER, v1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE:
		cause = ErrNoProvider
	case v1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS:
		cause = ErrSenderConfiguration
	case v1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED:
		cause = ErrExecutorBusy
	case v1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED:
		cause = ErrQuotaExceeded
	case v1.Diagnostic_DIAGNOSTIC_THROTTLED:
		cause = ErrBusy
	case v1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE, v1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE,
		v1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT, v1.Diagnostic_DIAGNOSTIC_NOT_CONNECTED:
		cause = ErrNotAnswering
	case v1.Diagnostic_DIAGNOSTIC_UNAUTHORIZED, v1.Diagnostic_DIAGNOSTIC_FORBIDDEN,
		v1.Diagnostic_DIAGNOSTIC_SENDER_REFUSED:
		cause = ErrRefused
	default:
		switch kind {
		case v1.FailureKind_FAILURE_KIND_AUTHENTICATION, v1.FailureKind_FAILURE_KIND_PERMISSION:
			cause = ErrRefused
		case v1.FailureKind_FAILURE_KIND_QUOTA:
			cause = ErrQuotaExceeded
		case v1.FailureKind_FAILURE_KIND_THROTTLED:
			cause = ErrBusy
		case v1.FailureKind_FAILURE_KIND_UNSUPPORTED:
			cause = ErrNoProvider
		default:
			return nil
		}
	}
	refusal := diagnosticError(cause, diagnostic)
	if asked != nil && (errors.Is(cause, ErrBusy) || errors.Is(cause, ErrQuotaExceeded) || errors.Is(cause, ErrNotAnswering)) {
		return &WaitError{Wait: providerexecutor.Wait(asked.AsDuration()), err: refusal}
	}
	return refusal
}

// Only contract enum names reach message failures and logs.
func diagnosticError(cause error, diagnostic v1.Diagnostic) error {
	name := diagnosticName(diagnostic)
	if name == "" {
		return cause
	}
	return fmt.Errorf("%w (%s)", cause, name)
}

// diagnosticName is the proto member's name without its prefix, in lower case; "" for an unset
// diagnostic and for one newer than this build.
func diagnosticName(diagnostic v1.Diagnostic) string {
	if diagnostic == v1.Diagnostic_DIAGNOSTIC_UNSPECIFIED {
		return ""
	}
	return strings.ToLower(strings.TrimPrefix(v1.Diagnostic_name[int32(diagnostic)], "DIAGNOSTIC_"))
}
