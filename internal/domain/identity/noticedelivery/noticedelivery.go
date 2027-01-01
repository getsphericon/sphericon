// Package noticedelivery is Notice delivery (GLOSSARY, ADR 0105), a domain module of identity
// without a table (ADR 0112): what sphericon
// tells a person on its own behalf when one of its domain events says something happened that they
// must know of. A User is sent their account's links and notices (a verification link, a password
// reset, a deleted Passkey, a Second factor reset, …), a Member their Workspace's invitation and
// Second factor deadline, and the Owners of a Workspace what happened to its standing and its configuration (a suspension,
// a lost domain, a Connection that stopped sending, a disabled Webhook endpoint, …).
//
// The events are published by the modules that make the change, in its transaction, and know
// nothing of who is told or how; Issue is called by the Notices' event consumer and hands it, for
// one event, the Notices it calls for, each addressed and worded: the recipients and whatever the
// copy needs are read when the event is handled, and a link that signs in or proves something is
// minted then, bound to the User as they are. The consumer queues one send job per recipient
// (internal/jobs), so a failed send is retried on its own, and each job calls Send, which hands the
// Notice to the System sender and judges a failure.
//
// Nothing about an erased Contact is sent (ADR 0021): Issue and Send ask Contacts, which the
// Contacts module of the context above answers. A change of a Connection's sending is told only
// while it stands: Issue asks Connections, which sending answers.
//
// It imports only identity's modules: what happened in another context, a disabled Webhook endpoint
// among them, is worded from the facts its event carries, as they were when it happened.
//
// An event of a User's account belongs to no Workspace, and a Workspace's Owners are read across
// the Instance by the Workspace's id, so there is no *scoped.Scoped to take: this module holds the
// raw *ent.Client, one of the closed list of docs/architecture/workspace-scoping.md (Workspace scoping).
package noticedelivery

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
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
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships/access"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationtokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// Notice is one message to one person: the address it goes to, its subject and its plain-text
// body, worded in the Instance's locale.
type Notice struct {
	To           string
	Subject      string
	Text         string
	Verification bool
	// ContactID is the Contact a Notify's Notice is about, 0 for any other Notice. The Contact's
	// values are in its text, so Issue hands over none about an erased Contact, and its send job names
	// the Contact, for Send to check again.
	ContactID int64
}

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

// AccountNotices issues Notices about an account's links, address and linked identities.
type AccountNotices struct {
	client    *ent.Client
	links     *users.Links
	providers *signinprovider.Providers
	appURL    origin.Origin
}

// NewAccountNotices builds the account Notice issuer with the links it can mint.
func NewAccountNotices(client *ent.Client, links *users.Links, providers *signinprovider.Providers, appURL origin.Origin) *AccountNotices {
	return &AccountNotices{client: client, links: links, providers: providers, appURL: appURL}
}

// Contacts says whether a Contact is still there.
type Contacts interface {
	Exists(ctx context.Context, s *scoped.Scoped, id int64) (bool, error)
}

// Connections reads a Connection when the Notice of a change of its sending is issued.
type Connections interface {
	// Tell answers nil when what ev says no longer holds, or is of what Needs attention does not
	// show: the change is not told.
	Tell(ctx context.Context, s *scoped.Scoped, ev events.DomainEvent) (*ConnectionNow, error)
	// Told records, on the transaction s that queues the Notices of ev, that the change is told, so
	// that the end of it is, and says whether it still holds.
	Told(ctx context.Context, s *scoped.Scoped, ev events.DomainEvent) (bool, error)
}

// ConnectionNow is what a Notice says of a Connection that its event does not carry.
type ConnectionNow struct {
	// SendsNothing says no enabled Integration sends through the Connection.
	SendsNothing bool
	// Held says something holds every send through the Connection, answered for the end of a change.
	Held bool
	// Page is the frontend page the Connection is looked after on.
	Page applink.Link
}

