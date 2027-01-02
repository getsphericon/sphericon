// Package contacterasure is the use case that erases a Contact's personal data (GDPR Art. 17,
// ADR 0021, ADR 0102). Deleting a Contact is Erasure: there is no softer variant. Every surface
// (the /ui SPA API, the external /api and so MCP) hands it a Workspace-scoped client
// and an Identifier and gets back nil or a domain error; none re-implements what is
// removed, anonymized or kept.
//
// The whole erasure is one transaction, opened through events.Bus.WithinScopedTx so the Contact
// change and its events commit together. It does not touch the job queue: a job queued or running
// when it commits runs as it would have, and what keeps the job from acting on the erased person is
// the job itself, whose worker loads the Contact (or the row the Contact's erasure removes) first and
// ends when it is gone (ADR 0021, "queued work is left to its workers"). Inside it the work
// is an ordered list of steps (see UseCase.steps), each a call to the module that owns the rows over
// the resolved Target: the use case reads the tables, and changes each only through its owner's
// erase function. What the foreign keys of the Contact row do is no step: deleting the row
// cascades to its Automation runs and their Step records, Rule firings, Bindings, Start tokens,
// Confirmations and Tag links, and sets null the Contact reference of its Broadcast recipients,
// Unsubscribes and Suppressions. A table a reader follows by its write stamp is not left to them: the
// Orders are detached by a step, since a foreign key's action stamps nothing (ADR 0417). An Ad audience (ADR 0402) needs no step: it keeps no record of who
// was sent, and its next list, which takes the place of the one before, leaves the erased person out.
// Extending Erasure (another identifier kind, another dependent table, another
// signal published in the same transaction) means resolving the new identifier into a Target,
// adding one step, or a foreign key that does the work, not a second code path. The Contact row
// goes last, through the contacts module's unchecked removal contactsunchecked.Module.DeleteIn. Each step is
// an unchecked operation of its owner's subpackage (`<module>unchecked`), which only a use case may
// import (ADR 0110), and so is the one that spans several owners: a refusal's reach-back for the
// subject's refused Destinations (reachbackunchecked), which the Erasure runs itself before it
// blanks what the reach-back finds the messages by (ADR 0113), as the refusal's own use case
// (internal/usecase/trackingwithdrawal) runs it.
package contacterasure

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations/confirmationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps/consentstampsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts/contactsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking/engagementtrackingunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders/ordersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions/suppressionsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes/unsubscribesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors/visitorsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/whatsappkeys/whatsappkeysunchecked"
	"github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reachbackunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints/webhookendpointsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults/workspaceresultsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries/businesseventdeliveriesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages/capturedmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/connectionsubscribers/connectionsubscribersunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap/frequencycapunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/deliveryperson"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts/trackingattemptsunchecked"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The refusals of an Erasure, one per meaning.
var (
	// ErrContactNotFound means the Contact id names no Contact in the Workspace.
	ErrContactNotFound = validation.NotFound("erasure: contact not found", i18n.ErrorsContactNotFound)
	// ErrIdentifier means a request named neither or both of an address and a visitor id, or an
	// empty visitor id.
	ErrIdentifier = validation.Refuse("erasure: exactly one of address or visitorId is required", i18n.ErrorsErasureIdentifier)
)

// Identifier names the data subject to erase: exactly one of a Contact's id, an address (an email
// address or a phone number with its country code), a visitor id and a User's id, an absent one nil
// or zero. An address with no Contact identifies the address itself,
// so what else carries it is removed or anonymized; a visitor id names the Contact the visitor is bound
// to or, for an anonymous Visitor with no Contact, the Visitor and its Events. A User's id names
// the Contact in the Workspace that refers to that User (ADR 0231): only the Instance's own User
// deletion names it, by EraseOfUsersIn.
type Identifier struct {
	ContactID int64
	// Address is read as the lookup reads it: one with an `@` is an email address, any other a
	// phone number.
	Address   *string
	VisitorID *string
	// VisitorNamespace is whose id VisitorID is: the tracker's when empty, else the platform of the
	// Event source of the Workspace whose Visitor it is (ADR 0236). The same text in two namespaces is
	// two Visitors.
	VisitorNamespace visitornamespace.Namespace
	UserID           int64
}

