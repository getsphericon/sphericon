// Package confirmationrequests is the Confirmation request (ADR 0013): one double opt-in
// confirmation email to a Contact's address, asked for by the Workspace (a Member, the API, MCP) or
// by the person (the page of an expired link). A request is decided now and its email is sent by a
// job through the Outbound send, so a Hold delays it as it delays a Broadcast and it never falls back
// to the System sender. Who asked decides what an opt-out of everything does: it refuses the
// Workspace's request and leaves the person's. Whoever asks, a Destination gets at most
// throttle.ConfirmationsPerDestinationDay confirmation emails from a Workspace in 24 hours. Those the
// Workspace or a Form submit asks for are also at most throttle.ConfirmationsPerDestinationInstanceDay
// from every Workspace of the Instance together; a request with a signed link from a message is not
// (ADR 0315).
package confirmationrequests

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/oklog/ulid/v2"
	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/ratelimit"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// Status is what became of a Confirmation request that was not refused.
type Status string

const (
	// Accepted: the confirmation email is on its way.
	Accepted Status = "accepted"
	// Confirmed: the address is verified and holds a Confirmation, and gets no email.
	Confirmed Status = "confirmed"
)

// The refusals of a request the Workspace makes. A Workspace with no confirmation email set up is
// workspaces.ErrConfirmationEmailRequired; one over the limit is a *ratelimit.WaitError.
var (
	// ErrContactNotFound: no such Contact in the Workspace.
	ErrContactNotFound = validation.NotFound("confirmation request: contact not found", i18n.ErrorsContactNotFound)
	// ErrNoEmail: the Contact has no email address to confirm.
	ErrNoEmail = validation.RefuseField(fieldname.Email, "confirmation request: the contact has no email", i18n.ErrorsContactEmailMissing)
	// ErrSuppressed: the address is suppressed, which no confirmation email passes.
	ErrSuppressed = validation.Conflict("confirmation request: the address is suppressed", i18n.ErrorsConfirmationRequestSuppressed)
	// ErrUnsubscribedEverything: the address opted out of everything, and only the person returns
	// (ADR 0121): soliciting re-permission from them is itself a violation.
	ErrUnsubscribedEverything = validation.Conflict("confirmation request: the address opted out of everything", i18n.ErrorsConfirmationRequestUnsubscribedEverything)
)

// Budget counts the confirmation emails of a Destination, in a Workspace and across the Instance
// (ADRs 0013, 0025 and 0315). Each method reserves one and returns the zero Refusal when it was
// granted: TakeConfirmation and TakeConfirmationIn under both caps, TakeLinkConfirmation, for a
// request with a signed link from a message, under the Workspace's alone. *throttle.Attempts satisfies it.
type Budget interface {
	TakeConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)
	TakeLinkConfirmation(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)
	TakeConfirmationIn(ctx context.Context, bus *events.Bus, scope *scoped.Scoped, destination emailaddress.Address) (ratelimit.Refusal, error)
}

// Module decides Confirmation requests and sends their emails.
type Module struct {
	bus         *events.Bus
	budget      Budget
	out         *outboundmessages.Module
	eligibility *eligibility.Module
	contacts    *contacts.Module
	optOuts     *unsubscribes.Module
	now         func() time.Time
}

// New builds the module over the bus its requests queue their jobs through, the budget that limits
// them, Outbound send, the Contacts whose return it records, the opt-outs and the Instance clock.
func New(bus *events.Bus, budget Budget, out *outboundmessages.Module, people *contacts.Module, optOuts *unsubscribes.Module, now func() time.Time) *Module {
	return &Module{bus: bus, budget: budget, out: out, eligibility: eligibility.New(), contacts: people, optOuts: optOuts, now: now}
}