// Module issues the Notices of the domain events and sends them.
type Module struct {
	sender      messaging.EmailSender
	contacts    Contacts
	connections Connections
	now         func() time.Time
	client      *ent.Client
	accounts    *AccountNotices
	factors     *secondfactors.Module
	tokens      *apitokens.Module
	connected   *organizationtokens.Module
	workspaces  *workspaces.Module
	owners      *memberships.Module
	// invitations names what an Invitation admits to.
	invitations *invitations.Module
	cfg         Config
	bus         *events.Bus
}

// Deps is what Notice delivery is built over: the account Notice issuer and the modules whose
// changes it reports, the System sender (nil on an Instance with no outbound mail), the check of a
// Contact a Notice is about, the check of a Connection's change and the Instance's clock.
type Deps struct {
	Sender      messaging.EmailSender
	Contacts    Contacts
	Connections Connections
	Now         func() time.Time
	Client      *ent.Client
	Accounts    *AccountNotices
	Factors     *secondfactors.Module
	Tokens      *apitokens.Module
	// Organizations reads the agent connections a User has to Organizations (ADR 0412).
	Organizations *organizationtokens.Module
	Workspaces    *workspaces.Module
	Owners        *memberships.Module
	Invitations   *invitations.Module
	Config        Config
	// Bus opens the transaction that queues the Notices of a change and records it as told.
	Bus *events.Bus
}

// New builds Notice delivery.
func New(deps Deps) *Module {
	return &Module{
		sender: deps.Sender, contacts: deps.Contacts, connections: deps.Connections, now: deps.Now,
		client: deps.Client, accounts: deps.Accounts, factors: deps.Factors, tokens: deps.Tokens, connected: deps.Organizations,
		workspaces: deps.Workspaces, owners: deps.Owners, invitations: deps.Invitations, cfg: deps.Config, bus: deps.Bus,
	}
}

// Queue queues the send jobs of notices: in the transaction in, or on its own where in is nil.
type Queue func(ctx context.Context, in events.InTx, notices []Notice) error

// Issue hands the Notices ev calls for to queue. A change of a Connection is recorded as told in
// the same transaction (Connections.Told), so that its end is told exactly when its Notices are
// queued; one that no longer holds by then queues nothing. An event with no Notice to send never
// reaches queue (noticesOf). An error leaves the event to be handled again.
func (u *Module) Issue(ctx context.Context, ev events.DomainEvent, queue Queue) error {
	notices, err := u.noticesOf(ctx, ev)
	if err != nil || len(notices) == 0 {
		return err
	}
	if err := u.queueTold(ctx, ev, notices, queue); err != nil {
		return fmt.Errorf("queue the notices of %q: %w", ev.EventName(), err)
	}
	return nil
}

// noticesOf is the Notices ev calls for (CallsForNotices), none when it calls for none: an event
// of no Notice, a request that is not delivered, a User gone since, a suspension lifted since, a
// Contact erased since, or an Instance with no System sender, which sends no event's Notices. A
// suspension's notice is recorded on the Workspace (workspaces.Module.MarkAbuseFreezeNotified) when
// it is issued. An event handled again has everything read and minted again.
func (u *Module) noticesOf(ctx context.Context, ev events.DomainEvent) ([]Notice, error) {
	issue := issuerOf(ev)
	if issue == nil {
		return nil, nil
	}
	if u.sender == nil {
		slog.InfoContext(ctx, "notice: no system sender, the event's notices are not sent", "event", ev.EventName())
		return nil, nil
	}
	return issue(ctx, u)
}

// queueTold runs queue for the notices of ev, in the transaction that records the change as told
// where its end is told too.
func (u *Module) queueTold(ctx context.Context, ev events.DomainEvent, notices []Notice, queue Queue) error {
	workspaceID, told := toldOf(ev)
	if !told {
		return queue(ctx, nil, notices)
	}
	return u.bus.WithinScopedTx(ctx, scoped.New(u.client, workspaceID), func(ts *scoped.Scoped) error {
		stands, err := u.connections.Told(ctx, ts, ev)
		if err != nil || !stands {
			return err
		}
		return queue(ctx, ts, notices)
	})
}

