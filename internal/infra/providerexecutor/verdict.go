package providerexecutor

import (
	"context"
	"errors"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// sendAnswer is the answer of every send and of the acknowledgement of a button press.
type sendAnswer interface {
	GetResult() *integrationv1.SendResult
}

// An answer that is none of these says nothing to a breaker, so a change of the contract has to fail here.
var _ = []sendAnswer{
	(*integrationv1.SendEmailResponse)(nil), (*integrationv1.SendSMSResponse)(nil),
	(*integrationv1.SendWhatsAppResponse)(nil), (*integrationv1.SendMobilePushResponse)(nil),
	(*integrationv1.SendTelegramResponse)(nil), (*integrationv1.AcknowledgeTelegramResponse)(nil),
}

// sent reads what a send said about the service. A send that ended in an error has an unknown
// outcome, which counts as a failure of the service (ADR 0245).
func sent(response any, err error) verdict {
	if err != nil {
		return failed
	}
	reply, ok := response.(sendAnswer)
	if !ok {
		return unknown
	}
	switch reply.GetResult().GetOutcome() {
	case integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		return answered
	case integrationv1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		return failed
	case integrationv1.SendOutcome_SEND_OUTCOME_REFUSED:
	}
	return refusalVerdict(reply.GetResult().GetDiagnostic())
}

// refusalVerdict tells an unavailable service from a refusal the service answered with, a throttle
// included, and from one made before anything reached it.
func refusalVerdict(diagnostic integrationv1.Diagnostic) verdict {
	switch diagnostic {
	case integrationv1.Diagnostic_DIAGNOSTIC_TRANSPORT_FAILURE, integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT,
		integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE, integrationv1.Diagnostic_DIAGNOSTIC_NOT_CONNECTED:
		return failed
	case integrationv1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER, integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_UNAVAILABLE,
		integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED, integrationv1.Diagnostic_DIAGNOSTIC_INVALID_REQUEST,
		integrationv1.Diagnostic_DIAGNOSTIC_INVALID_UTF8, integrationv1.Diagnostic_DIAGNOSTIC_INVALID_SETTINGS,
		integrationv1.Diagnostic_DIAGNOSTIC_NON_PUBLIC_ADDRESS:
		return unknown
	default:
		return answered
	}
}

// replied reads what any other operation said about the service: it counts a timeout and an
// unavailable answer, not another error, which may be the request's own.
func replied(response any, err error) verdict {
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || status.Code(err) == codes.Unavailable {
			return failed
		}
		return unknown
	}
	if reply, ok := response.(interface {
		GetIssue() *integrationv1.Issue
	}); ok {
		switch reply.GetIssue().GetKind() {
		case integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE:
			return failed
		case integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED:
			return unknown
		// A throttle and a refusal of the request are answers of the service, and open no breaker.
		case integrationv1.IssueKind_ISSUE_KIND_UNSPECIFIED, integrationv1.IssueKind_ISSUE_KIND_THROTTLED,
			integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED,
			integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS,
			integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED, integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:
		}
	}
	return answered
}

// neverRan is whether no executor can have run the call that ended in err: nothing of it was sent, or it came to
// an executor of another contract, which runs no call of this one.
func neverRan(err error, sent *handover) bool {
	return err != nil && (sent.neverSent() || errors.Is(err, integrationexecutor.ErrIncompatibleProtocol))
}

// unreachedExecutor tells a failure of the way to an executor from one of the service: no executor
// ran the call, the connection to the executor was lost, or the executor says it is unavailable. A
// call that ran out of time after it left stays the service's: a service that hangs ends so.
func unreachedExecutor(response any, err error, sent *handover) bool {
	if err != nil {
		return neverRan(err, sent) || status.Code(err) == codes.Unavailable
	}
	reply, ok := response.(sendAnswer)
	return ok && reply.GetResult().GetDiagnostic() == integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE
}
