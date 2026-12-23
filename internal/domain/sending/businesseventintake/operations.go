package businesseventintake

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

func businessOperations(operations []*v1.EventSourceResult, allowOrder bool) []businesseventprocessing.Operation {
	results := make([]businesseventprocessing.Operation, len(operations))
	for position, operation := range operations {
		kind := businesseventprocessing.Other
		switch operation.GetOperation().(type) {
		case *v1.EventSourceResult_Identify:
			kind = businesseventprocessing.Identify
		case *v1.EventSourceResult_Track:
			kind = businesseventprocessing.Track
		case *v1.EventSourceResult_Order:
			kind = businesseventprocessing.Order
		}
		results[position] = businesseventprocessing.Plan(kind, allowOrder, operation.GetIgnore().GetReason())
	}
	return results
}

func (m *Module) recordBusinessOperation(ctx context.Context, ts *ent.Scoped, row *ent.Connection, delivery *ent.BusinessEventDelivery, position int, operations []*v1.EventSourceResult) (businesseventprocessing.OperationOutcome, int64, error) {
	operation := operations[position]
	identified := delivery.IdentifiedContact
	var subject string
	if previous := businesseventprocessing.IdentifyBefore(delivery.Operations[:position]); previous >= 0 {
		subject = operations[previous].GetUserId()
	}
	in := eventrecording.BusinessEvent{
		ConnectionID: row.ID, DeliveryKey: delivery.DeliveryKey, Position: position,
		Operation: operation, ReceivedAt: delivery.CreatedAt, IdentifiedContact: identified,
		IdentifiedSubject: subject,
	}
	if operation.GetOrder() != nil {
		outcome, err := m.recordOrder(ctx, ts, row, in)
		return outcome, identified, err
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
	if delivery.Operations[position].Kind == businesseventprocessing.Identify {
		// A new Identify starts a new person context even when the claim is refused.
		identified, err = m.recording.IdentifyBusinessEventIn(ctx, ts, in)
		worked = err == nil && identified != 0
	} else {
		worked, err = m.recording.RecordBusinessEventIn(ctx, ts, in)
	}
	switch {
	case errors.Is(err, events.ErrRejected), errors.Is(err, events.ErrReservedAction), validation.IsRefusal(err):
		return businesseventprocessing.OperationRefused, identified, nil
	case err != nil:
		return "", 0, err
	case !worked:
		return businesseventprocessing.OperationIgnored, identified, nil
	default:
		return businesseventprocessing.OperationAccepted, identified, nil
	}
}
