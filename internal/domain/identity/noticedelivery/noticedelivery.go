// Package noticedelivery is Notice delivery (GLOSSARY, ADR 0105), a domain module of identity
// without a table (ADR 0112, amended by #1362): what sphericon
// tells a person on its own behalf when one of its domain events says something happened that they
// must know of. A User is sent their account's links and notices (a verification link, a password
// reset, a deleted Passkey, a Second factor reset, …), a Member their Workspace's invitation and
// Second factor deadline, and the Owners of a Workspace what happened to its standing and its configuration (a suspension,
// a lost domain, a disabled Webhook endpoint, …).
//
// The events are published by the modules that make the change, in its transaction, and know
// nothing of who is told or how; Issue is called by the Notices' event consumer and answers, for
// one event, the Notices it calls for, each addressed and worded: the recipients and whatever the
// copy needs are read when the event is handled, and a link that signs in or proves something is
// minted then, bound to the User as they are. The consumer hands each Notice to the System sender
// (internal/jobs), one send job per recipient, so a failed send is retried on its own.
//
// It reads only identity's modules: what happened in another context, a disabled Webhook endpoint
// among them, is worded from the facts its event carries, as they were when it happened.
//
// An event of a User's account belongs to no Workspace, and a Workspace's Owners are read across
// the Instance by the Workspace's id, so there is no *ent.Scoped to take: this module holds the
// raw *ent.Client, one of the closed list of docs/architecture/workspace-scoping.md (Workspace scoping).
package noticedelivery

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// Notice is one message to one person: the address it goes to, its subject and its plain-text
// body, worded in the Instance's locale.
type Notice struct {
	To           string
	Subject      string
	Text         string
	Verification bool
	// Delivery is how its send job is made: a Notice about a Contact is delivered by a job that names
	// the Contact.
	Delivery Delivery
	// ContactID is the Contact a Notice of DeliveryAboutContact is about: the Contact's values are
	// in its text, so its send job names the Contact for an Erasure to find. 0 for any other Notice.
	ContactID int64
}

// Delivery is how a Notice is delivered.
type Delivery int

// The ways a Notice is delivered.
const (
	// DeliveryPlain is a Notice that holds no value of a Contact.
	DeliveryPlain Delivery = iota
	// DeliveryAboutContact is a Notify's Notice about a Contact, whose text holds the Contact's
	// values: its job is kept for an Erasure to purge (jobkind.SendNotifyNotice).
	DeliveryAboutContact
)

// Config is what the copy of the Notices needs from the Instance's configuration.
type Config struct {
	// AppURL is the address of the app, which every link of a Notice opens.
	AppURL origin.Origin
	// Support is where an Owner appeals a suspension or a warning, "" for none.
	Support string
	// TrackingTarget is the CNAME target a Tracking host points at, which the Tracking host
	// notices name.
	TrackingTarget string
}

// Module issues the Notices of the domain events.
type Module struct {
	client     *ent.Client
	links      *users.Links
	factors    *secondfactors.Module
	workspaces *workspaces.Module
	providers  *signinprovider.Providers
	owners     *memberships.Module
	bus        *events.Bus
	cfg        Config
}

// New builds Notice delivery over the raw client, the links of the account mails, the Second
// factors (whose deadlines the Two-factor notices name), the Workspaces (which record a suspension's
// notice, on its clock), the Sign-in providers (which name a linked one), the Memberships (which
// name a Workspace's Owners), the bus whose transactions queue the Notices and the Instance's
// configuration.
func New(client *ent.Client, links *users.Links, factors *secondfactors.Module, ws *workspaces.Module, providers *signinprovider.Providers, owners *memberships.Module, bus *events.Bus, cfg Config) *Module {
	return &Module{client: client, links: links, factors: factors, workspaces: ws, providers: providers, owners: owners, bus: bus, cfg: cfg}
}

// Queue issues the Notices ev calls for (Issue) and hands each to queue, which inserts its send job
// through the Enqueuer. The jobs are queued in one transaction, and none when the Notices are about
// a Contact that Erasure removed meanwhile (events.Bus.WithinPresentContactEnqueueTx): a Notify's Notice
// holds the Contact's values, and the job of the event that carries them may still be running when
// the Erasure purges the queue. s is the scope of the event's Workspace, which carries no rows of
// an account's event.
func (u *Module) Queue(ctx context.Context, s *ent.Scoped, ev events.DomainEvent, queue func(q events.Enqueuer, n Notice) error) error {
	notices, err := u.Issue(ctx, ev)
	if err != nil {
		return err
	}
	// The Notices of one event are about one Contact or none.
	about, _ := lo.Find(notices, func(n Notice) bool { return n.Delivery == DeliveryAboutContact })
	return u.bus.WithinPresentContactEnqueueTx(ctx, s, about.ContactID, func(_ *ent.Scoped, q events.Enqueuer) error {
		for _, n := range notices {
			if err := queue(q, n); err != nil {
				return err
			}
		}
		return nil
	})
}

