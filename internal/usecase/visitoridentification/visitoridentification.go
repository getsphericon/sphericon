// Package visitoridentification is the use case of a Visitor identification, the Identify of the
// glossary (ADR 0072, ADR 0102): the /collect call that binds a Visitor to a Contact, the Link
// identity token a tracked link's click carries to the Workspace's site (ADR 0160), and the
// tracker's Telegram start link, which an Identity token gives to the Contact it proves (ADR 0171).
// It spans the proof (identitytokens), the Contact (contacts), the Visitor with its anonymous Events
// (visitors, which binds it and stitches them), its Bindings on every Channel (bindings), the click
// token (messagetoken) and the Telegram start link (integrations), so it composes their functions in
// one transaction.
package visitoridentification

import (
	"context"
	"errors"
	"strings"

	agents "github.com/monperrus/crawler-user-agents"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/identitytokens"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/visitoridentificationbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/trackingintake"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

// Input is an Identify call: the device and what it asserts about its Contact.
type Input struct {
	VisitorID string
	Email     *string
	Phone     *string
	SubjectID *string
	// IdentityToken proves the keys (ADR 0171): with it the keys are the token's, and a key sent
	// beside it must be the same. Empty for a claim.
	IdentityToken string
	Traits        map[string]any
	// The browser's time zone and language, guesses that only fill the Contact's (ADR 0072).
	TimeZone, Locale *string
}

// LinkIdentityInput is a Link identity token the tracker presents with its Visitor (ADR 0160).
type LinkIdentityInput struct {
	VisitorID string
	Token     string
	// UserAgent is the request's: a known crawler's binds nothing.
	UserAgent string
}

// StartLinkInput is the tracker's request of a Telegram start link for its Visitor.
type StartLinkInput struct {
	VisitorID string
	// IdentityToken, when given, makes the link the Contact's that the token proves.
	IdentityToken string
}

// UseCase identifies Visitors. Calls use the Workspace-scoped client supplied by the entry point.
type UseCase struct {
	bus      *events.Bus
	contacts *contacts.Module
	visitors *visitors.Module
	tokens   *identitytokens.Module
	owners   *bindings.Owners
}

// New builds Identify over the Contact, Visitor and Identity token owners. The bus opens the
// transaction that binds the Visitor and hands its Bindings to a proven Contact.
func New(bus *events.Bus, people *contacts.Module, visits *visitors.Module, tokens *identitytokens.Module, owners *bindings.Owners) *UseCase {
	return &UseCase{bus: bus, contacts: people, visitors: visits, tokens: tokens, owners: owners}
}

// LinkIdentity binds a Visitor through the identity token carried by a tracked link.
type LinkIdentity struct {
	bus      *events.Bus
	contacts *contacts.Module
	visitors *visitors.Module
	links    *messagetoken.Tracker
}

// NewLinkIdentity builds the binding operation over the tracker that verifies its token.
func NewLinkIdentity(bus *events.Bus, people *contacts.Module, visits *visitors.Module, links *messagetoken.Tracker) *LinkIdentity {
	return &LinkIdentity{bus: bus, contacts: people, visitors: visits, links: links}
}

// StartLinks issues a Telegram start link for a Visitor or its proven Contact.
type StartLinks struct {
	contacts     *contacts.Module
	visitors     *visitors.Module
	tokens       *identitytokens.Module
	integrations *integrations.StartLinks
}

// NewStartLinks builds link issuance over the Contact, Visitor and Identity token owners.
func NewStartLinks(people *contacts.Module, visits *visitors.Module, tokens *identitytokens.Module, bots *integrations.StartLinks) *StartLinks {
	return &StartLinks{contacts: people, visitors: visits, tokens: tokens, integrations: bots}
}

// ErrKeyMismatch refuses a proven identify that sends a key other than the one its token proves.
// An identify that names no visitor is visitors.ErrVisitorIDRequired, one that names no alias key
// of the Contact contacts.ErrIdentityRequired.
var ErrKeyMismatch = validation.Refuse("identify: a key sent with the identity token differs from the token's", i18n.ErrorsIdentityTokenKeyMismatch)

// phoneLeftOutNote is what Live Events says of an Identify stored without its phone.
const phoneLeftOutNote = "Stored, with a warning: the phone was left out, since it is no phone number or lacks its country code"

// Identify binds a Visitor to a Contact and asserts that Contact's alias keys (subject_id / email /
// phone), the core attributes its traits name (ADR 0072) and the defined Custom fields the other
// traits name; the collect key defines none (ADR 0171).
//
// Without an Identity token it is a claim: it finds or creates the Contact by any present alias key,
// gives a Contact it creates everything and one that exists only the attributes it has no value of,
// and binds the Visitor and stitches its earlier anonymous Events onto the Contact only while the
// Visitor is anonymous or already that Contact's.
//
// With one it is proven: the keys are the token's, it replaces the email and phone of the Contact
// its subject finds (ADR 0265) and writes its attributes, moves the Visitor to it, stitches its
// Events and hands the Contact the Visitor's Bindings on every Channel (ADR 0179).
// A token that does not verify refuses the call. A newly created Contact emits contact.created.
func (u *UseCase) Identify(ctx context.Context, s *ent.Scoped, input Input) error {
	// The tracker's entry (ADR 0260): the call is counted as read, then stored or refused.
	return eventintake.Intake(ctx, intakemetrics.TrackerEntry, 1, func(ctx context.Context) error {
		return u.identify(ctx, s, input)
	})
}

func (u *UseCase) identify(ctx context.Context, s *ent.Scoped, input Input) error {
	// The device is refused before the token is read.
	visitorID, err := visitors.VisitorID(input.VisitorID)
	if err != nil {
		return err
	}
	proven := input.IdentityToken != ""
	if input.IdentityToken != "" {
		p, err := u.tokens.Verify(ctx, s, input.IdentityToken)
		trackingintake.Verified(ctx, err == nil)
		if err != nil {
			return err
		}
		sent := contacts.AliasKeys{SubjectID: input.SubjectID, Email: input.Email, Phone: input.Phone}
		if !sent.AgreeWith(contacts.AliasKeys{SubjectID: p.SubjectID, Email: p.Email, Phone: p.Phone}) {
			return ErrKeyMismatch
		}
		input.SubjectID, input.Email, input.Phone = p.SubjectID, p.Email, p.Phone
	}
	// The keys are checked as they are written: a proven Identify's are the token's.
	if err := checkBounds(input); err != nil {
		return err
	}

	return u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// The token's keys are the customer's server vouching for them (ADR 0265).
		res, err := u.contacts.UpsertIn(ctx, ts, contactsource.Tracker, contacts.UpsertInput{
			SubjectID:       input.SubjectID,
			Email:           input.Email,
			Phone:           input.Phone,
			Traits:          input.Traits,
			GuessedTimeZone: input.TimeZone,
			GuessedLocale:   input.Locale,
			// A form's bad phone does not cost the person the email beside it (ADR 0356).
			LeavesOutBadPhone: true,
		}.Proven(proven))
		if err != nil {
			return err
		}
		c := res.Contact
		trackingintake.Attribute(trackingintake.At(ctx, 0), c.ID)
		if lo.Contains(res.Warnings, contacts.WarningPhoneConsentNotCarried) {
			trackingintake.Note(trackingintake.At(ctx, 0), contacts.PhoneConsentNotCarriedNote)
		}
		if strings.TrimSpace(lo.FromPtr(input.Phone)) != "" && res.Phone == nil {
			trackingintake.Note(trackingintake.At(ctx, 0), phoneLeftOutNote)
		}

		// A claim binds the Visitor and stitches its Events only while it is anonymous or already the
		// Contact's, and hands over none of its Bindings (ADR 0171).
		vis, err := u.visitors.BindIn(ctx, ts, visitors.BindInput{Visitor: visitors.Ref{VisitorID: visitorID}, ContactID: c.ID, Claimed: !proven})
		if err != nil {
			return err
		}
		if proven {
			if err := u.owners.HandOver(ctx, ts, vis, c); err != nil {
				return err
			}
		}
		intakemetrics.WrittenIn(ctx, ts)
		return nil
	})
}

