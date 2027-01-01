package trackingattempts

import (
	"context"

	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// VisitorMatch selects the Tracking attempts of the Visitor, by its id and its Event source together
// (events.VisitorRef).
func VisitorMatch(r events.VisitorRef) predicate.TrackingAttempt {
	if r.EventSourceID == nil {
		return trackingattempt.And(trackingattempt.VisitorID(r.VisitorID), trackingattempt.EventSourceIDIsNil())
	}
	return trackingattempt.And(trackingattempt.VisitorID(r.VisitorID), trackingattempt.EventSourceID(*r.EventSourceID))
}

// StitchVisitor attaches the earlier anonymous Tracking attempts of the Visitor to the Contact
// contactID, as events.StitchVisitor does its Events. An attempt that already names a Contact keeps it.
func StitchVisitor(ctx context.Context, s *scoped.Scoped, visitor events.VisitorRef, contactID int64) error {
	_, err := s.TrackingAttempt().Update().Where(VisitorMatch(visitor), trackingattempt.ContactIDIsNil()).SetContactID(contactID).Save(ctx)
	return err
}