// subject is the checked Identifier Erase resolves: one of its fields is set, an address in its
// canonical form, the phone number's E.164.
type subject struct {
	ContactID        int64
	Email            emailaddress.Address
	Phone            string
	VisitorID        string
	VisitorNamespace visitornamespace.Namespace
	UserID           int64
}

// checked is the subject an Identifier names: exactly one of its fields is given (ErrIdentifier
// otherwise, and for an empty visitor id, which names nothing), and an address is refused
// (ErrInvalidAddress) unless it is a single plain email address or a phone number with its country
// code.
func (i Identifier) checked() (subject, error) {
	given := lo.Count([]bool{i.ContactID != 0, i.Address != nil, i.VisitorID != nil, i.UserID != 0}, true)
	if given != 1 || (i.VisitorID != nil && *i.VisitorID == "") {
		return subject{}, ErrIdentifier
	}
	out := subject{ContactID: i.ContactID, VisitorID: lo.FromPtr(i.VisitorID), VisitorNamespace: i.VisitorNamespace.OrTracker(), UserID: i.UserID}
	if i.Address != nil {
		var err error
		if out.Email, out.Phone, err = readAddress(*i.Address); err != nil {
			return subject{}, err
		}
	}
	return out, nil
}

// kind names the identifier for the contact.erased Event.
func (i subject) kind() contactevents.IdentifierKind {
	switch {
	case i.Email != "":
		return contactevents.IdentifiedByEmail
	case i.Phone != "":
		return contactevents.IdentifiedByPhone
	case i.VisitorID != "":
		return contactevents.IdentifiedByVisitorID
	case i.UserID != 0:
		return contactevents.IdentifiedByUserID
	}
	return contactevents.IdentifiedByContactID
}

// Requester is who asked for the Erasure: a User (Site) or an API token (External, MCP).
type Requester struct {
	Kind contactevents.RequesterKind
	ID   int64
}

// Target is a resolved data subject: what every step erases. Resolving an Identifier
// into a Target is the only place the identifier kind matters.
type Target struct {
	// Tracking consent left at dropped Destinations that nobody has since claimed.
	mergedTracking []heldDestination
	// ContactID is the Contact being erased; zero for an address or an anonymous
	// Visitor that has no Contact.
	ContactID int64
	// Visitors are the anonymous devices bound to the Contact, the tracker's and its Event sources';
	// their Events are erased with it.
	Visitors []events.VisitorRef
	// Email is the subject's address in its Email case; empty when it has none.
	Email string
	// Phone is the subject's phone number, in E.164: the Contact's, or the number named when no
	// Contact holds it; empty when the subject has none.
	Phone string
	// TelegramUsers are the Telegram users Bound to the Contact. They are read once, when the
	// Contact is resolved and locked: every step that names them runs before the Visitors step
	// deletes the Bindings.
	TelegramUsers []string
	// SubjectID is the customer's own id for the person (the Contact's subject_id, or
	// its sphericon id when it has none); only the contact.erased delivery carries it.
	// Empty for an address or a number alone: the address is never echoed into the message.
	SubjectID string
	// InDeliveries is what a kept Business event delivery may name the subject by (ADR 0337).
	InDeliveries businesseventdeliveriesunchecked.Subject
	// IdentifierKind is what the Identifier was.
	IdentifierKind contactevents.IdentifierKind
	// Requester is who asked.
	Requester Requester
}

// addresses is the Target's address as a list, empty when it has none: the form the owners'
// Erasure steps take addresses in.
func (t *Target) addresses() []string { return lo.Compact([]string{t.Email}) }

// destinations are the Target's address and its phone number: what a delivery record or a queued
// message names the subject by besides its Contact id.
func (t *Target) destinations() []string { return lo.Compact([]string{t.Email, t.Phone}) }