// AskByWorkspace is a Confirmation request a Member, the API or MCP makes for the Contact
// contactID. It is refused while the Workspace has no confirmation email set up, for a Contact with
// no address, and for an address that is suppressed or opted out of everything, naming which; one
// over the limit is a *ratelimit.WaitError. A verified address that holds a Confirmation gets nothing
// and is Confirmed; one that is not verified gets the email, whose link verifies it (ADR
// 0428). It works whether or not the Workspace requires a Verified address.
func (m *Module) AskByWorkspace(ctx context.Context, s *scoped.Scoped, contactID int64) (Status, error) {
	if err := m.setUp(ctx, s); err != nil {
		return "", err
	}
	c, err := s.Contact().Get(ctx, contactID)
	if ent.IsNotFound(err) {
		return "", ErrContactNotFound
	}
	if err != nil {
		return "", fmt.Errorf("confirmation request: read the contact: %w", err)
	}
	typed := lo.FromPtr(c.Email)
	address := typed.String()
	if address == "" {
		return "", ErrNoEmail
	}
	// A refusal comes first: a suppressed address that holds a Confirmation can receive nothing, which
	// the Workspace is told.
	dec, err := m.eligibility.Check(ctx, s, eligibility.CheckInput{Channel: channels.Email, Destination: address, Mode: eligibility.ConfirmationByWorkspace()})
	if err != nil {
		return "", err
	}
	switch dec.Reason {
	case skipreason.Suppressed:
		return "", ErrSuppressed
	case skipreason.UnsubscribedEverything:
		return "", ErrUnsubscribedEverything
	case skipreason.UnsubscribedSource, skipreason.ControlGroup, skipreason.NoConfirmation, skipreason.AddressNotVerified:
		// The Workspace's mode names no Sending source, meets no Control group and asks for no
		// Confirmation nor a Verified address: never given.
	case skipreason.NoDestination, skipreason.ContactErased, skipreason.NoLocalTime, skipreason.FrequencyCap:
		// Outbound send's reasons, which Send-eligibility never gives.
	}
	// No reason (the zero value): eligible.
	confirmed, err := holdsConfirmation(ctx, s, address)
	if err != nil {
		return "", err
	}
	if confirmed && isVerified(c) {
		return Confirmed, nil
	}
	refusal, err := m.budget.TakeConfirmation(ctx, s.WorkspaceID(), typed)
	if err != nil {
		return "", fmt.Errorf("confirmation request: take the limit: %w", err)
	}
	if refusal.Wait > 0 {
		return "", &ratelimit.WaitError{Policy: ratelimit.PolicyConfirmation, Refusal: refusal, At: m.now()}
	}
	return Accepted, m.enqueue(ctx, s, outboundmessages.AskedByWorkspace, linktarget.Confirmation{ContactID: c.ID, Destination: address})
}

// takeEmail reserves one confirmation email of a Destination from the Workspace.
type takeEmail func(ctx context.Context, workspaceID int64, destination emailaddress.Address) (ratelimit.Refusal, error)

// AskByPerson is a Confirmation request the person makes from the page of an expired link (ADR
// 0013), for the Destination and Contact the link names. Only a Suppression stops it. Its answer
// says nothing about an address: an address over its limit, suppressed, or no longer the Contact's
// (the Contact erased or its address changed) gets no email and the answer is Accepted all the same.
// An address that holds a Confirmation is Confirmed, unless the link's Contact has it and it is not
// verified (ADR 0428). It is refused only while the Workspace has no
// confirmation email set up.
func (m *Module) AskByPerson(ctx context.Context, s *scoped.Scoped, link linktarget.Confirmation) (Status, error) {
	return m.askByPerson(ctx, s, link, m.budget.TakeLinkConfirmation)
}

// askByPerson is AskByPerson under the caps take holds the request to.
func (m *Module) askByPerson(ctx context.Context, s *scoped.Scoped, link linktarget.Confirmation, take takeEmail) (Status, error) {
	if err := m.setUp(ctx, s); err != nil {
		return "", err
	}
	// A link that names no address holds none: the empty address holds no Confirmation and is no
	// Contact's, so the answer is Accepted.
	parsed, _ := emailaddress.Parse(link.Destination) //nolint:errcheck // see above
	address := parsed.String()
	if address == "" {
		return Accepted, nil
	}
	confirmed, err := holdsConfirmation(ctx, s, address)
	if err != nil {
		return "", err
	}
	c, err := s.Contact().Get(ctx, link.ContactID)
	if err != nil && !ent.IsNotFound(err) {
		return "", fmt.Errorf("confirmation request: read the contact: %w", err)
	}
	holds := err == nil && lo.FromPtr(c.Email).String() == address
	if confirmed && link.FormEngagementConsentAt == 0 && (!holds || isVerified(c)) {
		return Confirmed, nil
	}
	if !holds {
		return Accepted, nil
	}
	dec, err := m.eligibility.Check(ctx, s, eligibility.CheckInput{Channel: channels.Email, Destination: address, Mode: eligibility.ConfirmationByPerson()})
	if err != nil {
		return "", err
	}
	if !dec.Eligible {
		return Accepted, nil
	}
	refusal, err := take(ctx, s.WorkspaceID(), parsed)
	if err != nil {
		return "", fmt.Errorf("confirmation request: take the limit: %w", err)
	}
	if refusal.Wait > 0 {
		return Accepted, nil
	}
	return Accepted, m.enqueue(ctx, s, outboundmessages.AskedByPerson, link)
}

