// Package preferencerequests queues and delivers fresh Preference page links (ADR 0121).
package preferencerequests

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Budget is shared with confirmation emails for each Email Destination.
type Budget interface {
	TakeConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)
	TakeTelegramPreference(ctx context.Context, workspaceID int64, destination string) (ratelimit.Refusal, error)
}

// Module accepts requests and delivers their messages through Outbound send.
type Module struct {
	bus    *events.Bus
	budget Budget
	out    *outboundmessages.Module
	now    func() time.Time
}

// New builds the module for fresh Preference page links on the Instance clock.
func New(bus *events.Bus, budget Budget, out *outboundmessages.Module, now func() time.Time) *Module {
	return &Module{bus: bus, budget: budget, out: out, now: now}
}

// Ask queues one fresh link for the Destination of a verified Preference page link. A recipient
// who cannot receive the link for any reason still gets the same answer.
func (m *Module) Ask(ctx context.Context, s *ent.Scoped, target linktarget.Preference) error {
	recipient, availability, err := evaluate(ctx, s, target)
	if err != nil || availability != Available {
		return err
	}
	refusal, err := m.reserve(ctx, s.WorkspaceID(), target)
	if err != nil || refusal.Wait > 0 {
		return err
	}
	return m.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		contactID, err := contactlock.New().Referenced(ctx, ts, recipient.contact.ID)
		if err != nil || contactID == 0 {
			return err
		}
		return q.Enqueue(ctx, SendArgs{
			WorkspaceID: ts.WorkspaceID(), ContactID: contactID, Request: ulid.Make().String(),
			Channel: target.Channel, Destination: target.Destination, IntegrationID: recipient.integrationID,
		}, nil)
	})
}

func (m *Module) reserve(ctx context.Context, workspaceID int64, target linktarget.Preference) (ratelimit.Refusal, error) {
	switch target.Channel {
	case channels.Email:
		return m.budget.TakeConfirmation(ctx, workspaceID, emailaddress.Address(target.Destination))
	case channels.Telegram:
		return m.budget.TakeTelegramPreference(ctx, workspaceID, target.Destination)
	case channels.SMS:
	}
	return ratelimit.Refusal{}, errors.New("preference link: unsupported channel")
}

// Availability is whether the Destination can receive a new Preference page link now.
type Availability uint8

const (
	Unavailable Availability = iota
	Available
	CannotDeliver
	NoSender
)

// AvailableFor reads the same deliverability decision Ask uses, without taking from the budget.
func (m *Module) AvailableFor(ctx context.Context, s *ent.Scoped, target linktarget.Preference) (Availability, error) {
	_, availability, err := evaluate(ctx, s, target)
	return availability, err
}

func evaluate(ctx context.Context, s *ent.Scoped, target linktarget.Preference) (recipient, Availability, error) {
	decision, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{
		Channel: target.Channel, Destination: target.Destination, Mode: eligibility.Preference(),
	})
	if err != nil {
		return recipient{}, Unavailable, err
	}
	if decision.Reason == skipreason.Suppressed {
		return recipient{}, CannotDeliver, nil
	}
	if !decision.Eligible {
		return recipient{}, Unavailable, nil
	}
	switch target.Channel {
	case channels.Email:
	case channels.Telegram:
		if target.IntegrationID == 0 {
			return recipient{}, Unavailable, nil
		}
	case channels.SMS:
		return recipient{}, Unavailable, nil
	}
	return resolve(ctx, s, target)
}

type recipient struct {
	contact       *ent.Contact
	integrationID int64
	sender        workspaces.ConfirmationEmail
}

func resolve(ctx context.Context, s *ent.Scoped, target linktarget.Preference) (recipient, Availability, error) {
	switch target.Channel {
	case channels.Email:
		ws, err := s.Workspace(ctx)
		if err != nil {
			return recipient{}, Unavailable, err
		}
		if !workspaces.HasConfirmationEmail(ws) {
			return recipient{}, NoSender, nil
		}
		holder, err := s.Contact().Query().Where(contact.EmailEQ(emailaddress.Address(target.Destination))).Only(ctx)
		if ent.IsNotFound(err) {
			return recipient{}, Unavailable, nil
		}
		return recipient{contact: holder, sender: workspaces.PreferenceEmailOf(ws)}, Available, err
	case channels.Telegram:
		row, err := bindings.NewReads().TelegramRecipient(ctx, s, target.Destination, target.IntegrationID)
		if err != nil || row == nil {
			return recipient{}, Unavailable, err
		}
		holder, err := s.Contact().Get(ctx, lo.FromPtr(row.ContactID))
		if ent.IsNotFound(err) {
			return recipient{}, Unavailable, nil
		}
		return recipient{contact: holder, integrationID: row.IntegrationID}, Available, err
	case channels.SMS:
		return recipient{}, Unavailable, nil
	}
	return recipient{}, Unavailable, nil
}

// SendArgs holds a single request, its Contact (for Erasure) and its exact delivery Destination.
type SendArgs struct {
	jobkind.Workspace

	ContactID     int64            `json:"contact_id"`
	Request       string           `json:"request"`
	Channel       channels.Channel `json:"channel"`
	Destination   string           `json:"destination"`
	IntegrationID int64            `json:"integration_id,omitempty"`
}

// Kind identifies the job in River.
func (SendArgs) Kind() string { return jobkind.SendPreference.Kind }

// InsertOpts gives the job its retry budget.
func (SendArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 10} }

// Deliver rechecks the Contact, Destination and sender, then delivers through the Outbound send.
func (m *Module) Deliver(ctx context.Context, s *ent.Scoped, args SendArgs, attempt jobrun.Attempt) jobrun.Outcome {
	target := linktarget.Preference{
		WorkspaceID: s.WorkspaceID(), Channel: args.Channel, Destination: args.Destination, IntegrationID: args.IntegrationID,
	}
	recipient, availability, err := resolve(ctx, s, target)
	if err != nil {
		return jobrun.Outcome{Err: fmt.Errorf("preference link: resolve recipient: %w", err)}
	}
	if availability != Available || recipient.contact.ID != args.ContactID {
		return jobrun.Outcome{}
	}
	req := outboundmessages.Preference(args.Request, target, recipient.contact, recipient.sender)
	res, err := m.out.Send(ctx, s, req)
	switch {
	case errors.Is(err, outboundmessages.ErrInProgress):
		return jobrun.Outcome{Wait: 30 * time.Second}
	case err != nil:
		if attempt.Final(err) {
			err = errors.Join(err, m.out.MarkFailed(ctx, s, req.Key, err))
		}
		return jobrun.Outcome{Err: err}
	}
	switch res.Outcome {
	case outboundmessages.Held, outboundmessages.Deferral:
		return jobrun.Outcome{Wait: res.Retry(0, m.now()).After}
	case outboundmessages.Sent, outboundmessages.Unconfirmed, outboundmessages.Skipped, outboundmessages.Failed,
		outboundmessages.Refused, outboundmessages.Withdrawn:
	}
	return jobrun.Outcome{}
}