// step is one part of the erasure, run inside the transaction.
type step func(ctx context.Context, s *scoped.Scoped, t *Target) error

// UseCase erases data subjects. Every call receives the Workspace-scoped client (ADR 0017) built by
// the entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus  *events.Bus
	bulk *bulkerasure.Module
	// automationsRead names the Automation an opt-out of one is of, archived or not.
	automationsRead *automations.Module
	// topicsRead names the Topic an opt-out of one is of, archived or not.
	topicsRead *topics.Module
	// unsubs reads the opt-outs whose stops an Erasure keeps.
	unsubs *unsubscribes.Module
	// The Erasure steps of the owners' unchecked subpackages, which New builds (ADR 0110: only a
	// use case imports them), and the Contact's row lock.
	locks         *contactlock.Module
	contacts      *contactsunchecked.Module
	visitors      *visitorsunchecked.Module
	stamps        *consentstampsunchecked.Module
	whatsappKeys  *whatsappkeysunchecked.Module
	outbound      *outboundmessagesunchecked.Module
	counts        *frequencycapunchecked.Module
	captured      *capturedmessagesunchecked.Module
	optOuts       *unsubscribesunchecked.Module
	suppressions  *suppressionsunchecked.Module
	confirmations *confirmationsunchecked.Module
	subscribers   *connectionsubscribersunchecked.Module
	deliveries    *businesseventdeliveriesunchecked.Module
	events        *eventsunchecked.Module
	attempts      *trackingattemptsunchecked.Module
	results       *workspaceresultsunchecked.Module
	webhooks      *webhookendpointsunchecked.Module
	automations   *automationsunchecked.Module
	rules         *rulesunchecked.Module
	orders        *ordersunchecked.Module
	// sources are found again for the other Contacts whose Events an Erasure takes the address from.
	sources *contactsources.Module
	// chats reads the Telegram users Bound to the Contact.
	chats *bindings.Chats
	// people finds the Contacts that refer to a User.
	people *contacts.Module
	// tracking reads the Engagement tracking consent whose refusals an Erasure keeps, and
	// trackingSteps deletes its grants.
	tracking      *engagementtracking.Module
	trackingSteps *engagementtrackingunchecked.Module
	// reachBack takes what a refusal of the subject's Destinations deletes, should the Erasure come
	// before the refusal's own use case.
	reachBack *reachbackunchecked.Module
	// analytics records the removal the Analytics store (ADR 0347) and a Warehouse feed (ADR 0417)
	// apply to their copies.
	analytics *analyticsstore.Module
}

// ErasureOwners are the modules whose records Contact erasure reads, preserves, or removes.
type ErasureOwners struct {
	Contacts           *contacts.Module
	Unsubscribes       *unsubscribes.Module
	Chats              *bindings.Chats
	EngagementTracking *engagementtracking.Module
	OutboundMessages   *outboundmessages.Module
	Orders             *orders.Module
	Automations        *automations.Module
	Bulk               *bulkerasure.Module
	Topics             *topics.Module
	Analytics          *analyticsstore.Module
	Deliveries         *businesseventdeliveries.Module
	Results            *workspaceresults.Module
	Sources            *contactsources.Module
}