// Issue answers the Notices ev calls for (CallsForNotices), none when it calls for none: an event
// of no Notice, a request that is not delivered, a User gone since, a suspension lifted since. A
// suspension's notice is recorded on the Workspace (workspaces.Module.MarkAbuseFreezeNotified) when
// it is issued. An error leaves the event to be handled again: Issue reads and mints nothing it
// cannot read and mint again.
func (u *Module) Issue(ctx context.Context, ev events.DomainEvent) ([]Notice, error) {
	issue := issuerOf(ev)
	if issue == nil {
		return nil, nil
	}
	return issue(ctx, u)
}

// CallsForNotices reports whether ev calls for Notices, which Issue answers: an account's event, a
// change of a Workspace its people are told of, and a Tracking host that fell back. It reads the
// event alone, as the filter of the Notices' consumer must (ADR 0101).
func CallsForNotices(ev events.DomainEvent) bool {
	return issuerOf(ev) != nil
}

// issuer issues the Notices of one event, reading and minting what their copy needs.
type issuer func(ctx context.Context, u *Module) ([]Notice, error)

// issuerOf is the one place that says which events call for Notices and how each is issued: nil
// for an event that calls for none. It reads the event alone; the issuer it returns does the reads.
// A new Notice is added here, and both CallsForNotices and Issue follow.
func issuerOf(ev events.DomainEvent) issuer {
	switch e := ev.(type) {
	case *identityevents.LinkRequested:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.link(ctx, e) }
	case *identityevents.AddressClaimed:
		return func(_ context.Context, u *Module) ([]Notice, error) { return u.addressClaimed(e), nil }
	case *identityevents.UserSignedUp:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{welcome(e)}, nil }
	case *identityevents.EmailChanged:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.emailChanged(ctx, e) }
	case *identityevents.PasswordChanged:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{passwordChanged(e)}, nil }
	case *identityevents.IdentityLinked:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.identityLinked(ctx, e) }
	case *identityevents.UserDeleted:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{userDeleted(e)}, nil }
	case *identityevents.PasskeyChange:
		return func(context.Context, *Module) ([]Notice, error) { return passkeyChanged(e) }
	case *identityevents.SecondFactorReset:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{secondFactorReset(e)}, nil }
	case *identityevents.InvitationCreated:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.invitation(ctx, e) }
	case *identityevents.SecondFactorRequired:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.secondFactorRequired(ctx, e) }
	case *identityevents.MarketingEmailArmed:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.marketingEmailArmed(ctx, e) }
	case *identityevents.SecondFactorReminderDue:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.secondFactorReminder(ctx, e) }
	case *identityevents.WorkspaceSuspended:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.suspended(ctx, e) }
	case *identityevents.AbuseWarned:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.abuseWarned(ctx, e) }
	case *identityevents.JoinDomainLost:
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailJoinDomainUnverifiedSubject, i18n.EmailJoinDomainUnverifiedBody,
				map[string]any{"Domain": e.Domain, "Record": e.Record})
		}
	case *sendingevents.SendingDomainVerificationLost:
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailSendingDomainUnverifiedSubject, i18n.EmailSendingDomainUnverifiedBody,
				map[string]any{"Domain": e.Domain, "Record": e.Record})
		}
	case *sendingevents.TrackingDomainChanged:
		// Only a current host that fell back is told of; any other move of a Tracking host is not.
		if !e.Regressed {
			return nil
		}
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailTrackingDomainRegressedSubject, i18n.EmailTrackingDomainRegressedBody,
				map[string]any{"Host": e.Host, "From": e.From, "To": e.To, "Target": u.cfg.TrackingTarget})
		}
	case *sendingevents.TrackingDomainReplaced:
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailTrackingDomainReplacedSubject, i18n.EmailTrackingDomainReplacedBody,
				map[string]any{"Host": e.Host, "Old": e.Old, "Target": u.cfg.TrackingTarget})
		}
	case *sendingevents.TrackingDomainRemoved:
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailTrackingDomainRetiredGoneSubject, i18n.EmailTrackingDomainRetiredGoneBody,
				map[string]any{"Host": e.Host, "Target": u.cfg.TrackingTarget})
		}
	case *orchestrationevents.WebhookEndpointDisabled:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.webhookDisabled(ctx, e) }
	case *orchestrationevents.NotifyQueued:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.notify(ctx, e) }
	case *events.AuditEntry:
		// Only a join is told of; every other Audit entry calls for no Notice.
		if _, ok := joinWays[e.Action]; !ok {
			return nil
		}
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.memberJoined(ctx, e) }
	}
	return nil
}