// CallsForNotices reports whether ev calls for Notices, which Issue issues: an account's event, a
// change of a Workspace its people are told of, and a Tracking host that fell back. It reads the
// event alone, as the filter of the Notices' consumer must (ADR 0101).
func CallsForNotices(ev events.DomainEvent) bool {
	return issuerOf(ev) != nil
}

// issuer issues the Notices of one event, reading and minting what their copy needs.
type issuer func(ctx context.Context, u *Module) ([]Notice, error)

// issuerOf is the one place that says which events call for Notices and how each is issued: nil
// for an event that calls for none. It reads the event alone; the issuer it returns does the reads.
// A new Notice is added here (the sending context's in sendingIssuerOf), and both CallsForNotices
// and Issue follow.
func issuerOf(ev events.DomainEvent) issuer {
	switch e := ev.(type) {
	case *identityevents.LinkRequested:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.accounts.link(ctx, e) }
	case *identityevents.AddressClaimed:
		return func(_ context.Context, u *Module) ([]Notice, error) { return u.accounts.addressClaimed(e), nil }
	case *identityevents.UserSignedUp:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{welcome(e)}, nil }
	case *identityevents.EmailChanged:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.accounts.emailChanged(ctx, e) }
	case *identityevents.PasswordChanged:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.passwordChanged(ctx, e) }
	case *identityevents.CredentialCreated:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.credentialCreated(ctx, e) }
	case *identityevents.SigninConfirmationRequested:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.accounts.signinConfirmation(ctx, e) }
	case *identityevents.IdentityLinked:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.accounts.identityLinked(ctx, e) }
	case *identityevents.UserDeleted:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{userDeleted(e)}, nil }
	case *identityevents.PasskeyChange:
		return func(context.Context, *Module) ([]Notice, error) { return passkeyChanged(e) }
	case *identityevents.SecondFactorReset:
		return func(context.Context, *Module) ([]Notice, error) { return []Notice{secondFactorReset(e)}, nil }
	case *identityevents.BillingInvitationCreated:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.billingInvitation(ctx, e) }
	case *identityevents.OrganizationHandedOver:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.handedOver(ctx, e) }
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
	return sendingIssuerOf(ev)
}

// sendingIssuerOf is issuerOf for the events of the sending context.
func sendingIssuerOf(ev events.DomainEvent) issuer {
	switch e := ev.(type) {
	case *sendingevents.SendingDomainVerificationLost:
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailSendingDomainUnverifiedSubject, i18n.EmailSendingDomainUnverifiedBody,
				map[string]any{"Domain": e.Domain, "Record": e.Record})
		}
	case *sendingevents.ConnectionSendingStopped:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.connectionStopped(ctx, e) }
	case *sendingevents.ConnectionProbationStarted:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.connectionOnProbation(ctx, e) }
	case *sendingevents.ConnectionSendingResumed:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.connectionResumed(ctx, e) }
	case *sendingevents.ConnectionProviderSilent:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.connectionSilent(ctx, e) }
	case *sendingevents.ConnectionProviderAnswered:
		return func(ctx context.Context, u *Module) ([]Notice, error) { return u.connectionAnswered(ctx, e) }
	case *sendingevents.TrackingDomainChanged:
		// Only a current host that fell back is told of; any other move of a Tracking host is not.
		if !e.Regressed {
			return nil
		}
		return func(ctx context.Context, u *Module) ([]Notice, error) {
			return u.toOwners(ctx, e.WorkspaceID, i18n.EmailTrackingDomainRegressedSubject, i18n.EmailTrackingDomainRegressedBody,
				map[string]any{"Host": e.Host, "From": servingStateName(e.From), "To": servingStateName(e.To), "Target": u.cfg.TrackingTarget})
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
	}
	return nil
}

// servingStates word a Tracking host's serving state as the frontend names it.
var servingStates = map[trackinghost.ServingState]i18n.ID{
	trackinghost.Pending:     i18n.ReasonsTrackingStatePending,
	trackinghost.DNSVerified: i18n.ReasonsTrackingStateDnsVerified,
	trackinghost.Serving:     i18n.ReasonsTrackingStateServing,
}

