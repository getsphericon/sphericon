// Package emailcallback validates executor responses before they become app delivery notices.
package emailcallback

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

type Verifier struct{ executor providerexec.CallbackExecutor }

func New(executor providerexec.CallbackExecutor) *Verifier { return &Verifier{executor: executor} }

func (v *Verifier) Verify(ctx context.Context, req *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	if v.executor == nil {
		return nil, inboundfacts.ErrUnavailable
	}
	out, err := v.executor.VerifyCallback(ctx, req)
	if err != nil {
		return nil, inboundfacts.ErrUnavailable
	}
	switch out.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return nil, inboundfacts.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return nil, inboundfacts.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNREADABLE:
		return nil, inboundfacts.ErrUnreadable
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		return out, nil
	default:
		return nil, inboundfacts.ErrUnavailable
	}
}

func Notices(out *v1.VerifyCallbackResponse) (inboundfacts.Result, error) {
	// An email callback is acknowledged by its status code alone.
	if out.GetAcknowledgement() != nil {
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	var notices []*v1.DeliveryNotice
	switch result := out.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_Notices:
		notices = result.Notices.GetNotices()
	default:
		return inboundfacts.Result{}, inboundfacts.ErrUnreadable
	}
	var b inboundfacts.Builder
	for _, notice := range notices {
		kind, known := noticeKind[notice.GetStatus()]
		if !known || notice.GetEmail() == nil {
			return inboundfacts.Result{}, inboundfacts.ErrUnreadable
		}
		details := notice.GetEmail()
		err := b.Notice(inboundfacts.DeliveryNotice{
			ID: notice.GetEventId(), MessageID: notice.GetMessageId(), Kind: kind, Destination: notice.GetDestination(),
			Hard: details.GetHardBounce(), SendingDomain: details.GetSendingDomain(), Reason: details.GetReason(),
			StatusCode: details.GetEnhancedStatusCode(), TestSend: details.GetTestSend(),
		})
		if err != nil {
			return inboundfacts.Result{}, err
		}
	}
	return b.Result(), nil
}

var noticeKind = map[v1.DeliveryStatus]inboundfacts.Kind{
	v1.DeliveryStatus_DELIVERY_STATUS_BOUNCED:   inboundfacts.Bounce,
	v1.DeliveryStatus_DELIVERY_STATUS_COMPLAINT: inboundfacts.Complaint,
	v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED: inboundfacts.Delivery,
	v1.DeliveryStatus_DELIVERY_STATUS_DELAYED:   inboundfacts.Delay,
	v1.DeliveryStatus_DELIVERY_STATUS_DROPPED:   inboundfacts.Drop,
}