// New builds the Contact erasure use case over the bus whose transaction every erasure runs in,
// the contacts module whose unchecked removal of the Contact row it builds, the opt-outs whose
// standing stops it keeps, the chats whose Bindings to the Contact it reads, the Engagement
// tracking consent whose refusals it keeps, and the Outbound messages, Automations and Orders a
// refusal's reach-back deletes from, which it builds (reachbackunchecked) on the clock its
// withdrawal records its moment by. The Automations and the
// Topics name what an opt-out is of.
func New(bus *events.Bus, owners ErasureOwners, now func() time.Time) *UseCase {
	return &UseCase{
		bus: bus, bulk: owners.Bulk, unsubs: owners.Unsubscribes,
		automationsRead: owners.Automations, topicsRead: owners.Topics,
		locks:         contactlock.New(),
		contacts:      contactsunchecked.New(owners.Contacts),
		visitors:      visitorsunchecked.New(),
		stamps:        consentstampsunchecked.New(),
		whatsappKeys:  whatsappkeysunchecked.New(),
		outbound:      outboundmessagesunchecked.New(owners.OutboundMessages, now),
		counts:        frequencycapunchecked.New(),
		captured:      capturedmessagesunchecked.New(),
		optOuts:       unsubscribesunchecked.New(),
		suppressions:  suppressionsunchecked.New(),
		confirmations: confirmationsunchecked.New(),
		subscribers:   connectionsubscribersunchecked.New(),
		deliveries:    businesseventdeliveriesunchecked.New(owners.Deliveries),
		events:        eventsunchecked.New(bus.Registry()),
		attempts:      trackingattemptsunchecked.New(),
		results:       workspaceresultsunchecked.New(),
		webhooks:      webhookendpointsunchecked.New(),
		automations:   automationsunchecked.New(),
		rules:         rulesunchecked.New(),
		orders:        ordersunchecked.New(),
		sources:       owners.Sources,
		chats:         owners.Chats,
		people:        owners.Contacts,
		tracking:      owners.EngagementTracking,
		trackingSteps: engagementtrackingunchecked.New(),
		analytics:     owners.Analytics,
		reachBack: reachbackunchecked.New(bus.Registry(), reachbackunchecked.Owners{
			OutboundMessages: owners.OutboundMessages, Automations: owners.Automations, Orders: owners.Orders,
			Results: owners.Results, Sources: owners.Sources,
		}, now),
	}
}

// Erase erases the identified data subject in one transaction: either all of it
// happens or none. ErrContactNotFound means a Contact id names no Contact of the Workspace
// (another Workspace's included). An address or a visitor id needs nothing to be found: the Erasure
// runs its steps, succeeds and is recorded as any other.
func (u *UseCase) Erase(ctx context.Context, s *scoped.Scoped, id Identifier, by Requester) error {
	subj, err := id.checked()
	if err != nil {
		return err
	}
	origin, err := originOf(by)
	if err != nil {
		return err
	}
	return u.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		return u.erase(ctx, ts, subj, by, origin)
	})
}

// EraseOfUsersIn erases the Contacts that refer to the Users (ADR 0231), in every Workspace that
// holds one, each as Erase does, in the transaction of the bus tx is bound to, which the caller
// opened and holds the Users' rows in: User deletion and the prune of
// Unverified Users erase their Users' Contacts first, then delete the Users, in one
// transaction (the foreign key from such a Contact refuses the opposite order). The Instance
// erases them as no actor: the Audit log keeps no entry of it.
func (u *UseCase) EraseOfUsersIn(ctx context.Context, tx *ent.Client, userIDs ...int64) error {
	unscoped, err := u.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	for _, id := range userIDs {
		subj, err := Identifier{UserID: id}.checked()
		if err != nil {
			return err
		}
		held, err := u.people.OfUserIn(ctx, unscoped, id)
		if err != nil {
			return err
		}
		for _, c := range held {
			s := events.Unaudited(scoped.New(tx, c.WorkspaceID))
			if err := u.erase(ctx, s, subj, Requester{Kind: contactevents.RequestedByUser, ID: id}, intakemetrics.OriginInstance); err != nil {
				return err
			}
		}
	}
	return nil
}

// erase runs every step of the Erasure of subj in the transaction of the bus s is bound to.
//
// A Contact it erases is counted as erased from origin, the door the Erasure came through, once the
// transaction committed (ADR 0260); an Erasure that finds no Contact, an address or a visitor id
// alone, counts none.
func (u *UseCase) erase(ctx context.Context, s *scoped.Scoped, subj subject, by Requester, origin intakemetrics.Origin) error {
	if err := u.holdDeliveries(ctx, s, subj); err != nil {
		return err
	}
	target, err := u.resolve(ctx, s, subj)
	if err != nil {
		return err
	}
	target.Requester = by
	for _, run := range u.steps() {
		if err := run(ctx, s, target); err != nil {
			return err
		}
	}
	if target.ContactID != 0 {
		intakemetrics.ContactWriteIn(ctx, s, intakemetrics.OpErased, origin)
	}
	return nil
}