func servingStateName(state string) string {
	return i18n.T(servingStates[trackinghost.ServingState(state)], nil)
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

var joinWays = map[auditaction.Action]joinWay{
	auditaction.MembershipDomainJoin: {
		wording: i18n.EmailMemberJoinedWayDomain,
		// Whoever last turned Domain join on, with the choice they made then.
		opener: func(ws *ent.Workspace, _ *events.AuditEntry) (predicate.Membership, bool) {
			if ws.DomainJoinOpenerID == nil || !ws.DomainJoinNotify {
				return nil, false
			}
			return membership.ID(*ws.DomainJoinOpenerID), true
		},
	},
	auditaction.MembershipLinkJoin: {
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
	scope := scoped.New(u.client, ws.ID)
	way := joinWays[e.Action]
	opens, told := way.opener(ws, e)
	if !told {
		return nil, nil
	}
	joinerID, err := strconv.ParseInt(e.TargetID, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("notice: the join entry names the target %q: %w", e.TargetID, err)
	}
	joiner, err := scope.Membership().Query().Where(membership.UserID(joinerID), access.Active()).WithUser().Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notice: load the joiner %d of workspace %d: %w", joinerID, ws.ID, err)
	}
	opener, err := scope.Membership().Query().Where(opens, access.Active()).WithUser().Only(ctx)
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
	name := cmp.Or(joiner.Edges.User.Name, joiner.Edges.User.Email.String())
	data := map[string]any{
		workspaceKey: ws.Name,
		"Name":       name,
		"Way":        wording,
		linkKey:      pagelinks.WorkspacesWorkspaceIdSettingsTeam(strconv.FormatInt(ws.ID, 10)).On(u.cfg.AppURL),
	}
	return []Notice{{
		To:      opener.Edges.User.Email.String(),
		Subject: i18n.T(i18n.EmailMemberJoinedSubject, data),
		Text:    i18n.T(i18n.EmailMemberJoinedBody, data),
	}}, nil
}

// passwordChanged tells a User their password was changed. A User who holds Personal tokens or Agent
// connections, read now, is told they stay, with a link to each page that lists them (ADR 0382).
func (u *Module) passwordChanged(ctx context.Context, e *identityevents.PasswordChanged) ([]Notice, error) {
	held, err := u.tokens.HeldByUser(ctx, e.UserID)
	if err != nil {
		return nil, fmt.Errorf("notice: read the credentials of user %d: %w", e.UserID, err)
	}
	connected, err := u.connected.ConnectedOrganizations(ctx, e.UserID)
	if err != nil {
		return nil, fmt.Errorf("notice: read the agent connections of user %d: %w", e.UserID, err)
	}
	body := i18n.T(i18n.EmailPasswordChangedBody, nil)
	if len(held) > 0 || len(connected) > 0 {
		var text strings.Builder
		text.WriteString(body + "\n\n" + i18n.T(i18n.EmailPasswordChangedCredentialsStay, nil) + "\n")
		for _, h := range held {
			id := strconv.FormatInt(h.WorkspaceID, 10)
			text.WriteString("\n" + h.Workspace + "\n")
			if h.PersonalTokens {
				text.WriteString(pagelinks.WorkspacesWorkspaceIdSettingsApiKeys(id).On(u.cfg.AppURL) + "\n")
			}
			if h.AgentConnections {
				text.WriteString(pagelinks.WorkspacesWorkspaceIdSettingsAiAgents(id).On(u.cfg.AppURL) + "\n")
			}
		}
		for _, org := range connected {
			text.WriteString("\n" + org.Name + "\n")
			text.WriteString(pagelinks.OrganizationsOrganizationIdTokens(strconv.FormatInt(org.ID, 10)).On(u.cfg.AppURL) + "\n")
		}
		body = text.String()
	}
	return []Notice{{To: e.Email, Subject: i18n.T(i18n.EmailPasswordChangedSubject, nil), Text: body}}, nil
}

// credentialCopy is what the Notice of a new credential says by the change it reports, and the
// Workspace's page that lists it.
var credentialCopy = map[string]struct {
	subject, intro i18n.ID
	page           func(workspaceID string) applink.Link
}{
	identityevents.NameUserPersonalTokenCreated: {
		subject: i18n.EmailPersonalTokenCreatedSubject, intro: i18n.EmailPersonalTokenCreatedIntro,
		page: pagelinks.WorkspacesWorkspaceIdSettingsApiKeys,
	},
	identityevents.NameUserAgentConnectionCreated: {
		subject: i18n.EmailAgentConnectionCreatedSubject, intro: i18n.EmailAgentConnectionCreatedIntro,
		page: pagelinks.WorkspacesWorkspaceIdSettingsAiAgents,
	},
}

// credentialCreated tells the owner of the account that a Personal token or an Agent connection was
// made: its name, when (in the User's time zone) and where to revoke it. Never the secret.
func (u *Module) credentialCreated(ctx context.Context, e *identityevents.CredentialCreated) ([]Notice, error) {
	c, ok := credentialCopy[e.Action]
	if !ok {
		return nil, fmt.Errorf("notice: unknown credential change %q", e.Action)
	}
	usr, found, err := noticeUser(ctx, u.client, e.UserID)
	if err != nil || !found {
		return nil, err
	}
	data := map[string]any{
		// An Agent connection is named by its client: kept to one line, so it writes none of the mail.
		"Name": strings.Join(strings.Fields(e.Name), " "),
		"At":   mailTime(e.CreatedAt, usr.Timezone),
	}
	if e.OrganizationID != 0 {
		org, err := u.client.Organization.Get(ctx, e.OrganizationID)
		if ent.IsNotFound(err) {
			return nil, nil
		}
		if err != nil {
			return nil, fmt.Errorf("notice: load organization %d: %w", e.OrganizationID, err)
		}
		c.intro = i18n.EmailOrganizationAgentConnectionCreatedIntro
		// A person's own words: kept to one line, so they write none of the mail.
		data["Organization"] = strings.Join(strings.Fields(org.Name), " ")
		data[linkKey] = pagelinks.OrganizationsOrganizationIdTokens(strconv.FormatInt(org.ID, 10)).On(u.cfg.AppURL)
	} else {
		ws, err := u.workspace(ctx, e.WorkspaceID)
		if err != nil {
			return nil, err
		}
		data[workspaceKey] = ws.Name
		data[linkKey] = c.page(strconv.FormatInt(ws.ID, 10)).On(u.cfg.AppURL)
	}
	body := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n", i18n.T(c.intro, data), i18n.T(i18n.EmailCredentialCreatedRevoke, data),
		data[linkKey], i18n.T(i18n.EmailCredentialCreatedNotMe, data))
	return []Notice{{To: e.Email, Subject: i18n.T(c.subject, data), Text: body}}, nil
}

