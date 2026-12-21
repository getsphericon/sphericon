// Package contacterasure is the use case that erases a Contact's personal data (GDPR Art. 17,
// ADR 0021, ADR 0102). Deleting a Contact is Erasure: there is no softer variant. Every surface
// (the /site SPA API, the external /api and so MCP) hands it a Workspace-scoped client
// and an Identifier and gets back nil or a domain error; none re-implements what is
// removed, anonymized or kept.
//
// The whole erasure is one transaction, opened through events.Bus.WithinScopedPurgeTx so
// the Contact change, its events and the purge of its queued jobs commit together. Inside it the work
// is an ordered list of steps (see UseCase.steps), each a call to the module that owns the rows over
// the resolved Target: the use case reads the tables, and changes each only through its owner's
// erase function. What the foreign keys of the Contact row do is no step: deleting the row
// cascades to its Automation runs and their Step records, Rule firings, Bindings, Start tokens,
// Confirmations and Tag links, and sets null the Contact reference of its Broadcast recipients,
// Unsubscribes and Suppressions. Extending Erasure (another identifier kind, another dependent table, another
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
	"cmp"
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/eventsource"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/storeorderevent"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/ent/trackingattempt"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations/confirmationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/consentstamps/consentstampsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts/contactsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking/engagementtrackingunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions/suppressionsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes/unsubscribesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors/visitorsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts/broadcastsunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies/notifiesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/reachbackunchecked"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules/rulesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation"
	"github.com/getsphericon/sphericon/internal/domain/sending/callbackinterpretation/callbackinterpretationunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages/capturedmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap/frequencycapunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/outboundmessagesunchecked"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/testsendreceipts"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/eventsunchecked"
	"github.com/getsphericon/sphericon/internal/infra/intakemetrics"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// The refusals of an Erasure, one per meaning.
var (
	// ErrContactNotFound means the Contact id names no Contact in the Workspace.
	ErrContactNotFound = validation.NotFound("erasure: contact not found", i18n.ErrorsContactNotFound)
	// ErrNothingFound means an address or a visitor id resolves to nothing in the Workspace:
	// neither a Contact nor anything that refers to it.
	ErrNothingFound = validation.NotFound("erasure: nothing found for the identifier", i18n.ErrorsErasureNothingFound)
	// ErrIdentifier means a request named neither or both of an address and a visitor id, or an
	// empty visitor id.
	ErrIdentifier = validation.Refuse("erasure: exactly one of email or visitorId is required", i18n.ErrorsErasureIdentifier)
)

// Identifier names the data subject to erase: exactly one of a Contact's id, an email address,
// a visitor id and a User's id, an absent one nil or zero. An address with no Contact identifies the address itself,
// so delivery records to it are anonymized; a visitor id names the Contact the visitor is bound
// to or, for an anonymous Visitor with no Contact, the Visitor and its Events. A User's id names
// the Internal Contact the Instance keeps for that User in the Workspace (ADR 0231): only the
// Instance's own User deletion names it, by EraseInternal.
type Identifier struct {
	ContactID int64
	Email     *string
	VisitorID *string
	// VisitorNamespace is whose id VisitorID is: the tracker's when empty, else the platform of the
	// Event source of the Workspace whose Visitor it is (ADR 0236). The same text in two namespaces is
	// two Visitors.
	VisitorNamespace visitornamespace.Namespace
	UserID           int64
}

// subject is the checked Identifier Erase resolves: one of its fields is set, an address in its
// canonical form.
type subject struct {
	ContactID        int64
	Email            emailaddress.Address
	VisitorID        string
	VisitorNamespace visitornamespace.Namespace
	UserID           int64
}