// AskByFormIn queues the confirmation email in the Form submit's transaction. It reports whether the
// Workspace has that email set up: without it nothing is asked. A
// Suppression or the per-address budget that holds the email back is not reported, and the visitor
// receives the same successful response in every case.
func (m *Module) AskByFormIn(ctx context.Context, s *scoped.Scoped, target linktarget.Confirmation) (bool, error) {
	if err := m.setUp(ctx, s); err != nil {
		if errors.Is(err, workspaces.ErrConfirmationEmailRequired) {
			return false, nil
		}
		return false, err
	}
	address, err := emailaddress.Parse(target.Destination)
	if err != nil {
		return true, err
	}
	dec, err := m.eligibility.Check(ctx, s, eligibility.CheckInput{
		Channel: channels.Email, Destination: address.String(), Mode: eligibility.ConfirmationByPerson(),
	})
	if err != nil || !dec.Eligible {
		return true, err
	}
	refusal, err := m.budget.TakeConfirmationIn(ctx, m.bus, s, address)
	if err != nil || refusal.Wait > 0 {
		return true, err
	}
	return true, m.bus.EnqueueIn(ctx, s, job(s.WorkspaceID(), outboundmessages.AskedByPerson, target), nil)
}

// Page is what the confirmation page of a link shows (ADR 0013): whether the link has expired, and
// the Workspace that sent it, by its name and its Brand kit as it stands.
type Page struct {
	Expired       bool
	WorkspaceName string
	Brand         brandkits.Kit
}

// ErrLinkGone refuses the page of a link whose Workspace is gone: the link leads nowhere, as an
// invalid one does.
var ErrLinkGone = validation.InvalidReference("confirmation request: the link's workspace is gone", i18n.ErrorsTrackingLinkInvalid)

// ReadPage reads what the confirmation page of a link of the Workspace of s shows; expired is the
// link's own. A Workspace erased since leaves nothing to show.
func (m *Module) ReadPage(ctx context.Context, s *scoped.Scoped, expired bool) (Page, error) {
	ws, err := s.Workspace(ctx)
	if ent.IsNotFound(err) {
		return Page{}, ErrLinkGone
	}
	if err != nil {
		return Page{}, fmt.Errorf("confirmation page: read the workspace: %w", err)
	}
	if workspaces.DeletionStateOf(ws) == workspaces.StateErased {
		return Page{}, ErrLinkGone
	}
	kit, err := brandkits.New().Get(ctx, s)
	if err != nil {
		return Page{}, fmt.Errorf("confirmation page: read the brand kit: %w", err)
	}
	return Page{Expired: expired, WorkspaceName: ws.Name, Brand: kit}, nil
}

// setUp refuses a request while the Workspace has no confirmation email set up.
func (m *Module) setUp(ctx context.Context, s *scoped.Scoped) error {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return fmt.Errorf("confirmation request: read the workspace: %w", err)
	}
	return workspaces.RequireConfirmationEmail(ws)
}

// holdsConfirmation reports whether the address holds a Confirmation, whatever its provenance. One
// given through a Captured message's link is none: the person can still be sent the real request.
func holdsConfirmation(ctx context.Context, s *scoped.Scoped, address string) (bool, error) {
	ok, err := s.Confirmation().Query().Where(
		confirmation.ChannelEQ(channels.Email),
		confirmation.DestinationEQ(address),
		confirmation.Captured(false),
	).Exist(ctx)
	if err != nil {
		return false, fmt.Errorf("confirmation request: read the confirmation: %w", err)
	}
	return ok, nil
}

