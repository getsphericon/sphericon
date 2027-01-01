// Package capturedmessages is the store of Captured messages (ADR 0058): what a Test inbox
// kept instead of sending it out. It is the one place their rows are written (review rule 5);
// the Test inbox provider reaches it through the messaging.Capturer this module binds to a
// Workspace and an Integration, and the site API reads it through List.
//
// Every method takes the Workspace's *scoped.Scoped, so a Workspace only ever sees its own.
package capturedmessages

import (
	"context"
	"fmt"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedheader"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagesurface"
)

// Module holds the one setting a capture needs, how many Captured messages a Workspace keeps, and
// the clock the Instance-wide Purge counts back from. The Workspace comes with each other call.
type Module struct {
	kept int
	now  func() time.Time
}

// New builds the module: a Workspace keeps its newest `kept` Captured messages (at least one); now
// is the Instance clock (app.Clock) a retention is counted back from.
func New(kept int, now func() time.Time) *Module {
	return &Module{kept: max(kept, 1), now: now}
}

// Capturer is the messaging.Capturer of one Workspace's Test inbox: what it is sent is kept as
// a Captured message owned by that Workspace and Integration.
func (m *Module) Capturer(s *scoped.Scoped, integrationID int64) messaging.Capturer {
	return capturer{s: s, integrationID: integrationID, kept: m.kept}
}

type capturer struct {
	s             *scoped.Scoped
	integrationID int64
	kept          int
}

// surfaceOf is the stored surface of a send's: a preference message is never sent through a Test
// inbox, so it has none.
func surfaceOf(s messagesurface.Surface) (capturedsurface.Surface, error) {
	switch s {
	case messagesurface.Broadcast:
		return capturedsurface.Broadcast, nil
	case messagesurface.Automation:
		return capturedsurface.Automation, nil
	case messagesurface.Transactional:
		return capturedsurface.Transactional, nil
	case messagesurface.Confirmation:
		return capturedsurface.Confirmation, nil
	case messagesurface.Test:
		return capturedsurface.Test, nil
	case messagesurface.Preference:
		return "", fmt.Errorf("capturedmessages: a %q message is not kept by a Test inbox", s)
	}
	return "", fmt.Errorf("capturedmessages: unknown surface %q", s)
}

// Capture keeps the message. The From is flagged when it is not on a verified Sending domain of
// the Workspace, the way the gate at a provider that delivers outside would refuse it.
func (c capturer) Capture(ctx context.Context, captured messaging.Captured) error {
	msg := captured.Message
	verified, err := sendingdomains.NewVerification().HasFrom(ctx, c.s, msg.From)
	if err != nil {
		return fmt.Errorf("capturedmessages: check sending domain: %w", err)
	}
	recipient, err := emailaddress.Parse(msg.To)
	if err != nil {
		return fmt.Errorf("capturedmessages: the recipient: %w", err)
	}
	origin := lo.FromPtr(msg.Origin)
	asked := messagesurface.Test
	if msg.Origin != nil {
		asked = origin.Surface
	}
	surface, err := surfaceOf(asked)
	if err != nil {
		return err
	}
	create := c.s.CapturedMessage().Create().
		SetIntegrationID(c.integrationID).
		SetSurface(surface).
		SetRecipient(recipient.String()).
		SetFromEmail(msg.From).
		SetSubject(msg.Subject).
		SetHTML(msg.HTML).
		SetText(msg.Text).
		SetHeaders(lo.Map(captured.Headers, func(h messaging.Header, _ int) capturedheader.Header {
			return capturedheader.Header{Name: h.Name, Value: h.Value}
		})).
		SetLinks(captured.Links).
		SetFromUnverified(!verified)
	if msg.FromName != "" {
		create.SetFromName(msg.FromName)
	}
	if !origin.Source.IsZero() {
		create.SetSendingSource(origin.Source.Kind()).SetNillableAutomationID(origin.Source.AutomationRef()).
			SetNillableTopicID(origin.Source.TopicRef())
	}
	if origin.OutboundMessageID != 0 {
		create.SetOutboundMessageID(origin.OutboundMessageID)
	}
	if err := create.Exec(ctx); err != nil {
		return fmt.Errorf("capturedmessages: keep message: %w", err)
	}
	return c.trim(ctx)
}

