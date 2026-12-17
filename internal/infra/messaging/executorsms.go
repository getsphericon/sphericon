package messaging

import (
	"context"
	"strconv"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// ExecutorSMSSender sends app-rendered SMS through the selected provider executor.
type ExecutorSMSSender struct {
	Settings          map[string]string
	Authorization     SMSAuthorization
	Executor          providerexec.Executor
	NoDeliveryReports bool
}

func (s ExecutorSMSSender) Send(ctx context.Context, msg SMSMessage) (SMSSent, error) {
	callback := msg.StatusCallback
	if s.NoDeliveryReports {
		callback = ""
	}
	reply, err := s.Executor.SendSMS(ctx, &integrationv1.SendSMSRequest{
		ProviderId:          s.Authorization.Provider,
		SettingsVersion:     s.Authorization.SettingsVersion,
		Credentials:         s.Authorization.Credentials,
		Settings:            s.Settings,
		To:                  msg.To,
		Body:                msg.Body,
		DeliveryCallbackUrl: callback,
	})
	if err != nil {
		return SMSSent{}, ErrAmbiguous
	}
	switch reply.GetOutcome() {
	case integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		if id := reply.GetMessageId(); id != "" {
			return SMSSent{ID: id}, nil
		}
	case integrationv1.SendOutcome_SEND_OUTCOME_REFUSED:
		reason, detail := SMSRefusalAmbiguous, "provider refused the message"
		switch reply.GetFailureKind() {
		case integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION,
			integrationv1.FailureKind_FAILURE_KIND_PERMISSION,
			integrationv1.FailureKind_FAILURE_KIND_QUOTA,
			integrationv1.FailureKind_FAILURE_KIND_UNSUPPORTED:
			reason = SMSRefusalAccount
		case integrationv1.FailureKind_FAILURE_KIND_UNSPECIFIED,
			integrationv1.FailureKind_FAILURE_KIND_VALIDATION,
			integrationv1.FailureKind_FAILURE_KIND_AMBIGUOUS:
			// A definite refusal with no reliable recipient or sender diagnosis.
		case integrationv1.FailureKind_FAILURE_KIND_DESTINATION:
			reason = SMSRefusalDestination
		case integrationv1.FailureKind_FAILURE_KIND_OPTED_OUT:
			reason = SMSRefusalOptedOut
		case integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER:
			reason, detail = SMSRefusalDeadNumber, "not a valid mobile number"
		case integrationv1.FailureKind_FAILURE_KIND_CONTENT:
			reason = SMSRefusalContent
		case integrationv1.FailureKind_FAILURE_KIND_THROTTLED:
			if reply.GetCode() == "executor_saturated" {
				return SMSSent{}, ErrExecutorBusy
			}
			reason = SMSRefusalRate
		}
		code, err := strconv.Atoi(reply.GetCode())
		if err != nil {
			code = 0
		}
		return SMSSent{}, &SMSError{Code: code, Refusal: reason, Message: detail}
	case integrationv1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		// Neither verdict provides a confirmed provider message ID.
	}
	return SMSSent{}, ErrAmbiguous
}
