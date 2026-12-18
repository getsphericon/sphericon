// Package emailcallback validates executor responses before they become app delivery notices.
package emailcallback

import (
	"context"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
)

type Verifier struct{ executor providerexec.CallbackExecutor }

func New(executor providerexec.CallbackExecutor) *Verifier { return &Verifier{executor: executor} }

func (v *Verifier) Verify(ctx context.Context, req *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	if v.executor == nil {
		return nil, inbound.ErrUnavailable
	}
	out, err := v.executor.VerifyCallback(ctx, req)
	if err != nil {
		return nil, inbound.ErrUnavailable
	}
	switch out.GetOutcome() {
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNAUTHENTIC:
		return nil, inbound.ErrUnauthentic
	case v1.CallbackOutcome_CALLBACK_OUTCOME_MALFORMED:
		return nil, inbound.ErrMalformed
	case v1.CallbackOutcome_CALLBACK_OUTCOME_UNREADABLE:
		return nil, inbound.ErrUnreadable
	case v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED:
		return out, nil
	default:
		return nil, inbound.ErrUnavailable
	}
}

func Notices(out *v1.VerifyCallbackResponse) (inbound.Result, error) {
	// An email callback is acknowledged by its status code alone.
	if out.GetAcknowledgement() != nil {
		return inbound.Result{}, inbound.ErrUnreadable
	}
	var notices []*v1.DeliveryNotice
	switch result := out.GetResult().(type) {
	case nil:
	case *v1.VerifyCallbackResponse_Notices:
		notices = result.Notices.GetNotices()
	default:
		return inbound.Result{}, inbound.ErrUnreadable
	}
	var b inbound.Builder
	for _, notice := range notices {
		kind, known := noticeKind[notice.GetStatus()]
		if !known || notice.GetEmail() == nil {
			return inbound.Result{}, inbound.ErrUnreadable
		}
		details := notice.GetEmail()
		err := b.Notice(inbound.DeliveryNotice{
			ID: notice.GetEventId(), MessageID: notice.GetMessageId(), Kind: kind, Destination: notice.GetDestination(),
			Hard: details.GetHardBounce(), SendingDomain: details.GetSendingDomain(), Reason: details.GetReason(),
			StatusCode: details.GetEnhancedStatusCode(), TestSend: details.GetTestSend(),
		})
		if err != nil {
			return inbound.Result{}, err
		}
	}
	return b.Result(), nil
}

var noticeKind = map[v1.DeliveryStatus]inbound.Kind{
	v1.DeliveryStatus_DELIVERY_STATUS_BOUNCED:   inbound.Bounce,
	v1.DeliveryStatus_DELIVERY_STATUS_COMPLAINT: inbound.Complaint,
	v1.DeliveryStatus_DELIVERY_STATUS_DELIVERED: inbound.Delivery,
	v1.DeliveryStatus_DELIVERY_STATUS_DELAYED:   inbound.Delay,
	v1.DeliveryStatus_DELIVERY_STATUS_DROPPED:   inbound.Drop,
}
