package exportstream

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// EventsSchema is the TypeSpec row schema (openapi component) an EventRow encodes to.
const EventsSchema = "ExportEventRow"

// EventRow is one line of the Events stream, the contract's ExportEventRow: every key is
// always present, an absent value is null, ids are decimal strings like everywhere in /api.
type EventRow struct {
	ID         int64          `json:"id,string"`
	Action     string         `json:"action"`
	Properties map[string]any `json:"properties"`
	ContactID  *int64         `json:"contactId,string"`
	VisitorID  *string        `json:"visitorId"`
	// VisitorNamespace is whose id VisitorID is (ADR 0236); null for an Event with no visitor.
	VisitorNamespace *visitornamespace.Namespace `json:"visitorNamespace"`
	SubjectID        string                      `json:"subjectId"`
	Email            *string                     `json:"email"`
	Phone            *string                     `json:"phone"`
	OccurredAt       time.Time                   `json:"occurredAt"`
	CreatedAt        time.Time                   `json:"createdAt"`
	UpdatedAt        time.Time                   `json:"updatedAt"`
	// WrittenXID is the transaction that last wrote the row, the cursor\'s position (ADR 0251); never encoded.
	WrittenXID uint64 `json:"-"`
}

// Position is the row's (written_xid, id).
func (r EventRow) Position() Cursor { return Cursor{XID: r.WrittenXID, ID: r.ID} }

func eventRow(e *ent.Event) EventRow {
	return EventRow{
		ID:               e.ID,
		Action:           e.Action,
		Properties:       lo.Ternary(e.Properties == nil, map[string]any{}, e.Properties),
		ContactID:        e.ContactID,
		VisitorID:        e.VisitorID,
		VisitorNamespace: visitorNamespace(e),
		SubjectID:        e.SubjectID,
		Email:            addressString(e.Email),
		Phone:            e.Phone,
		OccurredAt:       e.OccurredAt.UTC(),
		CreatedAt:        e.CreatedAt.UTC(),
		UpdatedAt:        e.UpdatedAt.UTC(),
		WrittenXID:       e.WrittenXid,
	}
}

// visitorNamespace is whose id the Event's visitor id is: its Event source's platform's word (the
// edge is loaded), the tracker's without one, and none for an Event with no visitor.
func visitorNamespace(e *ent.Event) *visitornamespace.Namespace {
	switch {
	case e.VisitorID == nil:
		return nil
	case e.Edges.EventSource == nil:
		return new(visitornamespace.Tracker)
	}
	return new(visitornamespace.OfPlatform(string(e.Edges.EventSource.Platform)))
}

// utc is t in UTC, nil staying nil: rows carry one time zone whatever the session had.
func utc(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	return new(t.UTC())
}

// Events serves a page of the Workspace's Events stream.
func (st *Streams) Events(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]EventRow, error) {
		rows, err := s.Event().Query().
			Where(predicate.Event(Seek(after))).
			WithEventSource().
			Order(Order).
			Limit(n).
			All(ctx)
		if err != nil {
			return nil, err
		}
		return lo.Map(rows, func(e *ent.Event, _ int) EventRow { return eventRow(e) }), nil
	})
}