// joinWay is one way a person comes in, which an Audit action of a join names: how the member-joined
// Notice words it, and who opened it: the member to tell, if they asked to be told. A new way (a join
// by link was one, ADR 0317) adds its action here, and no other place decides per way.
type joinWay struct {
	wording i18n.ID
	// opener is the Membership of the member who opened the way, false when nobody is to be told: the
	// way names none, or its opener did not ask to be told.
	opener func(ws *ent.Workspace, e *events.AuditEntry) (predicate.Membership, bool)
}

var joinWays = map[string]joinWay{
	events.ActionMembershipDomainJoin: {
		wording: i18n.EmailMemberJoinedWayDomain,
		// Whoever last turned Domain join on, with the choice they made then.
		opener: func(ws *ent.Workspace, _ *events.AuditEntry) (predicate.Membership, bool) {
			if ws.DomainJoinOpenerID == nil || !ws.DomainJoinNotify {
				return nil, false
			}
			return membership.ID(*ws.DomainJoinOpenerID), true
		},
	},
	events.ActionMembershipLinkJoin: {
		wording: i18n.EmailMemberJoinedWayLink,
		// The creator of the link the person joined by, and their choice as of that link, are in the
		// entry: the Workspace's current link may be another by now, or none.
		opener: func(_ *ent.Workspace, e *events.AuditEntry) (predicate.Membership, bool) {
			creator, ok := events.DiffAfter[int64](e.Diff, joinlink.FieldCreatedBy)
			if notify, _ := events.DiffAfter[bool](e.Diff, joinlink.FieldNotifyCreator); !ok || !notify {
				return nil, false
			}
			return membership.UserID(creator), true
		},
	},
}

// memberJoined tells the member who opened the way a person came in by (ADR 0317) that the join
// happened, naming the person and the way in, and tells nobody else, the joiner included. The
// member and the joiner's Membership are read now: a Notice is not sent when either is gone by
// then, or when the member who opened the way did not ask to be told.
func (u *Module) memberJoined(ctx context.Context, e *events.AuditEntry) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	scoped := u.client.Scoped(ws.ID)
	way := joinWays[e.Action]
	opens, told := way.opener(ws, e)
	if !told {
		return nil, nil
	}
	joinerID, err := strconv.ParseInt(e.TargetID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("notice: the join entry names the target %q: %w", e.TargetID, err)
	}
	joiner, err := scoped.Membership().Query().Where(membership.UserID(joinerID), access.Active()).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notice: load the joiner %d of workspace %d: %w", joinerID, ws.ID, err)
	}
	opener, err := scoped.Membership().Query().Where(opens, access.Active()).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notice: load the member who opened the way into workspace %d: %w", ws.ID, err)
	}
	if opener.UserID == joinerID || opener.Edges.User.Email == "" {
		return nil, nil
	}
	domain, _ := events.DiffAfter[string](e.Diff, joindomain.FieldDomain)
	wording := i18n.T(way.wording, map[string]any{"Domain": domain})
	name := joiner.Edges.User.Name
	if name == "" {
		name = joiner.Edges.User.Email.String()
	}
	data := map[string]any{
		workspaceKey: ws.Name,
		"Name":       name,
		"Way":        wording,
		"Link":       pagelinks.WorkspacesWorkspaceIdSettingsTeam(strconv.FormatInt(ws.ID, 10)).On(u.cfg.AppURL),
	}
	return []Notice{{
		To:      opener.Edges.User.Email.String(),
		Subject: i18n.T(i18n.EmailMemberJoinedSubject, data),
		Text:    i18n.T(i18n.EmailMemberJoinedBody, data),
	}}, nil
}

// passwordChanged tells a User their password was changed.
func passwordChanged(e *identityevents.PasswordChanged) Notice {
	return Notice{To: e.Email, Subject: i18n.T(i18n.EmailPasswordChangedSubject, nil), Text: i18n.T(i18n.EmailPasswordChangedBody, nil)}
}

// accountFooter ends every account mail with a link.
func accountFooter() string { return i18n.T(i18n.EmailAuthFooter, nil) }

