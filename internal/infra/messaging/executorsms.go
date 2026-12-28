package messaging

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/vocabulary/smsrefusal"
)

// ExecutorSMSSender sends app-rendered SMS through the selected provider executor.
type ExecutorSMSSender struct {
	Settings      map[string]string
	Authorization AccountAuthorization
	Executor      providerexec.SMSExecutor
	// CallbackSetup says whether the app set the sender's callbacks at the Integration's hook,
	// so a STOP reply is read.
	CallbackSetup CallbackSetup
}

// RequiresUnsubscribeLink says whether a marketing message must carry an opt-out that works when the
// recipient cannot reply: a sender whose callbacks the app did not register may have no working reply
// webhook.
func (s ExecutorSMSSender) RequiresUnsubscribeLink() bool {
	return s.CallbackSetup != CallbacksRegistered
}

func (s ExecutorSMSSender) Send(ctx context.Context, msg SMSMessage) (SMSSent, error) {
	callback := msg.StatusCallback
	if !s.Authorization.DeliveryReports {
		callback = ""
	}
	reply, err := s.Executor.SendSMS(ctx, &integrationv1.SendSMSRequest{
		ProviderId:          string(s.Authorization.Provider),
		SettingsVersion:     s.Authorization.SettingsVersion,
		Credentials:         s.Authorization.Credentials,
		Settings:            s.Settings,
		To:                  msg.To,
		Body:                msg.Body,
		DeliveryCallbackUrl: callback,
	})
	if err != nil {
		return SMSSent{}, CallError(err)
	}
	switch reply.GetOutcome() {
	case integrationv1.SendOutcome_SEND_OUTCOME_ACCEPTED:
		if id := reply.GetMessageId(); id != "" {
			return SMSSent{ID: id}, nil
		}
	case integrationv1.SendOutcome_SEND_OUTCOME_REFUSED:
		if err := executorRefusal(reply.GetDiagnostic(), reply.GetFailureKind(), reply.GetRetryAfter()); err != nil {
			return SMSSent{}, err
		}
		reason, detail := smsrefusal.Ambiguous, "provider refused the message"
		switch reply.GetFailureKind() {
		default:
			// A definite refusal with no reliable recipient or sender diagnosis.
		case integrationv1.FailureKind_FAILURE_KIND_DESTINATION:
			reason = smsrefusal.Destination
		case integrationv1.FailureKind_FAILURE_KIND_OPTED_OUT:
			reason = smsrefusal.OptedOut
		case integrationv1.FailureKind_FAILURE_KIND_DEAD_NUMBER:
			reason, detail = smsrefusal.DeadNumber, "not a valid mobile number"
		case integrationv1.FailureKind_FAILURE_KIND_CONTENT:
			reason = smsrefusal.Content
		}
		return SMSSent{}, &SMSError{Code: int(reply.GetErrorCode()), Refusal: reason, Message: detail}
	case integrationv1.SendOutcome_SEND_OUTCOME_UNSPECIFIED, integrationv1.SendOutcome_SEND_OUTCOME_UNCONFIRMED:
		// Neither verdict provides a confirmed provider message ID.
	}
	return SMSSent{}, diagnosticError(ErrAmbiguous, reply.GetDiagnostic())
}