// BindLinkIdentity binds the Visitor to the Contact a Link identity token names (ADR 0160), as a
// claim binds (ADR 0171): only while the Visitor is anonymous or already that Contact's, stitching
// its anonymous Events onto the Contact. It finds the Contact by the token alone, writes it nothing
// and hands it none of the Visitor's Bindings. A token that does not stand (another kind, past its
// exp, of another Workspace, signed with another key), a Contact that is gone, a Workspace that has
// turned Link identity tokens off since it signed one, and a request whose
// User-Agent names a known crawler bind nothing and are no error: the caller answers alike whatever
// the token binds, so a token cannot be probed.
func (u *LinkIdentity) BindLinkIdentity(ctx context.Context, s *ent.Scoped, in LinkIdentityInput) error {
	// The device is refused before the token is read, so a refusal says nothing of the token.
	visitorID, err := visitors.VisitorID(in.VisitorID)
	if err != nil {
		return err
	}
	if agents.IsCrawler(in.UserAgent) {
		return nil
	}
	id, ok := u.linkIdentityOf(in.Token)
	if !ok || id.WorkspaceID != s.WorkspaceID() {
		return nil
	}
	return u.bus.WithinScopedTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// Turning the switch off ends the tokens already sent too.
		ws, err := ts.Workspace(ctx)
		if err != nil || !ws.LinkIdentityEnabled {
			return err
		}
		c, err := u.contacts.Get(ctx, ts, id.ContactID)
		if errors.Is(err, contacts.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = u.visitors.BindIn(ctx, ts, visitors.BindInput{Visitor: visitors.Ref{VisitorID: visitorID}, ContactID: c.ID, Claimed: true})
		return err
	})
}