// trim deletes what lies beyond the newest `kept` messages of the Workspace. It runs after the
// insert has committed, as a statement of its own: concurrent captures each insert and then trim, and
// whichever trim runs last started after every insert had committed, so it sees them all and the
// Workspace ends at the cap. (Holding a lock instead would serialize every send through a Test inbox.)
// A capture inside a wider transaction would lose that guarantee, so none runs in one.
func (c capturer) trim(ctx context.Context) error {
	edge, err := c.s.CapturedMessage().Query().
		Order(ent.Desc(capturedmessage.FieldCreatedAt), ent.Desc(capturedmessage.FieldID)).
		Offset(c.kept - 1).First(ctx)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("capturedmessages: find the cap: %w", err)
	}
	// The kept-th newest message is the oldest one kept: everything sorting before it goes.
	_, err = c.s.CapturedMessage().Delete().Where(capturedmessage.Or(
		capturedmessage.CreatedAtLT(edge.CreatedAt),
		capturedmessage.And(capturedmessage.CreatedAt(edge.CreatedAt), capturedmessage.IDLT(edge.ID)),
	)).Exec(ctx)
	if err != nil {
		return fmt.Errorf("capturedmessages: trim to the newest %d: %w", c.kept, err)
	}
	return nil
}

// Purge deletes the Captured messages of every Workspace that are older than retention, in batches
// of batch rows so a large backlog never holds a long lock, and returns how many went. It is
// Instance-wide, so it takes the access across Workspaces as its scope; a retention of zero or less
// deletes nothing.
func (m *Module) Purge(ctx context.Context, u *scoped.Unscoped, retention time.Duration, batch int) (int64, error) {
	if retention <= 0 {
		return 0, nil
	}
	cutoff := m.now().Add(-retention)
	expired := db.BatchBy(batch, capturedmessage.FieldID, capturedmessage.CreatedAtLT(cutoff))
	total, err := drain.Batches(batch, func() (int, error) {
		n, err := u.CapturedMessage.Delete().Where(expired).Exec(ctx)
		if err != nil {
			return 0, fmt.Errorf("capturedmessages: purge expired: %w", err)
		}
		return n, nil
	})
	return int64(total), err
}

// ErrNotFound reports a Captured message that does not exist in the Workspace.
var ErrNotFound = validation.NotFound("capturedmessages: captured message not found", i18n.ErrorsCapturedMessageNotFound)

// Get returns one Captured message of the Workspace, or ErrNotFound.
func (m *Module) Get(ctx context.Context, s *scoped.Scoped, id int64) (*ent.CapturedMessage, error) {
	row, err := s.CapturedMessage().Query().Where(capturedmessage.ID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("capturedmessages: get: %w", err)
	}
	return row, nil
}

// Delete removes one Captured message of the Workspace, or reports ErrNotFound.
func (m *Module) Delete(ctx context.Context, s *scoped.Scoped, id int64) error {
	n, err := s.CapturedMessage().Delete().Where(capturedmessage.ID(id)).Exec(ctx)
	if err != nil {
		return fmt.Errorf("capturedmessages: delete: %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteAll removes every Captured message of the Workspace.
func (m *Module) DeleteAll(ctx context.Context, s *scoped.Scoped) error {
	if _, err := s.CapturedMessage().Delete().Exec(ctx); err != nil {
		return fmt.Errorf("capturedmessages: delete all: %w", err)
	}
	return nil
}

// List returns one page of the Workspace's Captured messages, newest first: the one list /ui and /api both read (ADR 0342).
func (m *Module) List(ctx context.Context, s *scoped.Scoped, p pagination.Params, search string) (pagination.Page[*ent.CapturedMessage], error) {
	return pagination.List(ctx, p, listQuery(s, search).
		Order(ent.Desc(capturedmessage.FieldCreatedAt), ent.Desc(capturedmessage.FieldID)))
}

// listQuery is the Captured messages a search lets through.
func listQuery(s *scoped.Scoped, search string) *ent.CapturedMessageQuery {
	q := s.CapturedMessage().Query()
	if search != "" {
		q.Where(capturedmessage.Or(capturedmessage.RecipientContainsFold(search), capturedmessage.SubjectContainsFold(search)))
	}
	return q
}

// Naming matches the Captured messages that hold an address of addresses: as the recipient, or in the
// headers as a visible copy or as where a reply goes. A hidden copy (Bcc) is not kept.
func Naming(addresses ...string) predicate.CapturedMessage {
	return capturedmessage.Or(append([]predicate.CapturedMessage{capturedmessage.RecipientIn(addresses...)},
		lo.Map(addresses, func(address string, _ int) predicate.CapturedMessage { return inHeaders(address) })...)...)
}

// inHeaders matches the Captured messages whose Cc or Reply-To header names address. The mail builder writes an
// address in angle brackets, so one that another ends with does not match.
func inHeaders(address string) predicate.CapturedMessage {
	return func(s *sql.Selector) {
		// raw sql: ent has no predicate over the elements of a JSON array of objects.
		s.Where(sql.P(func(b *sql.Builder) {
			b.WriteString("EXISTS (SELECT 1 FROM jsonb_array_elements(").Ident(s.C(capturedmessage.FieldHeaders)).
				WriteString(") AS h WHERE h->>'name' IN ('Cc', 'Reply-To') AND strpos(h->>'value', ").Arg("<" + address + ">").WriteString(") > 0)")
		}))
	}
}