// linkCopy is an account mail that carries a one-time link: its subject, the SPA page the link
// opens (which posts the token back), the line above the link, how its token is minted and when
// a queued request no longer stands.
type linkCopy struct {
	subject, intro i18n.ID
	page           func() applink.Link
	mint           func(l *users.Links, usr *ent.User, e *identityevents.LinkRequested) (string, error)
	// stale reports that a queued request cannot issue a fresh credential: the mailbox or the
	// session it was asked for lost its authority while delivery was pending.
	stale func(usr *ent.User, e *identityevents.LinkRequested) bool
}

// addressMoved is the staleness of a link mailed to the User's own address: it moved since.
func addressMoved(usr *ent.User, e *identityevents.LinkRequested) bool {
	return e.Email != usr.Email.String()
}

// sessionEnded is the staleness of a link mailed to an address the User asks for, not their own:
// the session that asked has ended since.
func sessionEnded(usr *ent.User, e *identityevents.LinkRequested) bool {
	return e.SessionEpoch != usr.SessionEpoch
}

// linkCopies is the mail of every link request.
var linkCopies = map[string]linkCopy{
	identityevents.NameUserPasswordResetRequested: {
		subject: i18n.EmailPasswordResetSubject, page: pagelinks.ResetPassword, intro: i18n.EmailPasswordResetIntro,
		mint: func(l *users.Links, usr *ent.User, _ *identityevents.LinkRequested) (string, error) {
			return l.PasswordResetLink(usr)
		},
		stale: addressMoved,
	},
	identityevents.NameUserVerificationRequested: {
		subject: i18n.EmailEmailVerifySubject, page: pagelinks.VerifyEmail, intro: i18n.EmailEmailVerifyIntro,
		mint: func(l *users.Links, usr *ent.User, e *identityevents.LinkRequested) (string, error) {
			return l.VerificationLink(usr, e.BrowserHash)
		},
		stale: func(usr *ent.User, e *identityevents.LinkRequested) bool {
			// A replacement Sign-up must not issue a credential bound to an earlier browser.
			return usr.EmailVerifiedAt != nil || addressMoved(usr, e) || sessionEnded(usr, e)
		},
	},
	identityevents.NameUserEmailChangeRequested: {
		subject: i18n.EmailEmailChangeSubject, page: pagelinks.ConfirmEmailChange, intro: i18n.EmailEmailChangeIntro,
		mint: func(l *users.Links, usr *ent.User, e *identityevents.LinkRequested) (string, error) {
			return l.EmailChangeLink(usr, e.Email)
		},
		stale: sessionEnded,
	},
	identityevents.NameUserDeletionRequested: {
		subject: i18n.EmailUserDeletionSubject, page: pagelinks.DeleteAccount, intro: i18n.EmailUserDeletionIntro,
		mint: func(l *users.Links, usr *ent.User, _ *identityevents.LinkRequested) (string, error) {
			return l.DeletionLink(usr)
		},
		stale: addressMoved,
	},
}

// link is the mail of a link request that is delivered: the link is minted now, bound to the User
// as they are (a password changed since the request ends it).
func (u *Module) link(ctx context.Context, e *identityevents.LinkRequested) ([]Notice, error) {
	c, ok := linkCopies[e.Action]
	if !ok {
		return nil, fmt.Errorf("notice: unknown link request %q", e.Action)
	}
	if !e.Deliver || e.UserID == 0 {
		return nil, nil
	}
	usr, found, err := u.user(ctx, e.UserID)
	if err != nil || !found {
		return nil, err
	}
	if c.stale(usr, e) {
		return nil, nil
	}
	token, err := c.mint(u.links, usr, e)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf("%s\n\n%s\n\n%s\n", i18n.T(c.intro, nil), c.page().With(url.Values{"token": {token}}).On(u.cfg.AppURL), accountFooter())
	notice := Notice{To: e.Email, Subject: i18n.T(c.subject, nil), Text: body}
	if e.Action == identityevents.NameUserVerificationRequested {
		notice.Verification = true
	}
	return []Notice{notice}, nil
}

// workspace is the Workspace id, which a Notice of one names.
func (u *Module) workspace(ctx context.Context, id int64) (*ent.Workspace, error) {
	ws, err := u.client.Workspace.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("notice: load workspace %d: %w", id, err)
	}
	return ws, nil
}

// user is the User id, found false when it is gone.
func (u *Module) user(ctx context.Context, id int64) (*ent.User, bool, error) {
	usr, err := u.client.User.Get(ctx, id)
	if ent.IsNotFound(err) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("notice: load user %d: %w", id, err)
	}
	return usr, true, nil
}

