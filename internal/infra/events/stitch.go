package events

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// VisitorRef names a Visitor in the Events and Tracking attempts: its id and the Event source whose
// anonymousId it is (ADR 0236), nil for the tracker's. The two are separate namespaces, so a match
// is always on both: an anonymousId of an Event source is never the tracker's visitor of the same text.
type VisitorRef struct {
	EventSourceID *int64
	VisitorID     string
	// Namespace is the word of the Visitor's namespace (the tracker's, or its Event source's platform),
	// which an Erasure carries into the contact.erased Event; it selects nothing, EventSourceID does.
	Namespace visitornamespace.Namespace
}

// EventMatch selects the Events of the Visitor.
func (r VisitorRef) EventMatch() predicate.Event {
	if r.EventSourceID == nil {
		return event.And(event.VisitorID(r.VisitorID), event.EventSourceIDIsNil())
	}
	return event.And(event.VisitorID(r.VisitorID), event.EventSourceID(*r.EventSourceID))
}

// AttemptMatch selects the Tracking attempts of the Visitor.
func (r VisitorRef) AttemptMatch() predicate.TrackingAttempt {
	if r.EventSourceID == nil {
		return trackingattempt.And(trackingattempt.VisitorID(r.VisitorID), trackingattempt.EventSourceIDIsNil())
	}
	return trackingattempt.And(trackingattempt.VisitorID(r.VisitorID), trackingattempt.EventSourceID(*r.EventSourceID))
}

// StitchVisitor attaches the earlier anonymous Events and Tracking attempts of the Visitor to the
// Contact contactID (GLOSSARY: Identify), so pre-identify behavior becomes visible to segmentation.
// The Visitor is matched by its id and its Event source together (VisitorRef): an Event source's
// anonymousId never stitches the tracker's Events of the same text. An Event that already names a
// Contact keeps it. It returns how many Events it attached.
func StitchVisitor(ctx context.Context, s *ent.Scoped, visitor VisitorRef, contactID int64) (int, error) {
	if _, err := s.TrackingAttempt().Update().Where(visitor.AttemptMatch(), trackingattempt.ContactIDIsNil()).SetContactID(contactID).Save(ctx); err != nil {
		return 0, err
	}
	return s.Event().Update().
		Where(
			visitor.EventMatch(),
			event.ContactIDIsNil(),
		).
		SetContactID(contactID).
		Save(ctx)
}
