package exportstream

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/sendingsource"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
)

// MessagesSchema is the TypeSpec row schema (openapi component) a MessageRow encodes to.
const MessagesSchema = "ExportMessageRow"

// MessageRow is one line of the Outbound messages stream, the contract's ExportMessageRow:
// delivery provenance and outcome, never a subject or a body. Every key is always present,
// an absent value is null, ids are decimal strings like everywhere in /api.
type MessageRow struct {
	ID                int64               `json:"id,string"`
	Kind              string              `json:"kind"`
	Channel           string              `json:"channel"`
	Destination       *string             `json:"destination"`
	Status            string              `json:"status"`
	SkippedReason     *skipreason.Reason  `json:"skipped_reason"`
	Failure           *string             `json:"failure"`
	ContactID         *int64              `json:"contact_id,string"`
	BroadcastID       *int64              `json:"broadcast_id,string"`
	AutomationID      *int64              `json:"automation_id,string"`
	AutomationRunID   *int64              `json:"automation_run_id,string"`
	AutomationVersion *int                `json:"automation_version"`
	AutomationStepID  *automationstep.ID  `json:"automation_step_id"`
	IntegrationID     *int64              `json:"integration_id,string"`
	TemplateID        *int64              `json:"template_id,string"`
	SendingSource     *sendingsource.Kind `json:"sending_source"`
	SendingDomain     *string             `json:"sending_domain"`
	ProviderMessageID *string             `json:"provider_message_id"`
	ClaimedAt         time.Time           `json:"claimed_at"`
	SentAt            *time.Time          `json:"sent_at"`
	DeliveredAt       *time.Time          `json:"delivered_at"`
	BouncedAt         *time.Time          `json:"bounced_at"`
	UndeliveredAt     *time.Time          `json:"undelivered_at"`
	UndeliveredCode   *string             `json:"undelivered_code"`
	ComplainedAt      *time.Time          `json:"complained_at"`
	OpenedAt          *time.Time          `json:"opened_at"`
	ClickedAt         *time.Time          `json:"clicked_at"`
	Captured          bool                `json:"captured"`
	// Tracked and TrackingWithdrawnAt are the two facts of the message's tracking (ADR 0120): it
	// is tracked while the first holds and the second is absent. TrackingDecidedAt is when a render
	// decided the first: absent for a message no render decided (Tracked false) and for one sent
	// before the moment was recorded (Tracked true).
	Tracked             bool       `json:"tracked"`
	TrackingDecidedAt   *time.Time `json:"tracking_decided_at"`
	TrackingWithdrawnAt *time.Time `json:"tracking_withdrawn_at"`
	CreatedAt           time.Time  `json:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at"`
}

// Position is the row's (updated_at, id).
func (r MessageRow) Position() Cursor { return Cursor{At: r.UpdatedAt, ID: r.ID} }

func messageRow(m *ent.OutboundMessage) MessageRow {
	return MessageRow{
		ID:                  m.ID,
		Kind:                m.Kind.String(),
		Channel:             string(m.Channel),
		Destination:         lo.EmptyableToPtr(m.Destination),
		Status:              m.Status.String(),
		SkippedReason:       m.SkippedReason,
		Failure:             m.Failure,
		ContactID:           m.ContactID,
		BroadcastID:         m.BroadcastID,
		AutomationID:        m.AutomationID,
		AutomationRunID:     m.AutomationRunID,
		AutomationVersion:   versionNumber(m),
		AutomationStepID:    m.AutomationStepID,
		IntegrationID:       m.IntegrationID,
		TemplateID:          m.TemplateID,
		SendingSource:       m.SendingSource,
		SendingDomain:       m.SendingDomain,
		ProviderMessageID:   m.ProviderMessageID,
		ClaimedAt:           m.ClaimedAt.UTC(),
		SentAt:              utc(m.SentAt),
		DeliveredAt:         utc(m.DeliveredAt),
		BouncedAt:           utc(m.BouncedAt),
		UndeliveredAt:       utc(m.UndeliveredAt),
		UndeliveredCode:     m.UndeliveredCode,
		ComplainedAt:        utc(m.ComplainedAt),
		OpenedAt:            utc(m.OpenedAt),
		ClickedAt:           utc(m.ClickedAt),
		Captured:            m.Captured,
		Tracked:             m.Tracked,
		TrackingDecidedAt:   utc(m.TrackingDecidedAt),
		TrackingWithdrawnAt: utc(m.TrackingWithdrawnAt),
		CreatedAt:           m.CreatedAt.UTC(),
		UpdatedAt:           m.UpdatedAt.UTC(),
	}
}

// versionNumber is the number of the Automation version that sent the message, loaded with it; nil
// for a message of no Automation.
func versionNumber(m *ent.OutboundMessage) *int {
	if m.Edges.AutomationVersion == nil {
		return nil
	}
	return &m.Edges.AutomationVersion.Version
}

// Messages serves a page of the Workspace's Outbound messages stream.
func (st *Streams) Messages(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]MessageRow, error) {
		rows, err := s.OutboundMessage().Query().
			Where(predicate.OutboundMessage(Seek(after))).
			WithAutomationVersion(func(q *ent.AutomationVersionQuery) {
				q.Select(automationversion.FieldVersion)
			}).
			Order(Order).
			Limit(n).
			All(ctx)
		if err != nil {
			return nil, err
		}
		return lo.Map(rows, func(m *ent.OutboundMessage, _ int) MessageRow { return messageRow(m) }), nil
	})
}