// addressClaimed is the notice a Sign-up or an email change to a Taken address sends its owner. It
// carries no token, so it can never be a way in.
func (u *Module) addressClaimed(e *identityevents.AddressClaimed) []Notice {
	if !e.Deliver {
		return nil
	}
	body := fmt.Sprintf("%s\n\n%s %s\n%s %s\n\n%s\n",
		i18n.T(i18n.EmailAddressTakenIntro, nil),
		i18n.T(i18n.EmailAddressTakenSignIn, nil), pagelinks.Login().On(u.cfg.AppURL),
		i18n.T(i18n.EmailAddressTakenReset, nil), pagelinks.ForgotPassword().On(u.cfg.AppURL),
		accountFooter())
	return []Notice{{To: e.Email, Subject: i18n.T(i18n.EmailAddressTakenSubject, nil), Text: body}}
}

// welcome greets a User whose Sign-up completed, to an address that is now proven.
func welcome(e *identityevents.UserSignedUp) Notice {
	greeting := e.Name
	if greeting == "" {
		greeting = i18n.T(i18n.EmailWelcomeGreetingFallback, nil)
	}
	return Notice{
		To:      e.Email,
		Subject: i18n.T(i18n.EmailWelcomeSubject, nil),
		Text:    i18n.T(i18n.EmailWelcomeBody, map[string]any{"Greeting": greeting}),
	}
}

// identityLinked tells the owner of the account that a Sign-in provider was linked, at a sign-in or
// by the User, with the link that undoes it.
func (u *Module) identityLinked(ctx context.Context, e *identityevents.IdentityLinked) ([]Notice, error) {
	usr, found, err := u.user(ctx, e.UserID)
	if err != nil || !found {
		return nil, err
	}
	token, err := u.links.NotMeLink(usr, e.IdentityID)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n",
		i18n.T(i18n.EmailIdentityLinkedIntro, map[string]any{"Provider": u.providers.DisplayName(e.Provider)}),
		i18n.T(i18n.EmailIdentityLinkedNotMe, nil), pagelinks.SigninNotMe().With(url.Values{"token": {token}}).On(u.cfg.AppURL),
		accountFooter())
	return []Notice{{To: e.Email, Subject: i18n.T(i18n.EmailIdentityLinkedSubject, nil), Text: body}}, nil
}

// userDeleted is the one mail a User deletion sends the address: the owner of the mailbox learns
// of a deletion they did not make. No token and no link.
func userDeleted(e *identityevents.UserDeleted) Notice {
	body := fmt.Sprintf("%s\n\n%s\n", i18n.T(i18n.EmailUserDeletedIntro, nil), i18n.T(i18n.EmailUserDeletedNotMe, nil))
	return Notice{To: e.Email, Subject: i18n.T(i18n.EmailUserDeletedSubject, nil), Text: body}
}

// passkeyCopy is the subject and intro of a Passkey notice by the change it reports.
var passkeyCopy = map[string][2]i18n.ID{
	identityevents.NameUserPasskeyAdded:   {i18n.EmailPasskeyAddedSubject, i18n.EmailPasskeyAddedIntro},
	identityevents.NameUserPasskeyRemoved: {i18n.EmailPasskeyRemovedSubject, i18n.EmailPasskeyRemovedIntro},
}

// passkeyChanged tells the owner of the account that a Passkey was added or removed. No token and
// no link.
func passkeyChanged(e *identityevents.PasskeyChange) ([]Notice, error) {
	c, ok := passkeyCopy[e.Action]
	if !ok {
		return nil, fmt.Errorf("notice: unknown passkey change %q", e.Action)
	}
	body := fmt.Sprintf("%s\n\n%s\n", i18n.T(c[1], map[string]any{"Name": e.Name}), i18n.T(i18n.EmailPasskeyChangedNotMe, nil))
	return []Notice{{To: e.Email, Subject: i18n.T(c[0], nil), Text: body}}, nil
}

// secondFactorReset tells the owner of the account that a Second factor reset cleared their
// Second factor, Recovery codes and Passkeys and ended their sessions (ADR 0177): whoever reset it,
// in whichever Workspace, the User learns of it. No token and no link.
func secondFactorReset(e *identityevents.SecondFactorReset) Notice {
	body := fmt.Sprintf("%s\n\n%s\n", i18n.T(i18n.EmailSecondFactorResetIntro, nil), i18n.T(i18n.EmailSecondFactorResetNotMe, nil))
	return Notice{To: e.Email, Subject: i18n.T(i18n.EmailSecondFactorResetSubject, nil), Text: body}
}