// checked is the subject an Identifier names: exactly one of its fields is given (ErrIdentifier
// otherwise, and for an empty visitor id, which names nothing), and an address is refused
// (ErrInvalidEmail) unless it is a single plain address.
func (i Identifier) checked() (subject, error) {
	given := lo.Count([]bool{i.ContactID != 0, i.Email != nil, i.VisitorID != nil, i.UserID != 0}, true)
	if given != 1 || (i.VisitorID != nil && *i.VisitorID == "") {
		return subject{}, ErrIdentifier
	}
	out := subject{ContactID: i.ContactID, VisitorID: lo.FromPtr(i.VisitorID), VisitorNamespace: cmp.Or(i.VisitorNamespace, visitornamespace.Tracker), UserID: i.UserID}
	if i.Email != nil {
		email, err := normalizeEmail(*i.Email)
		if err != nil {
			return subject{}, err
		}
		out.Email = email
	}
	return out, nil
}

// kind names the identifier for the contact.erased Event.
func (i subject) kind() contactevents.IdentifierKind {
	switch {
	case i.Email != "":
		return contactevents.IdentifiedByEmail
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
	// ContactID is the Contact being erased; zero for an address or an anonymous
	// Visitor that has no Contact.
	ContactID int64
	// Visitors are the anonymous devices bound to the Contact, the tracker's and its Event sources';
	// their Events are erased with it.
	Visitors []events.VisitorRef
	// Email is the subject's address in its Email case; empty when it has none.
	Email string
	// Phone is the Contact's phone number; empty when it has none or there is no Contact.
	Phone string
	// TelegramUsers are the Telegram users Bound to the Contact. They are read once, when the
	// Contact is resolved and locked: every step that names them runs before the Visitors step
	// deletes the Bindings.
	TelegramUsers []string
	// SubjectID is the customer's own id for the person (the Contact's subject_id, or
	// its sphericon id when it has none); only the contact.erased delivery carries it.
	// Empty for an address alone: the address is never echoed into the message.
	SubjectID string
	// Internal is set for an Internal Contact (ADR 0231), which has no subject_id: what a
	// subject_id names is the customer's own people, never this Contact.
	Internal bool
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
type step func(ctx context.Context, s *ent.Scoped, t *Target, pub events.PurgingPublisher) error

// UseCase erases data subjects. Every call receives the Workspace-scoped client (ADR 0017) built by
// the entry point; the use case opens the transaction the modules it calls join.
type UseCase struct {
	bus         *events.Bus
	segments    *segments.Module
	broadcasts  *broadcastsunchecked.Module
	automations *automationsunchecked.Module
	// automationsRead names the Automation an opt-out of one is of, archived or not.
	automationsRead *automations.Module
	// topicsRead names the Topic an opt-out of one is of, archived or not.
	topicsRead *topics.Module
	rules      *rulesunchecked.Module
	notifies   *notifiesunchecked.Module
	// unsubs reads the opt-outs whose stops an Erasure keeps.
	unsubs *unsubscribes.Module
	// The Erasure steps of the owners' unchecked subpackages, which New builds (ADR 0110: only a
	// use case imports them), and the Contact's row lock.
	locks         *contactlock.Module
	contacts      *contactsunchecked.Module
	visitors      *visitorsunchecked.Module
	stamps        *consentstampsunchecked.Module
	outbound      *outboundmessagesunchecked.Module
	counts        *frequencycapunchecked.Module
	captured      *capturedmessagesunchecked.Module
	optOuts       *unsubscribesunchecked.Module
	suppressions  *suppressionsunchecked.Module
	confirmations *confirmationsunchecked.Module
	deliveries    *callbackinterpretationunchecked.Module
	events        *eventsunchecked.Module
	// chats reads the Telegram users Bound to the Contact.
	chats *bindings.Chats
	// tracking reads the Engagement tracking consent whose refusals an Erasure keeps, and
	// trackingSteps deletes its grants.
	tracking      *engagementtracking.Module
	trackingSteps *engagementtrackingunchecked.Module
	// reachBack takes what a refusal of the subject's Destinations deletes, should the Erasure come
	// before the refusal's own use case.
	reachBack *reachbackunchecked.Module
}

// New builds the Contact erasure use case over the bus whose transaction every erasure runs in,
// the Broadcasts whose pending work it cancels, the contacts module whose unchecked removal of the
// Contact row it builds, the opt-outs whose standing stops it keeps, the chats whose Bindings
// to the Contact it reads, the Engagement tracking consent whose refusals it keeps, and the
// Outbound messages, Automations and Orders a refusal's reach-back deletes from, which it builds
// (reachbackunchecked) on the clock its withdrawal records its moment by. The Automations and the
// Topics name what an opt-out is of.
func New(bus *events.Bus, catalogue *broadcasts.Module, people *contacts.Module, unsubs *unsubscribes.Module, chats *bindings.Chats, tracking *engagementtracking.Module, messages *outboundmessages.Module, credits *orders.Module, automationsModule *automations.Module, segmentCatalogue *segments.Module, topicsModule *topics.Module, now func() time.Time) *UseCase {
	return &UseCase{
		bus: bus, segments: segmentCatalogue, broadcasts: broadcastsunchecked.New(catalogue, bus), unsubs: unsubs,
		automations: automationsunchecked.New(bus), automationsRead: automationsModule, topicsRead: topicsModule, rules: rulesunchecked.New(bus), notifies: notifiesunchecked.New(bus),
		locks:         contactlock.New(),
		contacts:      contactsunchecked.New(people),
		visitors:      visitorsunchecked.New(),
		stamps:        consentstampsunchecked.New(),
		outbound:      outboundmessagesunchecked.New(messages, now),
		counts:        frequencycapunchecked.New(),
		captured:      capturedmessagesunchecked.New(),
		optOuts:       unsubscribesunchecked.New(),
		suppressions:  suppressionsunchecked.New(),
		confirmations: confirmationsunchecked.New(),
		deliveries:    callbackinterpretationunchecked.New(),
		events:        eventsunchecked.New(bus.Registry()),
		chats:         chats,
		tracking:      tracking,
		trackingSteps: engagementtrackingunchecked.New(),
		reachBack:     reachbackunchecked.New(bus.Registry(), messages, automationsModule, credits, now),
	}
}

// Erase erases the identified data subject in one transaction: either all of it
// happens or none. ErrContactNotFound (a Contact id) or ErrNothingFound (an address or a
// visitor id) means the identifier resolves to nothing in the Workspace (including a row of
// another Workspace).
func (u *UseCase) Erase(ctx context.Context, s *ent.Scoped, id Identifier, by Requester) error {
	subj, err := id.checked()
	if err != nil {
		return err
	}
	origin, err := originOf(by)
	if err != nil {
		return err
	}
	return u.bus.WithinScopedPurgeTx(ctx, s, func(ts *ent.Scoped, pub events.PurgingPublisher) error {
		return u.erase(ctx, ts, pub, subj, by, origin)
	})
}

// EraseInternalIn erases the Internal Contacts of the Users (ADR 0231), in every Workspace that
// holds one, each as Erase does, in the purging transaction tx is bound to, which the caller opened
// with events.Bus.WithinPurgeTx and holds the Users' rows in: User deletion and the prune of
// Unverified Users erase their Users' Internal Contacts first, then delete the Users, in one
// transaction (the foreign key from an Internal Contact refuses the opposite order). The Instance
// erases them as no actor: the Audit log keeps no entry of it.
func (u *UseCase) EraseInternalIn(ctx context.Context, tx *ent.Client, userIDs ...int64) error {
	unscoped, err := u.bus.UnscopedIn(tx)
	if err != nil {
		return err
	}
	for _, id := range userIDs {
		subj, err := Identifier{UserID: id}.checked()
		if err != nil {
			return err
		}
		held, err := contacts.NewInternalContacts().OfUserIn(ctx, unscoped, id)
		if err != nil {
			return err
		}
		for _, c := range held {
			s := events.Unaudited(tx.Scoped(c.WorkspaceID))
			pub, err := u.bus.PurgingIn(s)
			if err != nil {
				return err
			}
			if err := u.erase(ctx, s, pub, subj, Requester{Kind: contactevents.RequestedByUser, ID: id}, intakemetrics.OriginInstance); err != nil {
				return err
			}
		}
	}
	return nil
}

// erase runs every step of the Erasure of subj in the transaction s and pub are bound to.
//
// A Contact it erases is counted as erased from origin, the door the Erasure came through, once the
// transaction committed (ADR 0260); an Erasure that finds no Contact, an address or a visitor id
// alone, counts none.
func (u *UseCase) erase(ctx context.Context, s *ent.Scoped, pub events.PurgingPublisher, subj subject, by Requester, origin intakemetrics.Origin) error {
	target, err := u.resolve(ctx, s, subj)
	if err != nil {
		return err
	}
	target.Requester = by
	for _, run := range u.steps() {
		if err := run(ctx, s, target, pub); err != nil {
			return err
		}
	}
	if target.ContactID != 0 {
		intakemetrics.ContactWriteIn(ctx, s, intakemetrics.OpErased, origin)
	}
	return nil
}

// originOf is the door an Erasure the requester asked for came through: a User's through the
// console, an API token's through the external API or an Agent connection. A requester of another
// kind has no door to count the Erasure under, and is refused.
func originOf(by Requester) (intakemetrics.Origin, error) {
	switch by.Kind {
	case contactevents.RequestedByAPIToken:
		return intakemetrics.OriginAPI, nil
	case contactevents.RequestedByUser:
		return intakemetrics.OriginManual, nil
	}
	return "", fmt.Errorf("contacterasure: no origin for a requester of kind %q", by.Kind)
}

// steps is the ordered erasure: first the cancellation of work still queued for the
// subject, then the deletions, then the signal. Each owner of pending work cancels it itself, and
// each owner of the subject's rows erases them itself; Erasure only sequences them. A send a worker already handed to the
// provider is not recalled; one queued but not started finds its row gone and, at the
// send chokepoint, its Contact gone (ADR 0021).
//
// The cancellations come before every step that deletes the rows their ids are read from
// (the Contact's recipients and the Contact itself, whose runs go with it) and before the
// signal, which names no Contact. The Contact row goes last of the deletions: the other steps find
// the Contact's rows by its id, and the rows its foreign keys cascade to or detach are what they
// leave to it.
func (u *UseCase) steps() []step {
	return []step{
		// The Broadcast delivery module cancels the Contact's unsent recipients; a Broadcast left
		// with nothing pending settles.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.broadcasts.CancelPending(ctx, s, t.ContactID)
		},
		// The Automation module cancels the queued step calls and trigger evaluations that name the
		// Contact or its runs; it reads the run ids before the Contact row goes, which deletes the
		// runs (a failure's response excerpt sits on one) by their cascading foreign key.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.automations.CancelPending(ctx, s, t.ContactID)
		},
		// The Rule module cancels the queued evaluations that name the Contact.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.rules.CancelPending(ctx, s, t.ContactID)
		},
		// The Notify module cancels the Notices of Notifies about the Contact that are not sent yet;
		// their rows go with the Contact row.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.notifies.CancelPending(ctx, s, t.ContactID)
		},
		// The queued event consumer jobs whose envelope names the subject: the bus inserted them,
		// and the purge shares Erasure's transaction.
		func(ctx context.Context, s *ent.Scoped, t *Target, pub events.PurgingPublisher) error {
			return pub.PurgeEventJobs(ctx, s.WorkspaceID(), t.ContactID, addressesOf(t.held()))
		},
		// The queued webhook deliveries whose payload names the subject; the event envelope's
		// owner knows that payload shape.
		func(ctx context.Context, s *ent.Scoped, t *Target, pub events.PurgingPublisher) error {
			return pub.PurgeWebhookJobs(ctx, s.WorkspaceID(), t.ContactID, addressesOf(t.held()))
		},
		u.eraseConsentStamps,
		// What a refusal of the subject's Destinations deletes, should its reach-back not have run
		// yet: the steps below blank what the reach-back finds the messages by.
		u.withdrawRefused,
		// The tracking grants of the subject's addresses; their refusals stay (ADR 0120).
		u.eraseTracking,
		// The Outbound message module deletes the short links of the Contact's messages, before
		// anonymizeDelivery clears the contact_id they are found by.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.outbound.EraseShortLinks(ctx, s, t.ContactID)
		},
		// The bus, which stores the Events, deletes the subject's customer-tracked Events and
		// anonymizes its system Events in place.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			subject := eventsunchecked.Subject{
				ContactID: t.ContactID, Phone: t.Phone, Addresses: t.addresses(), Visitors: t.Visitors,
			}
			if !t.Internal {
				subject.SubjectID = t.SubjectID
			}
			return u.events.EraseSubject(ctx, s, subject)
		},
		// The Visitors, and with them their Bindings and Start tokens. Telegram opt-outs are not
		// here: they are keyed by the user id and stay.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.visitors.EraseSubject(ctx, s, t.ContactID, t.Visitors)
		},
		// The Confirmation of the Contact's number that names no Contact; the Contact's own go with
		// its row. Losing one fails safe (re-confirmation).
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.confirmations.EraseNumber(ctx, s, t.Phone)
		},
		u.detachOptOuts,
		u.anonymizeDelivery,
		// The customer of the store order deliveries that wait or have failed for the subject's address
		// (ADR 0337); each keeps its order without them and settles as any other.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.deliveries.EraseCustomer(ctx, s, t.Email)
		},
		// The Captured messages (Test inbox, ADR 0058) addressed to the subject's Destinations.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.captured.EraseTo(ctx, s, t.addresses())
		},
		// The Contact itself. Its Custom field values go with the row, and its foreign keys delete
		// its Tag links, Automation runs, Rule firings, Bindings, Start tokens and Confirmations and
		// detach its Broadcast recipients, Unsubscribes and Suppressions.
		func(ctx context.Context, s *ent.Scoped, t *Target, _ events.PurgingPublisher) error {
			return u.contacts.DeleteIn(ctx, s, t.ContactID)
		},
		publishErased,
	}
}