// handedOver tells the person an Organization was handed over to (ADR 0411), with the page of the
// Organization; nobody when they or it are gone since.
func (u *Module) handedOver(ctx context.Context, e *identityevents.OrganizationHandedOver) ([]Notice, error) {
	usr, found, err := noticeUser(ctx, u.client, e.UserID)
	if err != nil || !found {
		return nil, err
	}
	org, err := u.client.Organization.Get(ctx, e.OrganizationID)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("notice: load organization %d: %w", e.OrganizationID, err)
	}
	if org.DeletedAt != nil {
		return nil, nil
	}
	data := map[string]any{
		// Both names are a person's own words: kept to one line, so they write none of the mail.
		"Organization": strings.Join(strings.Fields(org.Name), " "),
		"From":         strings.Join(strings.Fields(e.From), " "),
		linkKey:        pagelinks.OrganizationsOrganizationIdGeneral(strconv.FormatInt(org.ID, 10)).On(u.cfg.AppURL),
	}
	return []Notice{{
		To:      usr.Email.String(),
		Subject: i18n.T(i18n.EmailOrganizationHandedOverSubject, data),
		Text:    i18n.T(i18n.EmailOrganizationHandedOverBody, data),
	}}, nil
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
	// verification marks a verification link, whose send is not retried for ever (Notice.RetryUntil).
	verification bool
}