// invitation is the mail of an Invitation, with its one-time link. The Workspace and the inviter
// are named as they are now; an inviter gone since is "Someone".
func (u *Module) invitation(ctx context.Context, e *identityevents.InvitationCreated) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	who := "Someone"
	if e.InvitedBy != 0 {
		inviter, found, err := u.user(ctx, e.InvitedBy)
		if err != nil {
			return nil, err
		}
		if found && inviter.Name != "" {
			who = inviter.Name
		}
	}
	body := fmt.Sprintf(
		"%s invited you to join the \"%s\" workspace on sphericon.\n\nFollow this link to accept:\n\n%s\n\nIf you weren't expecting this, you can ignore this email.\n",
		who, ws.Name, pagelinks.InvitationsToken(e.Token).On(u.cfg.AppURL),
	)
	return []Notice{{To: e.Email, Subject: fmt.Sprintf("You're invited to %s on sphericon", ws.Name), Text: body}}, nil
}

// secondFactorRequired mails every Member of the Workspace who has no Second factor their deadline.
// The Memberships are read now, so a requirement switched off again in between mails no one.
func (u *Module) secondFactorRequired(ctx context.Context, e *identityevents.SecondFactorRequired) ([]Notice, error) {
	members, err := u.client.Scoped(e.WorkspaceID).Membership().Query().Where(access.Active()).WithUser().WithWorkspace().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("notice: load the members of workspace %d: %w", e.WorkspaceID, err)
	}
	deadlines, err := u.factors.Deadlines(ctx, members)
	if err != nil {
		return nil, fmt.Errorf("notice: read the deadlines of workspace %d: %w", e.WorkspaceID, err)
	}
	var notices []Notice
	for _, m := range members {
		if deadline, ok := deadlines[m.ID]; ok {
			notices = append(notices, u.secondFactorMail(i18n.EmailSecondFactorRequiredSubject, i18n.EmailSecondFactorRequiredBody, m, deadline))
		}
	}
	return notices, nil
}

// marketingEmailArmed tells every current member captured by the arming transaction, including
// members who already meet the requirement. A departed member has no Workspace access to protect.
func (u *Module) marketingEmailArmed(ctx context.Context, e *identityevents.MarketingEmailArmed) ([]Notice, error) {
	members, err := u.client.Scoped(e.WorkspaceID).Membership().Query().Where(membership.IDIn(e.MembershipIDs...), access.Active()).
		WithUser().WithWorkspace().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("notice: load members at arming of workspace %d: %w", e.WorkspaceID, err)
	}
	deadlines, err := u.factors.Deadlines(ctx, members)
	if err != nil {
		return nil, fmt.Errorf("notice: read the deadlines of workspace %d: %w", e.WorkspaceID, err)
	}
	body := i18n.EmailMarketingEmailArmedBody
	if e.PriorArming {
		body = i18n.EmailMarketingEmailPriorArmingBody
	}
	notices := make([]Notice, 0, len(members))
	for _, m := range members {
		data := map[string]any{
			workspaceKey: m.Edges.Workspace.Name,
			"Link":       pagelinks.AccountSecurity().On(u.cfg.AppURL),
		}
		if deadline, ok := deadlines[m.ID]; ok {
			data["Deadline"] = mailTime(deadline, m.Edges.User.Timezone)
		}
		notices = append(notices, Notice{
			To:      m.Edges.User.Email.String(),
			Subject: i18n.T(i18n.EmailMarketingEmailArmedSubject, data),
			Text:    i18n.T(body, data),
		})
	}
	return notices, nil
}

// secondFactorReminder reminds the Member of the claimed reminder that their grace ends at its
// deadline, unless they have a Second factor by now or are no longer a Member.
func (u *Module) secondFactorReminder(ctx context.Context, e *identityevents.SecondFactorReminderDue) ([]Notice, error) {
	m, err := u.client.Scoped(e.WorkspaceID).Membership().Query().
		Where(membership.ID(e.MembershipID), access.Active()).WithUser().WithWorkspace().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notice: load membership %d: %w", e.MembershipID, err)
	}
	active, err := u.factors.Active(ctx, m.UserID)
	if err != nil {
		return nil, fmt.Errorf("notice: read the second factor of user %d: %w", m.UserID, err)
	}
	if active {
		return nil, nil
	}
	return []Notice{u.secondFactorMail(i18n.EmailSecondFactorReminderSubject, i18n.EmailSecondFactorReminderBody, m, e.Deadline)}, nil
}

// workspaceKey is the data key every Notice template reads the Workspace's name under.
const workspaceKey = "Workspace"