// linkIdentityOf is what a Link identity token names; ok is false for one that does not stand.
func (u *LinkIdentity) linkIdentityOf(token string) (id messagetoken.LinkIdentity, ok bool) {
	id, err := u.links.DecodeLinkIdentity(token)
	return id, err == nil
}

// checkBounds refuses the subject id and the browser's guesses of an Identify that are longer than the
// contract allows (visitoridentificationbounds.IdentifySubjectID, IdentifyTimeZone, IdentifyLocale).
// A phone too long to be one is a phone that does not parse, which the upsert leaves out.
func checkBounds(input Input) error {
	return validation.Fields(
		validation.MaxLength(fieldname.SubjectID, lo.FromPtr(input.SubjectID), visitoridentificationbounds.IdentifySubjectIDMaxLength),
		validation.MaxLength(fieldname.TimeZone, lo.FromPtr(input.TimeZone), visitoridentificationbounds.IdentifyTimeZoneMaxLength),
		validation.MaxLength(fieldname.Locale, lo.FromPtr(input.Locale), visitoridentificationbounds.IdentifyLocaleMaxLength),
	)
}

// StartLink issues the tracker's Telegram start link on the default bot. With an Identity token that
// verifies and a Contact its keys find, the link is that Contact's; otherwise it is the Visitor's,
// whose chat reaches no Contact until a proven Identify hands it over (ADR 0171). A token that does
// not verify refuses the call.
func (u *StartLinks) StartLink(ctx context.Context, s *ent.Scoped, input StartLinkInput) (integrations.StartLink, error) {
	if input.IdentityToken != "" {
		p, err := u.tokens.Verify(ctx, s, input.IdentityToken)
		if err != nil {
			return integrations.StartLink{}, err
		}
		c, err := u.contacts.Resolve(ctx, s, contacts.AliasKeys{SubjectID: p.SubjectID, Email: p.Email, Phone: p.Phone})
		if err != nil {
			return integrations.StartLink{}, err
		}
		if c != nil {
			return u.integrations.IssueStartLink(ctx, s, c.ID, nil)
		}
	}
	vis, err := u.visitors.EnsureIn(ctx, s, input.VisitorID)
	if err != nil {
		return integrations.StartLink{}, err
	}
	return u.integrations.IssueVisitorStartLink(ctx, s, vis.ID)
}
