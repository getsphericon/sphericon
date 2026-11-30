package events

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
)

// StitchVisitor attaches the Visitor visitorID's earlier anonymous Events to the Contact contactID
// (GLOSSARY: Identify), so pre-identify behavior becomes visible to segmentation. An Event that
// already names a Contact keeps it.
func StitchVisitor(ctx context.Context, s *ent.Scoped, visitorID string, contactID int64) error {
	if _, err := s.TrackingAttempt().Update().Where(trackingattempt.VisitorID(visitorID), trackingattempt.ContactIDIsNil()).SetContactID(contactID).Save(ctx); err != nil {
		return err
	}
	_, err := s.Event().Update().
		Where(
			event.VisitorID(visitorID),
			event.ContactIDIsNil(),
		).
		SetContactID(contactID).
		Save(ctx)
	return err
}
