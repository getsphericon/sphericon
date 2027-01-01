package businesseventintake

import (
	"context"
	"errors"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers"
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

// attempted is what one attempt at an operation came to.
type attempted struct {
	outcome businesseventprocessing.OperationOutcome
	// identified is the Contact of the delivery's latest Identify, 0 when it resolved none.
	identified int64
	// leftOut names what an accepted operation's claim of a person was written without.
	leftOut []businesseventprocessing.LeftOut
}

func (m *Module) recordBusinessOperation(ctx context.Context, ts *scoped.Scoped, row *ent.Connection, delivery *ent.BusinessEventDelivery, position int, operations []*v1.EventSourceResult) (attempted, error) {
	operation := operations[position]
	identified := delivery.IdentifiedContact
	var subject string
	if previous := businesseventprocessing.IdentifyBefore(delivery.Operations[:position]); previous >= 0 {
		subject = operations[previous].GetUserId()
	}
	in := eventrecording.BusinessEvent{
		ConnectionID: row.ID, DeliveryKey: delivery.DeliveryKey, Position: position,
		Operation: operation, ReceivedAt: delivery.CreatedAt, IdentifiedContact: identified,
		IdentifiedSubject: subject, Deals: connections.DealOrdersOf(row),
	}
	if operation.GetOrder() != nil {
		done, err := m.recordOrder(ctx, ts, row, in)
		done.identified = identified
		return done, err
	}
	selection, answerErr := m.connections.SelectedConsentAnswer(ctx, row, operation.GetTrack().GetConsentSubmission())
	if answerErr != nil {
		return attempted{}, answerErr
	}
	if answer := selection.Answer; answer != nil {
		form := selection.Form
		in.ConsentEvidence = &confirmations.Evidence{
			Wording: answer.GetWording(),
			Source:  form.GetDisplayName() + " (" + form.GetId() + ")",
			Brand:   answer.GetBrand(),
		}
	}
	var record eventrecording.BusinessRecord
	var err error
	if delivery.Operations[position].Kind == businesseventprocessing.Identify {
		// A new Identify starts a new person context even when the claim is refused.
		var person eventrecording.BusinessPerson
		person, err = m.recording.IdentifyBusinessEventIn(ctx, ts, in)
		identified = person.ContactID
		record = eventrecording.BusinessRecord{Taken: identified != 0, LeftOut: person.LeftOut}
	} else {
		var before connectionsubscribers.Covered
		if in.ConsentEvidence != nil {
			if before, err = m.connections.CoveredSubscriberIn(ctx, ts, row.ID, operation.GetEmail()); err != nil {
				return attempted{}, err
			}
		}
		record, err = m.recording.RecordBusinessEventIn(ctx, ts, in)
		if err == nil && record.Consented != 0 {
			err = m.connections.RecordSubscriberIn(ctx, ts, row.ID, connections.RecordSubscriberInInput{ContactID: record.Consented, Email: operation.GetEmail(), Before: before})
		}
	}
	switch {
	case errors.Is(err, orders.ErrConflictingFact):
		return attempted{outcome: businesseventprocessing.OperationConflict, identified: identified, leftOut: record.LeftOut}, nil
	case errors.Is(err, events.ErrRejected), errors.Is(err, events.ErrReservedAction), validation.IsRefusal(err):
		return attempted{outcome: businesseventprocessing.OperationRefused, identified: identified}, nil
	case err != nil:
		return attempted{}, err
	case !record.Taken:
		return attempted{outcome: businesseventprocessing.OperationIgnored, identified: identified}, nil
	default:
		return attempted{outcome: businesseventprocessing.OperationAccepted, identified: identified, leftOut: record.LeftOut}, nil
	}
}
