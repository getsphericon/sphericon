package callbackinterpretation

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/storeorderprocessing"
)

func businessOperations(operations []*v1.EventSourceResult, allowOrder bool) []storeorderprocessing.Operation {
	results := make([]storeorderprocessing.Operation, len(operations))
	for position, operation := range operations {
		kind := storeorderprocessing.Other
		switch operation.GetOperation().(type) {
		case *v1.EventSourceResult_Identify:
			kind = storeorderprocessing.Identify
		case *v1.EventSourceResult_Track:
			kind = storeorderprocessing.Track
		case *v1.EventSourceResult_Order:
			kind = storeorderprocessing.Order
		}
		results[position] = storeorderprocessing.Plan(kind, allowOrder, operation.GetIgnore().GetReason())
	}
	return results
}

func (m *OrderHooks) recordBusinessOperation(ctx context.Context, ts *ent.Scoped, row *ent.Connection, delivery *ent.StoreOrderEvent, position int, operations []*v1.EventSourceResult) (storeorderprocessing.OperationOutcome, int64, error) {
	operation := operations[position]
	identified := delivery.IdentifiedContact
	var subject string
	if previous := storeorderprocessing.IdentifyBefore(delivery.Operations[:position]); previous >= 0 {
		subject = operations[previous].GetUserId()
	}
	in := eventrecording.BusinessEvent{
		ConnectionID: row.ID, DeliveryKey: delivery.DeliveryKey, Position: position,
		Operation: operation, ReceivedAt: delivery.CreatedAt, IdentifiedContact: identified,
		IdentifiedSubject: subject,
	}
	if operation.GetOrder() != nil {
		outcome, err := m.recordOrder(ctx, ts, row, in)
		switch outcome {
		case storeorderprocessing.Applied:
			return storeorderprocessing.OperationAccepted, identified, err
		case storeorderprocessing.Conflict:
			return storeorderprocessing.OperationConflict, identified, err
		case storeorderprocessing.Ignored:
			return storeorderprocessing.OperationIgnored, identified, err
		default:
			return storeorderprocessing.OperationRefused, identified, err
		}
	}
	selection, answerErr := m.connections.SelectedConsentAnswer(ctx, row, operation.GetTrack().GetConsentSubmission())
	if answerErr != nil {
		return "", 0, answerErr
	}
	if answer := selection.Answer; answer != nil {
		form := selection.Form
		in.ConsentEvidence = &confirmations.Evidence{
			Wording: answer.GetWording(),
			Source:  form.GetDisplayName() + " (" + form.GetId() + ")",
			Brand:   answer.GetBrand(),
		}
	}
	worked := false
	var err error
	if delivery.Operations[position].Kind == storeorderprocessing.Identify {
		// A new Identify starts a new person context even when the claim is refused.
		identified, err = m.recording.IdentifyBusinessEventIn(ctx, ts, in)
		worked = err == nil && identified != 0
	} else {
		worked, err = m.recording.RecordBusinessEventIn(ctx, ts, in)
	}
	switch {
	case errors.Is(err, events.ErrRejected), errors.Is(err, events.ErrReservedAction), validation.IsRefusal(err):
		return storeorderprocessing.OperationRefused, identified, nil
	case err != nil:
		return "", 0, err
	case !worked:
		return storeorderprocessing.OperationIgnored, identified, nil
	default:
		return storeorderprocessing.OperationAccepted, identified, nil
	}
}
