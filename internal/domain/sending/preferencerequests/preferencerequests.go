// Package preferencerequests queues and delivers fresh Preference page links (ADR 0121).
package preferencerequests

import (
	"context"
	"errors"
	"fmt"

	"github.com/oklog/ulid/v2"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Budget is shared with confirmation emails for each Destination. A request with a signed link from
// a message is held to the Workspace's cap alone; one from a link the external API made takes the
// Instance's too (ADR 0315).
type Budget interface {
	TakeConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)
	TakeLinkConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)
	TakeTelegramPreference(ctx context.Context, workspaceID int64, destination string) (ratelimit.Refusal, error)
}

// Module accepts requests and delivers their messages through Outbound send.
type Module struct {
	bus    *events.Bus
	budget Budget
	out    *outboundmessages.Module
}

// New builds the module for fresh Preference page links.
func New(bus *events.Bus, budget Budget, out *outboundmessages.Module) *Module {
	return &Module{bus: bus, budget: budget, out: out}
}

// takeEmail reserves one email of a Destination from the Workspace.
type takeEmail func(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)

// PageRequest is a request for a fresh link made on a Preference page: where the link goes, and the
// language of the page, which the message's own words are in.
type PageRequest struct {
	Target   linktarget.Preference
	Language i18n.Language
}

// Ask queues one fresh link for the Destination of a verified Preference page link from a message. A
// recipient who cannot receive the link for any reason still gets the same answer.
func (m *Module) Ask(ctx context.Context, s *scoped.Scoped, in PageRequest) error {
	return m.ask(ctx, s, in, m.budget.TakeLinkConfirmation)
}

func (m *Module) ask(ctx context.Context, s *scoped.Scoped, in PageRequest, email takeEmail) error {
	target := in.Target
	recipient, availability, err := evaluate(ctx, s, target)
	if err != nil || availability != Available {
		return err
	}
	refusal, err := m.reserve(ctx, s.WorkspaceID(), target, email)
	if err != nil || refusal.Wait > 0 {
		return err
	}
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		contactID, err := contactlock.New().Referenced(ctx, ts, recipient.contact.ID)
		if err != nil || contactID == 0 {
			return err
		}
		return m.bus.EnqueueIn(ctx, ts, SendArgs{
			WorkspaceID: ts.WorkspaceID(), ContactID: contactID, Request: ulid.Make().String(),
			Channel: target.Channel, Destination: target.Destination, IntegrationID: recipient.integrationID,
			Language: in.Language,
		}, nil)
	})
}

func (m *Module) reserve(ctx context.Context, workspaceID int64, target linktarget.Preference, email takeEmail) (ratelimit.Refusal, error) {
	switch target.Channel {
	case channels.Email:
		return email(ctx, workspaceID, emailaddress.Address(target.Destination))
	case channels.Telegram:
		return m.budget.TakeTelegramPreference(ctx, workspaceID, target.Destination)
	case channels.SMS, channels.WhatsApp:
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
func (m *Module) AvailableFor(ctx context.Context, s *scoped.Scoped, target linktarget.Preference) (Availability, error) {
	_, availability, err := evaluate(ctx, s, target)
	return availability, err
}

func evaluate(ctx context.Context, s *scoped.Scoped, target linktarget.Preference) (recipient, Availability, error) {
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
	case channels.SMS, channels.WhatsApp:
		return recipient{}, Unavailable, nil
	}
	return resolve(ctx, s, target)
}

type recipient struct {
	contact       *ent.Contact
	integrationID int64
	// workspace is set for an email link alone: it names the sender.
	workspace *ent.Workspace
}

func resolve(ctx context.Context, s *scoped.Scoped, target linktarget.Preference) (recipient, Availability, error) {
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
		return recipient{contact: holder, workspace: ws}, Available, err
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
	case channels.SMS, channels.WhatsApp:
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
	Language      i18n.Language    `json:"language"`
}

// Kind identifies the job in River.
func (SendArgs) Kind() string { return "send_preference" }

// InsertOpts gives the job its retry budget.
func (SendArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: 10} }

// The failures of a message left for a retry that no longer sends it: its recipient is gone (the
// Contact is erased, or the Destination is no longer its own), or the email to send it by is.
var (
	errUnavailable = messagefailure.Cause(messagefailure.RecipientUnavailable)
	errNotSetUp    = messagefailure.Cause(messagefailure.NotSetUp)
)

// Deliver rechecks the Contact, Destination and sender, then delivers through the Outbound send. When
// they no longer stand it sends nothing and ends what an earlier attempt left (EndQueued).
func (m *Module) Deliver(ctx context.Context, s *scoped.Scoped, args SendArgs, attempt jobrun.Attempt) jobrun.Outcome {
	target := linktarget.Preference{
		WorkspaceID: s.WorkspaceID(), Channel: args.Channel, Destination: args.Destination, IntegrationID: args.IntegrationID,
	}
	recipient, availability, err := resolve(ctx, s, target)
	if err != nil {
		return jobrun.Outcome{Err: fmt.Errorf("preference link: resolve recipient: %w", err)}
	}
	if availability == NoSender {
		return m.out.EndQueued(ctx, s, outboundmessages.EndQueuedInput{Key: outboundmessages.PreferenceKey(args.Request), Cause: errNotSetUp, Attempt: attempt})
	}
	if availability != Available || recipient.contact.ID != args.ContactID {
		return m.out.EndQueued(ctx, s, outboundmessages.EndQueuedInput{Key: outboundmessages.PreferenceKey(args.Request), Cause: errUnavailable, Attempt: attempt})
	}
	message := outboundmessages.PreferenceMessage{Request: args.Request, Target: target, Contact: recipient.contact, Language: args.Language}
	if recipient.workspace != nil {
		message.Sender = workspaces.PreferenceEmailOf(recipient.workspace, args.Language)
	}
	return m.out.SendQueued(ctx, s, outboundmessages.Preference(message), attempt)
}