// isVerified reports whether the Contact's address is a Verified address. One verified in a Captured
// message is not: the person can still be sent the real request.
func isVerified(c *ent.Contact) bool { return contacts.VerificationOf(c).CountsFor(false) }

// enqueue queues the request's email, under a key of its own.
func (m *Module) enqueue(ctx context.Context, s *scoped.Scoped, by outboundmessages.ConfirmationAsker, target linktarget.Confirmation) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return m.bus.EnqueueIn(ctx, ts, job(ts.WorkspaceID(), by, target), nil)
	})
}

func job(workspaceID int64, by outboundmessages.ConfirmationAsker, target linktarget.Confirmation) SendArgs {
	return SendArgs{
		WorkspaceID: workspaceID,
		ContactID:   target.ContactID, AskedBy: by, Request: ulid.Make().String(), Destination: target.Destination,
		FormEngagementConsentAt: target.FormEngagementConsentAt, Form: target.Form,
	}
}

// SendArgs is the job of one Confirmation request's email: the Contact, who asked, and the
// request's own id, which keys its Outbound message.
type SendArgs struct {
	jobkind.Workspace

	ContactID int64                              `json:"contact_id"`
	AskedBy   outboundmessages.ConfirmationAsker `json:"asked_by"`
	Request   string                             `json:"request"`
	// Destination binds the request to the address it was asked for.
	Destination             string                       `json:"destination,omitempty"`
	FormEngagementConsentAt int64                        `json:"form_engagement_consent_at,omitempty"`
	Form                    *linktarget.ConfirmationForm `json:"form,omitempty"`
}

// Kind identifies the job in River.
func (SendArgs) Kind() string { return "send_confirmation" }

// Attempts is how many times a confirmation email is tried before it is given up.
const Attempts = 10

// InsertOpts gives the job its attempts.
func (SendArgs) InsertOpts() river.InsertOpts { return river.InsertOpts{MaxAttempts: Attempts} }

// The failures of a message left for a retry that no longer sends it.
var (
	errAddressChanged = messagefailure.Cause(messagefailure.AddressChanged)
	errNotSetUp       = messagefailure.Cause(messagefailure.NotSetUp)
)

// Deliver sends the email of a request, the Workspace's confirmation email as it stands now, to the
// Contact's address. A Contact gone since the request, one whose address changed since it was asked,
// or a confirmation email no longer set up, sends nothing and ends what an earlier attempt left
// (EndQueued). What the send comes to for the job is Outbound send's (SendQueued).
func (m *Module) Deliver(ctx context.Context, s *scoped.Scoped, args SendArgs, attempt jobrun.Attempt) jobrun.Outcome {
	key := outboundmessages.ConfirmationKey(args.Request)
	c, err := s.Contact().Get(ctx, args.ContactID)
	if ent.IsNotFound(err) {
		return m.out.EndQueued(ctx, s, outboundmessages.EndQueuedInput{Key: key, Cause: outboundmessages.ErrContactErased, Attempt: attempt})
	}
	if err != nil {
		return jobrun.Outcome{Err: fmt.Errorf("confirmation email: read the contact: %w", err)}
	}
	// What the request was decided on is that address's consent state, not the Contact's.
	if lo.FromPtr(c.Email).String() != args.Destination {
		return m.out.EndQueued(ctx, s, outboundmessages.EndQueuedInput{Key: key, Cause: errAddressChanged, Attempt: attempt})
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return jobrun.Outcome{Err: fmt.Errorf("confirmation email: read the workspace: %w", err)}
	}
	if !workspaces.HasConfirmationEmail(ws) {
		slog.InfoContext(ctx, "confirmation email: no longer set up, nothing sent", "workspace_id", ws.ID)
		return m.out.EndQueued(ctx, s, outboundmessages.EndQueuedInput{Key: key, Cause: errNotSetUp, Attempt: attempt})
	}
	return m.out.SendQueued(ctx, s, outboundmessages.Confirmation(outboundmessages.ConfirmationMessage{
		Request: args.Request, Contact: c, AskedBy: args.AskedBy, Email: workspaces.ConfirmationEmailOf(ws),
		FormEngagementConsentAt: args.FormEngagementConsentAt, Form: args.Form,
	}), attempt)
}