// secondFactorMail is a Second factor mail to the Membership's User. The deadline is shown in the
// User time zone (ADR 0068); the locale is the Instance's.
func (u *Module) secondFactorMail(subject, body i18n.ID, m *ent.Membership, deadline time.Time) Notice {
	usr := m.Edges.User
	data := map[string]any{
		workspaceKey: m.Edges.Workspace.Name,
		"Deadline":   mailTime(deadline, usr.Timezone),
		"Link":       pagelinks.AccountSecurity().On(u.cfg.AppURL),
	}
	return Notice{To: usr.Email.String(), Subject: i18n.T(subject, data), Text: i18n.T(body, data)}
}

// mailTime is t as a User's mail prints it: the wall clock in the User time zone (ADR 0068) and the
// zone's name, which, unlike an abbreviation, every zone has. A User with none, or with a name the
// zone database no longer knows, reads UTC.
func mailTime(t time.Time, zone *string) string {
	loc, err := timezone.Location(zone)
	if err != nil {
		loc = time.UTC
	}
	return t.In(loc).Format("2006-01-02 15:04") + " " + loc.String()
}

// suspended tells the Owners of a suspended Workspace that its sending is frozen, why and who set
// it (ADR 0007), through the System sender because the Workspace cannot send while suspended (ADR
// 0015), and records on the Workspace that they were told. A suspension lifted since tells no one.
func (u *Module) suspended(ctx context.Context, e *identityevents.WorkspaceSuspended) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	if !suspension.Is(ws) {
		return nil, nil
	}
	reason := ""
	if ws.SuspensionReason != nil {
		reason = *ws.SuspensionReason
	}
	// The owner never sees a Staff member's id: the CLI and every Staff member are "Sphericon staff".
	actor := i18n.EmailWorkspaceSuspendedActorStaff
	if ws.SuspendedByKind != nil && *ws.SuspendedByKind == suspensionactor.System {
		actor = i18n.EmailWorkspaceSuspendedActorSystem
	}
	data := map[string]any{workspaceKey: ws.Name, "Reason": reason, "Actor": i18n.T(actor, nil), "Support": u.cfg.Support}
	notices, err := u.toOwners(ctx, ws.ID, i18n.EmailWorkspaceSuspendedSubject, i18n.EmailWorkspaceSuspendedBody, data)
	if err != nil {
		return nil, err
	}
	if err := u.workspaces.MarkAbuseFreezeNotified(ctx, u.client, ws.ID); err != nil {
		return nil, fmt.Errorf("notice: record the suspension notice of workspace %d: %w", ws.ID, err)
	}
	return notices, nil
}

// disabledReasons words why the delivery disabled a Webhook endpoint. An Owner disabling one is
// told nothing.
var disabledReasons = map[orchestrationevents.WebhookDisabledReason]i18n.ID{
	orchestrationevents.WebhookDisabledGone:              i18n.EmailWebhookDisabledReasonGone,
	orchestrationevents.WebhookDisabledPersistentFailure: i18n.EmailWebhookDisabledReasonPersistentFailure,
}

// abuseWarned passes the deliverability warning of a breach on a Workspace's Sending domain to its
// Owners (ADR 0273).
func (u *Module) abuseWarned(ctx context.Context, e *identityevents.AbuseWarned) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	data := map[string]any{
		workspaceKey: ws.Name, "Support": u.cfg.Support,
		"Domain": e.Domain, "Metric": e.Metric, "Rate": e.Rate, "Limit": e.Limit, "Count": e.Count, "Total": e.Total,
	}
	return u.toOwners(ctx, e.WorkspaceID, i18n.EmailAbuseWarningSubject, i18n.EmailAbuseWarningBody, data)
}

// webhookDisabled tells a Workspace's Owners that the delivery disabled one of its Webhook
// endpoints, and why.
func (u *Module) webhookDisabled(ctx context.Context, e *orchestrationevents.WebhookEndpointDisabled) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	data := map[string]any{
		workspaceKey: ws.Name,
		"URL":        e.Origin,
		"Failures":   e.Failures,
		"Window":     e.Window.String(),
	}
	reason := disabledReasons[e.Reason]
	if e.Reason == orchestrationevents.WebhookDisabledPersistentFailure && !e.Measured() {
		reason = i18n.EmailWebhookDisabledReasonPersistentFailureUnmeasured
	}
	data["Reason"] = i18n.T(reason, data)
	return u.toOwners(ctx, e.WorkspaceID, i18n.EmailWebhookDisabledSubject, i18n.EmailWebhookDisabledBody, data)
}