func (u *UseCase) resolve(ctx context.Context, s *ent.Scoped, id subject) (*Target, error) {
	c, err := u.findContact(ctx, s, id)
	if err != nil {
		return nil, err
	}
	if c == nil {
		return resolveContactless(ctx, s, id)
	}
	t := &Target{ContactID: c.ID, IdentifierKind: id.kind(), SubjectID: strconv.FormatInt(c.ID, 10), Phone: lo.FromPtr(c.Phone)}
	t.Internal = c.UserID != nil
	if !t.Internal && c.SubjectID != nil && *c.SubjectID != "" {
		t.SubjectID = *c.SubjectID
	}
	if c.Email != nil {
		t.Email = c.Email.String()
	}
	// Every Visitor bound to the Contact, an Event source's included: its Events carry its id and its
	// Event source.
	bound, err := s.Visitor().Query().Where(visitor.ContactID(c.ID)).All(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.EventSource().Query().All(ctx)
	if err != nil {
		return nil, err
	}
	namespaceOf := lo.SliceToMap(sources, func(e *ent.EventSource) (int64, visitornamespace.Namespace) {
		return e.ID, visitornamespace.OfPlatform(e.Platform)
	})
	t.Visitors = lo.Map(bound, func(v *ent.Visitor, _ int) events.VisitorRef {
		ns := visitornamespace.Tracker
		if v.EventSourceID != nil {
			ns = namespaceOf[*v.EventSourceID]
		}
		return events.VisitorRef{EventSourceID: v.EventSourceID, VisitorID: v.VisitorID, Namespace: ns}
	})
	if t.TelegramUsers, err = u.chats.DestinationsOf(ctx, s, c.ID); err != nil {
		return nil, err
	}
	return t, nil
}

// findContact returns the Contact the identifier names, locked to the end of the transaction s is
// bound to (contactlock), or nil when it names none (an address or Visitor without a Contact). A
// contact id that resolves to nothing is ErrContactNotFound.
func (u *UseCase) findContact(ctx context.Context, s *ent.Scoped, id subject) (*ent.Contact, error) {
	var (
		c   *ent.Contact
		err error
	)
	switch {
	case id.Email != "":
		c, err = s.Contact().Query().Where(contact.Email(id.Email)).Only(ctx)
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

// visitorRef is the Visitor the subject's visitor id names in its namespace: the tracker's, or the one
// of the Workspace's Event source of that platform. found is false for a platform the Workspace has
// no Event source of, which holds no Visitors.
func visitorRef(ctx context.Context, s *ent.Scoped, id subject) (ref events.VisitorRef, found bool, err error) {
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

// resolveContactless resolves an email or visitor id that has no Contact: it is a
// subject only if something in the Workspace refers to it.
func resolveContactless(ctx context.Context, s *ent.Scoped, id subject) (*Target, error) {
	var (
		t     *Target
		known bool
		err   error
	)
	switch {
	case id.Email != "":
		t = &Target{Email: id.Email.String()}
		known, err = s.OutboundMessage().Query().Where(outboundmessage.Destination(id.Email.String())).Exist(ctx)
		if err == nil && !known {
			known, err = s.CapturedMessage().Query().Where(capturedmessage.Recipient(id.Email.String())).Exist(ctx)
		}
		if !known && err == nil {
			known, err = s.TestSendReceipt().Query().Where(testsendreceipt.DestinationDigest(testsendreceipts.Destination(s.WorkspaceID(), id.Email.String()))).Exist(ctx)
		}
		if !known && err == nil {
			known, err = s.TrackingAttempt().Query().Where(trackingattempt.Email(id.Email)).Exist(ctx)
		}
		if !known && err == nil {
			known, err = s.StoreOrderEvent().Query().Where(unsettledDeliveriesOf(s, id.Email)).Exist(ctx)
		}
	case id.VisitorID != "":
		ref, found, refErr := visitorRef(ctx, s, id)
		if refErr != nil {
			return nil, refErr
		}
		if !found {
			// A platform with no Event source in the Workspace has no Visitors: nothing is found.
			return nil, ErrNothingFound
		}
		t = &Target{Visitors: []events.VisitorRef{ref}, SubjectID: id.VisitorID}
		known, err = s.Visitor().Query().Where(visitors.Ref{EventSourceID: ref.EventSourceID, VisitorID: ref.VisitorID}.Match()...).Exist(ctx)
		if err == nil && !known {
			known, err = s.Event().Query().Where(t.Visitors[0].EventMatch()).Exist(ctx)
		}
		if !known && err == nil {
			known, err = s.TrackingAttempt().Query().Where(t.Visitors[0].AttemptMatch()).Exist(ctx)
		}
	}
	if err != nil {
		return nil, err
	}
	if !known {
		return nil, ErrNothingFound
	}
	t.IdentifierKind = id.kind()
	return t, nil
}

// unsettledDeliveriesOf matches the store order deliveries of the Workspace of s that wait or have
// failed for address: only those keep the digest of their customer's email (ADR 0337).
func unsettledDeliveriesOf(s *ent.Scoped, address emailaddress.Address) predicate.StoreOrderEvent {
	return storeorderevent.CustomerEmailHash(callbackinterpretation.CustomerHash(s.WorkspaceID(), address.String()))
}
