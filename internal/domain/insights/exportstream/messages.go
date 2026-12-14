package exportstream

import (
	"context"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automationversion"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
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
	DeliveryState     string              `json:"deliveryState"`
	SkippedReason     *skipreason.Reason  `json:"skippedReason"`
	Failure           *string             `json:"failure"`
	ContactID         *int64              `json:"contactId,string"`
	BroadcastID       *int64              `json:"broadcastId,string"`
	AutomationID      *int64              `json:"automationId,string"`
	AutomationRunID   *int64              `json:"automationRunId,string"`
	AutomationVersion *int                `json:"automationVersion"`
	AutomationStepID  *automationstep.ID  `json:"automationStepId"`
	IntegrationID     *int64              `json:"integrationId,string"`
	TemplateID        *int64              `json:"templateId,string"`
	SendingSource     *sendingsource.Kind `json:"sendingSource"`
	SendingDomain     *string             `json:"sendingDomain"`
	ProviderMessageID *string             `json:"providerMessageId"`
	ClaimedAt         time.Time           `json:"claimedAt"`
	SentAt            *time.Time          `json:"sentAt"`
	DeliveredAt       *time.Time          `json:"deliveredAt"`
	BouncedAt         *time.Time          `json:"bouncedAt"`
	UndeliveredAt     *time.Time          `json:"undeliveredAt"`
	UndeliveredCode   *string             `json:"undeliveredCode"`
	ComplainedAt      *time.Time          `json:"complainedAt"`
	OpenedAt          *time.Time          `json:"openedAt"`
	ClickedAt         *time.Time          `json:"clickedAt"`
	Captured          bool                `json:"captured"`
	// Tracked and TrackingWithdrawnAt are the two facts of the message's tracking (ADR 0120): it
	// is tracked while the first holds and the second is absent. TrackingDecidedAt is when a render
	// decided the first: absent for a message no render decided (Tracked false) and for one sent
	// before the moment was recorded (Tracked true).
	Tracked             bool       `json:"tracked"`
	TrackingDecidedAt   *time.Time `json:"trackingDecidedAt"`
	TrackingWithdrawnAt *time.Time `json:"trackingWithdrawnAt"`
	CreatedAt           time.Time  `json:"createdAt"`
	UpdatedAt           time.Time  `json:"updatedAt"`
	// WrittenXID is the transaction that last wrote the row, the cursor\'s position (ADR 0251); never encoded.
	WrittenXID uint64 `json:"-"`
}

// Position is the row's (written_xid, id).
func (r MessageRow) Position() Cursor { return Cursor{XID: r.WrittenXID, ID: r.ID} }

func messageRow(m *ent.OutboundMessage) MessageRow {
	return MessageRow{
		ID:                  m.ID,
		Kind:                m.Kind.String(),
		Channel:             string(m.Channel),
		Destination:         lo.EmptyableToPtr(m.Destination),
		DeliveryState:       m.DeliveryState.String(),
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
		WrittenXID:          m.WrittenXid,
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

// Messages serves a page of the Workspace's Outbound messages stream: the messages that have an
// Outcome. A pending claim is not exported (ADR 0246), so one a Deferral, a Hold or a stopped source
// deletes was never seen.
func (st *Streams) Messages(ctx context.Context, s *ent.Scoped, token string, limit int) (Page, error) {
	if !st.offered() {
		return Page{}, ErrNotOffered
	}
	return Read(token, limit, func(after Cursor, n int) ([]MessageRow, error) {
		rows, err := s.OutboundMessage().Query().
			Where(predicate.OutboundMessage(Seek(after)), outboundmessage.DeliveryStateNEQ(outboundmessage.DeliveryStatePending)).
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