// originOf is the door an Erasure the requester asked for came through: a User's through the
// frontend, an API token's through the external API or an Agent connection. A requester of another
// kind has no door to count the Erasure under, and is refused.
func originOf(by Requester) (intakemetrics.Origin, error) {
	switch by.Kind {
	case contactevents.RequestedByAPIToken:
		return intakemetrics.OriginOf(createdvia.API), nil
	case contactevents.RequestedByUser:
		return intakemetrics.OriginOf(createdvia.Manual), nil
	}
	return "", fmt.Errorf("contacterasure: no origin for a requester of kind %q", by.Kind)
}

// events is the subject as its Events are found.
func (t *Target) events() eventsunchecked.Subject {
	return eventsunchecked.Subject{
		ContactID: t.ContactID, Phone: t.Phone, Addresses: t.addresses(), Visitors: t.Visitors,
	}
}

// attempts is the subject as its Tracking attempts are found.
func (t *Target) attempts() trackingattemptsunchecked.Subject {
	return trackingattemptsunchecked.Subject{
		ContactID: t.ContactID, SubjectID: t.SubjectID, Phone: t.Phone, Addresses: t.addresses(), Visitors: t.Visitors,
	}
}

// steps is the ordered erasure: the deletions, then the signal. Each owner of the subject's rows
// erases them itself; Erasure only sequences them. It cancels no queued work: a send a worker
// already handed to the provider is not recalled, and a job that runs after the commit loads its
// Contact, or the row the Contact's erasure removed, finds it gone and sends nothing (ADR 0021).
//
// The Contact row goes last of the deletions: the other steps find the Contact's rows by its id,
// and the rows its foreign keys cascade to or detach are what they leave to it.
func (u *UseCase) steps() []step {
	return []step{
		u.eraseWhatsAppKeys,
		u.eraseConsentStamps,
		// What a refusal of the subject's Destinations deletes, should its reach-back not have run
		// yet: the steps below blank what the reach-back finds the messages by.
		u.withdrawRefused,
		// The tracking grants of the subject's addresses; their refusals stay (ADR 0120).
		u.eraseTracking,
		// The Outbound message module deletes the short links of the Contact's messages and of the
		// texts to the number, before anonymizeDelivery clears what they are found by.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.outbound.EraseShortLinks(ctx, s, t.ContactID, t.Phone)
		},
		// What repeats an Event that carries the subject's address or number, before the Events that
		// say which other Contacts had them before lose them.
		u.eraseCopies,
		// The bus, which stores the Events, deletes the subject's customer-tracked Events and
		// anonymizes its system Events in place.
		// The Result credits of those Events go first, while the Events still say whose they are.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			if which, ok := t.events().Events(); ok {
				return u.results.EraseEventCredits(ctx, s, which)
			}
			return nil
		},
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.events.EraseSubject(ctx, s, t.events())
		},
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.attempts.EraseSubject(ctx, s, t.attempts())
		},
		// The Visitors, and with them their Bindings and Start tokens. Telegram opt-outs are not
		// here: they are keyed by the user id and stay.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.visitors.EraseSubject(ctx, s, t.ContactID, t.Visitors)
		},
		// The Confirmation of the Contact's number that names no Contact; the Contact's own go with
		// its row. Losing one fails safe (re-confirmation).
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.confirmations.EraseNumber(ctx, s, t.Phone)
		},
		// What the services of the Connections said of the subject's addresses (ADR 0428); what they said
		// of the Contact goes with its row.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.subscribers.EraseAddresses(ctx, s, t.addresses())
		},
		u.detachOptOuts,
		// The Captured messages (Test inbox, ADR 0058) addressed to the subject's Destinations.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.captured.EraseTo(ctx, s, t.ContactID, t.addresses())
		},
		u.anonymizeDelivery,
		// The subject in the Business event deliveries that wait or have failed (ADR 0337), before the Contact
		// row goes: what names another Contact stays that Contact's.
		u.eraseFromDeliveries,
		// The person's Orders, which outlive them, before the row's foreign key would detach them
		// without a stamp.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.orders.DetachContact(ctx, s, t.ContactID)
		},
		// The Contact itself. Its Custom field values go with the row, and its foreign keys delete
		// its Tag links, Automation runs, Rule firings, Bindings, Start tokens and Confirmations and
		// detach its Broadcast recipients, Unsubscribes and Suppressions.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			return u.contacts.DeleteIn(ctx, s, t.ContactID)
		},
		// The removal the Analytics store (ADR 0347) and a Warehouse feed (ADR 0417) apply to their
		// copies, in this transaction: a rolled-back Erasure leaves none. Without a Contact there is no row of
		// one in a copy.
		func(ctx context.Context, s *scoped.Scoped, t *Target) error {
			if t.ContactID == 0 {
				return nil
			}
			return u.analytics.RecordContact(ctx, s, t.ContactID)
		},
		u.publishErased,
	}
}