// addressMoved is the staleness of a link mailed to the User's own address: it moved since.
func addressMoved(usr *ent.User, e *identityevents.LinkRequested) bool {
	return e.Email != usr.Email.String()
}

// sessionEnded is the staleness of a link mailed to an address the User asks for, not their own:
// the session that asked has ended since.
func sessionEnded(usr *ent.User, e *identityevents.LinkRequested) bool {
	return !sessions.Current(usr, e.SessionEpoch)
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
		verification: true,
		mint: func(l *users.Links, usr *ent.User, _ *identityevents.LinkRequested) (string, error) {
			return l.VerificationLink(usr)
		},
		stale: func(usr *ent.User, e *identityevents.LinkRequested) bool {
			// A replacement Sign-up mails its own link.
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
func (u *AccountNotices) link(ctx context.Context, e *identityevents.LinkRequested) ([]Notice, error) {
	c, ok := linkCopies[e.Action]
	if !ok {
		return nil, fmt.Errorf("notice: unknown link request %q", e.Action)
	}
	if !e.Deliver || e.UserID == 0 {
		return nil, nil
	}
	usr, found, err := noticeUser(ctx, u.client, e.UserID)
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
	body := fmt.Sprintf("%s\n\n%s\n\n%s\n", i18n.T(c.intro, nil), c.page().With(url.Values{"token": {token}}).On(u.appURL), accountFooter())
	return []Notice{{To: e.Email, Subject: i18n.T(c.subject, nil), Text: body, Verification: c.verification}}, nil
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
func noticeUser(ctx context.Context, client *ent.Client, id int64) (*ent.User, bool, error) {
	usr, err := client.User.Get(ctx, id)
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
func (u *AccountNotices) addressClaimed(e *identityevents.AddressClaimed) []Notice {
	if !e.Deliver {
		return nil
	}
	body := fmt.Sprintf("%s\n\n%s %s\n%s %s\n\n%s\n",
		i18n.T(i18n.EmailAddressTakenIntro, nil),
		i18n.T(i18n.EmailAddressTakenSignIn, nil), pagelinks.SignIn().On(u.appURL),
		i18n.T(i18n.EmailAddressTakenReset, nil), pagelinks.ForgotPassword().On(u.appURL),
		accountFooter())
	return []Notice{{To: e.Email, Subject: i18n.T(i18n.EmailAddressTakenSubject, nil), Text: body}}
}

// welcome greets a User whose Sign-up completed, to an address that is now proven.
func welcome(e *identityevents.UserSignedUp) Notice {
	greeting := cmp.Or(e.Name, i18n.T(i18n.EmailWelcomeGreetingFallback, nil))
	return Notice{
		To:      e.Email,
		Subject: i18n.T(i18n.EmailWelcomeSubject, nil),
		Text:    i18n.T(i18n.EmailWelcomeBody, map[string]any{"Greeting": greeting}),
	}
}

// signinConfirmation mails the link that finishes a provider sign-in to the address it is for,
// nothing when the sign-in is gone.
func (u *AccountNotices) signinConfirmation(ctx context.Context, e *identityevents.SigninConfirmationRequested) ([]Notice, error) {
	mail, err := u.links.SigninConfirmationMail(ctx, e.PendingSignupID)
	if err != nil || mail == nil {
		return nil, err
	}
	body := fmt.Sprintf("%s\n\n%s\n\n%s\n\n%s\n",
		i18n.T(i18n.EmailSigninConfirmationIntro, map[string]any{"Provider": u.providers.DisplayName(mail.Provider)}),
		pagelinks.SignInConfirm().With(url.Values{"token": {mail.Token}}).On(u.appURL),
		i18n.T(i18n.EmailSigninConfirmationNotYou, nil),
		accountFooter())
	return []Notice{{To: mail.Email.String(), Subject: i18n.T(i18n.EmailSigninConfirmationSubject, nil), Text: body}}, nil
}

// identityLinked tells the owner of the account that a Sign-in provider was linked, at a sign-in or
// by the User, with the link that undoes it.
func (u *AccountNotices) identityLinked(ctx context.Context, e *identityevents.IdentityLinked) ([]Notice, error) {
	usr, found, err := noticeUser(ctx, u.client, e.UserID)
	if err != nil || !found {
		return nil, err
	}
	token, err := u.links.NotMeLink(usr, e.IdentityID)
	if err != nil {
		return nil, err
	}
	body := fmt.Sprintf("%s\n\n%s\n%s\n\n%s\n",
		i18n.T(i18n.EmailIdentityLinkedIntro, map[string]any{"Provider": u.providers.DisplayName(e.Provider)}),
		i18n.T(i18n.EmailIdentityLinkedNotMe, nil), pagelinks.SignInNotMe().With(url.Values{"token": {token}}).On(u.appURL),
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

// invitation is the mail of an Invitation, with its one-time link. The Workspaces, the Roles and the
// inviter are named as they are now; an inviter gone since is "Someone". An Invitation revoked or
// accepted by now, or none of whose Workspaces takes a member (suspended, or in its deletion
// window), mails no one: the link would be refused.
func (u *Module) invitation(ctx context.Context, e *identityevents.InvitationCreated) ([]Notice, error) {
	inv, err := u.invitations.Admitting(ctx, e.InvitationID)
	if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	who, err := u.inviterName(ctx, e.InvitedBy)
	if err != nil {
		return nil, err
	}
	places := inv.Edges.Places
	first := map[string]any{"Who": who, "Workspace": places[0].Edges.Workspace.Name, "Role": i18n.T(invitedRoles[places[0].Role], nil)}
	subject, into := i18n.T(i18n.EmailInvitationSubject, first), i18n.T(i18n.EmailInvitationIntro, first)
	if len(places) > 1 {
		subject = i18n.T(i18n.EmailInvitationSubjectMany, map[string]any{"Count": len(places)})
		into = i18n.T(i18n.EmailInvitationIntroMany, first) + "\n" + strings.Join(lo.Map(places, func(p *ent.InvitationWorkspace, _ int) string {
			return "\n" + i18n.T(i18n.EmailInvitationPlace, map[string]any{"Workspace": p.Edges.Workspace.Name, "Role": i18n.T(invitedRoles[p.Role], nil)})
		}), "")
	}
	return []Notice{u.invitationNotice(e.Email, subject, into, e.Token)}, nil
}

// invitedRoles names the Role an Invitation offers, in a mail.
var invitedRoles = map[memberrole.Invited]i18n.ID{
	memberrole.InvitedAdmin:  i18n.EmailInvitationRoleAdmin,
	memberrole.InvitedMember: i18n.EmailInvitationRoleMember,
}

// billingInvitation is the mail of an Invitation to be a Billing member, none once it has ended.
func (u *Module) billingInvitation(ctx context.Context, e *identityevents.BillingInvitationCreated) ([]Notice, error) {
	inv, err := u.invitations.Admitting(ctx, e.InvitationID)
	if errors.Is(err, invitations.ErrInvitationLinkNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	who, err := u.inviterName(ctx, e.InvitedBy)
	if err != nil {
		return nil, err
	}
	data := map[string]any{"Who": who, "Organization": inv.Edges.Organization.Name}
	return []Notice{u.invitationNotice(e.Email,
		i18n.T(i18n.EmailBillingInvitationSubject, data), i18n.T(i18n.EmailBillingInvitationIntro, data), e.Token,
	)}, nil
}

// inviterName is the name of the User who sent an Invitation, as its mail says it.
func (u *Module) inviterName(ctx context.Context, userID int64) (string, error) {
	if userID == 0 {
		return i18n.T(i18n.EmailInvitationSomeone, nil), nil
	}
	inviter, found, err := noticeUser(ctx, u.client, userID)
	if err != nil {
		return "", err
	}
	if found && inviter.Name != "" {
		return inviter.Name, nil
	}
	return i18n.T(i18n.EmailInvitationSomeone, nil), nil
}

// invitationNotice is the mail of an Invitation: what it invites to, and its link.
func (u *Module) invitationNotice(to, subject, invited, token string) Notice {
	return Notice{To: to, Subject: subject, Text: fmt.Sprintf(
		"%s\n\n%s\n\n%s\n\n%s\n",
		invited, i18n.T(i18n.EmailInvitationFollow, nil), pagelinks.InvitationsToken(token).On(u.cfg.AppURL),
		i18n.T(i18n.EmailInvitationUnexpected, nil),
	)}
}

// secondFactorRequired mails every Member of the Workspace who has no Second factor their deadline.
// The Memberships are read now, so a requirement switched off again in between mails no one.
func (u *Module) secondFactorRequired(ctx context.Context, e *identityevents.SecondFactorRequired) ([]Notice, error) {
	members, err := scoped.New(u.client, e.WorkspaceID).Membership().Query().Where(access.Active()).WithUser().WithWorkspace().All(ctx)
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
	members, err := scoped.New(u.client, e.WorkspaceID).Membership().Query().Where(membership.IDIn(e.MembershipIDs...), access.Active()).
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
		notices = append(notices, u.secondFactorMail(i18n.EmailMarketingEmailArmedSubject, body, m, deadlines[m.ID]))
	}
	return notices, nil
}

// secondFactorReminder reminds the Member of the claimed reminder that their grace ends at its
// deadline, unless they have a Second factor by now or are no longer a Member.
func (u *Module) secondFactorReminder(ctx context.Context, e *identityevents.SecondFactorReminderDue) ([]Notice, error) {
	m, err := scoped.New(u.client, e.WorkspaceID).Membership().Query().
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

// linkKey is the data key a Notice template reads the address of the page under.
const linkKey = "Link"

// workspaceKey is the data key every Notice template reads the Workspace's name under.
const workspaceKey = "Workspace"

// secondFactorMail is a Second factor mail to the Membership's User. The deadline, zero for a
// member with none, is shown in the User time zone (ADR 0068); the locale is the Instance's.
func (u *Module) secondFactorMail(subject, body i18n.ID, m *ent.Membership, deadline time.Time) Notice {
	usr := m.Edges.User
	data := map[string]any{
		workspaceKey: m.Edges.Workspace.Name,
		linkKey:      pagelinks.AccountSecurity().On(u.cfg.AppURL),
	}
	if !deadline.IsZero() {
		data["Deadline"] = mailTime(deadline, usr.Timezone)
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
	reason := lo.FromPtr(ws.SuspensionReason)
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
	owners, err := u.owners.Owners(ctx, scoped.New(u.client, workspaceID))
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
func (u *AccountNotices) emailChanged(ctx context.Context, e *identityevents.EmailChanged) ([]Notice, error) {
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
			action = i18n.T(i18n.EmailEmailChangedUndo, nil) + "\n" + pagelinks.UndoEmailChange().With(url.Values{"token": {token}}).On(u.appURL)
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
	there, err := u.contactExists(ctx, e.WorkspaceID, e.ContactID)
	if err != nil || !there {
		return nil, err // nothing about an erased Contact is issued (ADR 0021)
	}
	ws, err := u.workspace(ctx, e.WorkspaceID)
	if err != nil {
		return nil, err
	}
	members, err := scoped.New(u.client, e.WorkspaceID).Membership().Query().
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
		linkKey: pagelinks.WorkspacesWorkspaceIdContactsContactId(strconv.FormatInt(e.WorkspaceID, 10), strconv.FormatInt(e.ContactID, 10)).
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
			notices = append(notices, Notice{To: usr.Email.String(), Subject: subjectText, Text: text, ContactID: e.ContactID})
		}
	}
	return notices, nil
}