// toOwners is the notice, rendered from data, to every Owner of the Workspace with an address.
func (u *Module) toOwners(ctx context.Context, workspaceID int64, subject, body i18n.ID, data map[string]any) ([]Notice, error) {
	owners, err := u.owners.Owners(ctx, u.client.Scoped(workspaceID))
	if err != nil {
		return nil, fmt.Errorf("notice: load the owners of workspace %d: %w", workspaceID, err)
	}
	subjectText, bodyText := i18n.T(subject, data), i18n.T(body, data)
	var notices []Notice
	for _, m := range owners {
		if usr := m.Edges.User; usr != nil && usr.Email != "" {
			notices = append(notices, Notice{To: usr.Email.String(), Subject: subjectText, Text: bodyText})
		}
	}
	return notices, nil
}

// maskedEmail keeps the first character of each part and the top-level domain.
func maskedEmail(email emailaddress.Address) string {
	local, domain := email.Local(), email.Domain()
	firstLocal, _ := utf8.DecodeRuneInString(local)
	firstDomain, _ := utf8.DecodeRuneInString(domain)
	masked := string(firstLocal) + "***@" + string(firstDomain) + "***"
	if i := strings.LastIndexByte(domain, '.'); i >= 0 {
		masked += domain[i:]
	}
	return masked
}
func (u *Module) emailChanged(ctx context.Context, e *identityevents.EmailChanged) ([]Notice, error) {
	// The event carries the address a User holds, already in its Email case.
	newEmail, err := emailaddress.Parse(e.NewEmail)
	if err != nil {
		return nil, err
	}
	body := i18n.T(i18n.EmailEmailChangedIntro, map[string]any{"Email": maskedEmail(newEmail)})
	action := i18n.T(i18n.EmailEmailChangedContact, nil)
	if e.RecoveryID != 0 {
		token, err := u.links.EmailRecoveryLink(ctx, e)
		if err != nil {
			return nil, err
		}
		if token != "" {
			action = i18n.T(i18n.EmailEmailChangedUndo, nil) + "\n" + pagelinks.UndoEmailChange().With(url.Values{"token": {token}}).On(u.cfg.AppURL)
		}
	}
	return []Notice{{To: e.Email, Subject: i18n.T(i18n.EmailEmailChangedSubject, nil), Text: body + "\n\n" + action + "\n"}}, nil
}

// notify is the Notice of a Notify (ADR 0125): to each Member the event names who still holds the
// Membership and has an address, read now, so a Member who left since gets nothing. The subject
// names the Workspace and the Rule or Automation and no Contact value; the body is the frame (the
// source, the Contact as the Notify worded it, a link to the Contact) and the author's text, which
// the Notify rendered with every Contact-supplied value inert.
func (u *Module) notify(ctx context.Context, e *orchestrationevents.NotifyQueued) ([]Notice, error) {
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	members, err := u.client.Scoped(e.WorkspaceID).Membership().Query().
		Where(membership.IDIn(e.MembershipIDs...), access.Active()).WithUser().All(ctx)
	if err != nil {
		return nil, fmt.Errorf("notice: load the members of notify in workspace %d: %w", e.WorkspaceID, err)
	}
	var subject, body i18n.ID
	switch e.Source {
	case orchestrationevents.NotifySourceRule:
		subject, body = i18n.EmailNotifyRuleSubject, i18n.EmailNotifyRuleBody
	case orchestrationevents.NotifySourceAutomation:
		subject, body = i18n.EmailNotifyAutomationSubject, i18n.EmailNotifyAutomationBody
	default:
		return nil, fmt.Errorf("notice: the notify in workspace %d has the source %q", e.WorkspaceID, e.Source)
	}
	data := map[string]any{
		workspaceKey: ws.Name,
		"Source":     e.SourceName,
		"Contact":    e.ContactLabel,
		"Link": pagelinks.WorkspacesWorkspaceIdContactsContactId(strconv.FormatInt(e.WorkspaceID, 10), strconv.FormatInt(e.ContactID, 10)).
			On(u.cfg.AppURL),
	}
	text := i18n.T(body, data)
	if e.Text != "" {
		text += "\n" + e.Text + "\n"
	}
	subjectText := i18n.T(subject, data)
	var notices []Notice
	for _, m := range members {
		if usr := m.Edges.User; usr != nil && usr.Email != "" {
			notices = append(notices, Notice{To: usr.Email.String(), Subject: subjectText, Text: text, Delivery: DeliveryAboutContact, ContactID: e.ContactID})
		}
	}
	return notices, nil
}