func (u *UseCase) resolve(ctx context.Context, s *scoped.Scoped, id subject) (*Target, error) {
	c, err := u.findContact(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return u.contactless(ctx, s, id)
	}
	t := &Target{ContactID: c.ID, IdentifierKind: id.kind(), SubjectID: strconv.FormatInt(c.ID, 10), Phone: lo.FromPtr(c.Phone)}
	if c.SubjectID != nil && *c.SubjectID != "" {
		t.SubjectID = *c.SubjectID
	}
	if c.Email != nil {
		t.Email = c.Email.String()
	}
	if err := u.findMergedTracking(ctx, s, t); err != nil {
		return nil, err
	}
	t.InDeliveries = inDeliveries(c, id)
	// Every Visitor bound to the Contact, an Event source's included: its Events carry its id and its
	// Event source.
	bound, err := s.Visitor().Query().Where(visitor.ContactID(c.ID)).WithEventSource().All(ctx)
	if err != nil {
		return nil, err
	}
	t.Visitors = lo.Map(bound, func(v *ent.Visitor, _ int) events.VisitorRef {
		ns := visitornamespace.Of(lo.FromPtr(v.EventSourceID), lo.FromPtr(v.Edges.EventSource).Platform)
		return events.VisitorRef{EventSourceID: v.EventSourceID, VisitorID: v.VisitorID, Namespace: ns}
	})
	if t.TelegramUsers, err = u.chats.DestinationsOf(ctx, s, c.ID); err != nil {
		return nil, err
	}
	return t, nil
}

// holdDeliveries locks the Business event deliveries that name the subject before the Erasure resolves and locks
// its Contact (businesseventdeliveriesunchecked.Module.Hold). A Contact a delivery made or changed while the
// Erasure waited for it has other names, so they are read again until they stay the same.
func (u *UseCase) holdDeliveries(ctx context.Context, s *scoped.Scoped, id subject) error {
	var held businesseventdeliveriesunchecked.Subject
	for {
		c, err := u.namedContact(ctx, s, id)
		if err != nil {
			return err
		}
		named := inDeliveries(c, id)
		if named == held {
			return nil
		}
		if err := u.deliveries.Hold(ctx, s, named); err != nil {
			return err
		}
		held = named
	}
}

// inDeliveries is what a kept delivery may name the subject by: the names of its Contact c, or the address
// or number itself when no Contact holds it.
func inDeliveries(c *ent.Contact, id subject) businesseventdeliveriesunchecked.Subject {
	if c == nil {
		return businesseventdeliveriesunchecked.Subject{Person: deliveryperson.Person{Email: id.Email.String(), Phone: id.Phone}}
	}
	return businesseventdeliveriesunchecked.Subject{
		ContactID: c.ID,
		Person:    deliveryperson.Person{SubjectID: lo.FromPtr(c.SubjectID), Email: lo.FromPtr(c.Email).String(), Phone: lo.FromPtr(c.Phone)},
	}
}

// findContact returns the Contact the identifier names, locked to the end of the transaction s is
// bound to (contactlock), or nil when it names none (namedContact).
func (u *UseCase) findContact(ctx context.Context, s *scoped.Scoped, id subject) (*ent.Contact, error) {
	c, err := u.namedContact(ctx, s, id)
	if err != nil || c == nil {
		return nil, err
	}
	// Erasure deletes the Contact's Enrollments (with the Contact row), so it locks the Contact
	// first, in the order every writer of both rows takes them (contactlock, #811).
	locked, err := u.locks.Lock(ctx, s, c.ID)
	if ent.IsNotFound(err) {
		return u.findContact(ctx, s, id) // erased meanwhile: resolve what the identifier names now
	}
	return locked.Contact(), err
}

// namedContact reads the Contact the identifier names, or nil when it names none (an address or Visitor
// without a Contact). A contact id that resolves to nothing is ErrContactNotFound.
func (u *UseCase) namedContact(ctx context.Context, s *scoped.Scoped, id subject) (*ent.Contact, error) {
	var (
		c   *ent.Contact
		err error
	)
	switch {
	case id.Email != "":
		c, err = s.Contact().Query().Where(contact.Email(id.Email)).Only(ctx)
	case id.Phone != "":
		c, err = s.Contact().Query().Where(contact.Phone(id.Phone)).Only(ctx)
	case id.VisitorID != "":
		var (
			ref   events.VisitorRef
			found bool
			v     *ent.Visitor
		)
		if ref, found, err = visitorRef(ctx, s, id); err != nil || !found {
			return nil, err
		}
		v, err = s.Visitor().Query().Where(visitors.Ref{EventSourceID: ref.EventSourceID, VisitorID: ref.VisitorID}.Match()...).Only(ctx)
		if err == nil && v.ContactID != nil {
			c, err = s.Contact().Get(ctx, *v.ContactID)
		}
	case id.UserID != 0:
		c, err = s.Contact().Query().Where(contact.UserID(id.UserID)).Only(ctx)
	default:
		c, err = s.Contact().Get(ctx, id.ContactID)
		if ent.IsNotFound(err) {
			return nil, ErrContactNotFound
		}
	}
	if ent.IsNotFound(err) {
		return nil, nil
	}
	return c, err
}

// visitorRef is the Visitor the subject's visitor id names in its namespace: the tracker's, or the one
// of the Workspace's Event source of that platform. found is false for a platform the Workspace has
// no Event source of, which holds no Visitors.
func visitorRef(ctx context.Context, s *scoped.Scoped, id subject) (ref events.VisitorRef, found bool, err error) {
	ref = events.VisitorRef{VisitorID: id.VisitorID, Namespace: id.VisitorNamespace}
	platform, ok := id.VisitorNamespace.Platform()
	if !ok {
		return ref, true, nil
	}
	sourceID, err := s.EventSource().Query().Where(eventsource.PlatformEQ(platform)).OnlyID(ctx)
	if ent.IsNotFound(err) {
		return ref, false, nil
	}
	ref.EventSourceID = &sourceID
	return ref, err == nil, err
}

// contactless is the Target of an address or visitor id that has no Contact: the address, the number
// or the Visitor itself. Whether anything refers to it is not asked: the steps find what does (ADR 0021).
// A visitor id of a platform the Workspace has no Event source of names no Visitor, so its Target is empty.
// The Visitor is locked here, before the steps delete its Events (visitorsunchecked.Module.HoldIn).
func (u *UseCase) contactless(ctx context.Context, s *scoped.Scoped, id subject) (*Target, error) {
	t := &Target{Email: id.Email.String(), Phone: id.Phone, IdentifierKind: id.kind(), InDeliveries: inDeliveries(nil, id)}
	if id.VisitorID == "" {
		return t, nil
	}
	ref, found, err := visitorRef(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if found {
		if err := u.visitors.HoldIn(ctx, s, ref); err != nil {
			return nil, err
		}
		t.Visitors, t.SubjectID = []events.VisitorRef{ref}, id.VisitorID
	}
	return t, nil
}
