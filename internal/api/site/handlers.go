// Package site implements the /site surface: the API of the frontend SPA, authenticated by the
// session cookie.
package site

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/identitytokens"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/joindomains"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/oauthclients"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/signup"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/setupchecklist"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/sending/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/kernel/authtoken"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspacedeletion"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

// mapper turns ent entities into site API resources (generated by goverter).
var mapper = &resources.ConverterImpl{}

// inputs turns request bodies into the modules' inputs (generated by goverter).
var inputs = &resources.InputsImpl{}

type Handlers struct {
	users           *users.Module
	invitations     *invitations.Module
	workspaces      *workspaces.Module
	revenues        *orders.Revenues
	memberships     *memberships.Module
	deletion        *workspacedeletion.UseCase
	bus             *events.Bus
	webhooks        *webhookendpoints.Module
	identityTokens  *identitytokens.Module
	broadcasts      *broadcasts.Module
	broadcastViews  *broadcasts.Views
	sendingDomains  *sendingdomains.Module
	trackingDomains *trackingdomains.Module
	joinDomains     *joindomains.Module
	integrations    *integrations.Module
	captured        *capturedmessages.Module
	links           *users.Links
	requests        *users.Requests
	tracker         *messagetoken.Tracker
	appURL          origin.Origin
	outbound        *outboundmessages.Module
	segments        *segments.Module
	segmentSaving   *segmentsaving.UseCase
	// contactsExport is the CSV export of a Segment's Contacts, or of all of them (ADR 0138).
	contactsExport *contactsexport.Module
	contacts       *contacts.Module
	erasure        *contacterasure.UseCase
	tags           *tags.Module
	tagDeletion    *tagdeletion.UseCase
	// customFieldRetyping is the use case behind editing a Custom field.
	customFieldRetyping *customfieldretyping.UseCase
	// integrationDeletion and sendingDomainDeletion are the use cases behind deleting an Integration
	// or a Sending domain.
	integrationDeletion   *integrationdeletion.UseCase
	sendingDomainDeletion *sendingdomaindeletion.UseCase
	bindings              *bindings.Module
	templates             *emailtemplates.Module
	templateViews         *emailtemplates.Views
	brandKit              *brandkits.Module
	automations           *automations.Module
	automationViews       *automations.Views
	rules                 *rules.Module
	oauth                 *oauthclients.Module
	apiTokens             *apitokens.Module
	audit                 *auditlog.Log
	attention             *needsattentionreport.UseCase
	setupChecklist        *setupchecklist.Module
	supportEmail          string
	analytics             *analyticsreport.UseCase
	sessions              *auth.Sessions
	secondFactor          *secondfactors.Module
	admission             *admission.Module
	signUp                *signup.Module
	userDeletion          *userdeletion.UseCase
	passkeys              *passkeys.Module
	now                   func() time.Time
	accountLink           *accountlink.Link
	migrations            Migrations
	instance              *instancestates.Module
	workspaceView         *workspaceview.UseCase
	origins               Origins
	// signupSurvey is the Sign-up survey: whether a public sign-up marks its User as owing it,
	// and the submit.
	signupSurvey *signupsurveyresponses.Module
	// signupItems is the Instance's Sign-up items and their Legal documents (ADR 0062).
	signupItems *signupitems.Module
	// consentRecords is the Users' decisions on the Sign-up items (ADR 0062).
	consentRecords *consentrecords.Module
	// login is the User's Login: the password, second and Passkey steps of signing in (ADR 0020).
	login *userlogin.Module
	// signin is the Sign-in providers of the Instance (ADR 0048).
	signin *signinprovider.Providers
	// unsubscribe records an opt-out (a use case, ADR 0102).
	unsubscribe   *unsubscriberecording.UseCase
	suppressions  *suppressions.Module
	confirmations *confirmations.Module
	// confirmationRequests asks for a Contact's confirmation email and reads the confirmation page.
	confirmationRequests *confirmationrequests.Module
	tracking             *engagementtracking.Module
	channelStops         *channelstop.Module
	exports              *dataexport.Exporter
	// contactImports is the CSV import of Contacts (ADR 0138).
	contactImports *contactimports.Module
}

// Origins are the public origins besides the app's own that a Workspace resource names: where an
// AI agent connects (config.MCPOrigin) and where the tracker snippet loads from and posts to
// (config.TrackerOrigin). A new one is a field here, one line in the resource and one in the wiring.
type Origins struct {
	MCP     origin.Origin
	Tracker origin.Origin
}

// Deps is everything the /site handlers are built from. The domain modules are
// the shared singletons the composition root registers once, so /site and /api
// cannot diverge on how a module is constructed.
type Deps struct {
	Users *users.Module
	// Invitations issues, revokes and looks up the Invitations of a Workspace (ADR 0102).
	Invitations *invitations.Module
	// Workspaces is the Workspace with its settings; Memberships the lookup of a scope, the Roles
	// and their changes (ADR 0102).
	Workspaces  *workspaces.Module
	Memberships *memberships.Module
	// Revenues reads revenue from the Order Movements: the Control group report (ADR 0163).
	Revenues *orders.Revenues
	// Deletion is the Workspace deletion cycle (ADR 0043).
	Deletion *workspacedeletion.UseCase
	// Instance is the Instance state, whose Release check (ADR 0032) finds the newer release an
	// owner is told of.
	Instance *instancestates.Module
	// Attempts counts the password-reset mails per account (ADR 0025).
	Attempts *throttle.Attempts
	OAuth    *oauthclients.Module
	// APITokens mints, lists and revokes the Workspace's API tokens, its Connections and the
	// Personal tokens of its members (ADR 0061).
	APITokens *apitokens.Module
	Bus       *events.Bus
	Webhooks  *webhookendpoints.Module
	// IdentityTokens keeps the Identity secret (ADR 0171).
	IdentityTokens *identitytokens.Module
	Outbound       *outboundmessages.Module
	Segments       *segments.Module
	ContactsExport *contactsexport.Module
	SegmentSaving  *segmentsaving.UseCase
	Contacts       *contacts.Module
	Erasure        *contacterasure.UseCase
	Tags           *tags.Module
	TagDeletion    *tagdeletion.UseCase
	// CustomFieldRetyping is the use case behind editing a Custom field (ADR 0102).
	CustomFieldRetyping *customfieldretyping.UseCase
	Bindings            *bindings.Module
	Templates           *emailtemplates.Module
	TemplateViews       *emailtemplates.Views
	BrandKit            *brandkits.Module
	Automations         *automations.Module
	AutomationViews     *automations.Views
	Rules               *rules.Module
	Broadcasts          *broadcasts.Module
	BroadcastViews      *broadcasts.Views
	SendingDomains      *sendingdomains.Module
	TrackingDomains     *trackingdomains.Module
	JoinDomains         *joindomains.Module
	Integrations        *integrations.Module
	// IntegrationDeletion and SendingDomainDeletion are the use cases behind deleting an Integration
	// or a Sending domain (ADR 0102).
	IntegrationDeletion   *integrationdeletion.UseCase
	SendingDomainDeletion *sendingdomaindeletion.UseCase
	// CapturedMessages is the store of what the Workspace's Test inbox kept.
	CapturedMessages *capturedmessages.Module
	Tokens           *authtoken.Signer
	Tracker          *messagetoken.Tracker
	AppURL           origin.Origin
	Audit            *auditlog.Log
	// Attention reads what in a Workspace needs a member's action now.
	Attention *needsattentionreport.UseCase
	// SetupChecklist reads the Setup checklist and stamps its first completion.
	SetupChecklist *setupchecklist.Module
	// SupportEmail is where a suspended Workspace's owner appeals (SPHERICON_SUPPORT_EMAIL).
	SupportEmail string
	// Origins are the public origins a Workspace's pages point at besides the app's own.
	Origins   Origins
	Analytics *analyticsreport.UseCase
	// Sessions issues the session cookie on login (ADR 0020). The composition
	// root (server.New) builds it from the instance secret and SPHERICON_SESSION_TTL.
	Sessions *auth.Sessions
	// SecondFactor enrolls, verifies, resets and reads a User's TOTP Second factor (ADR 0020).
	SecondFactor *secondfactors.Module
	// Admission admits a request made on a session to the operation it addresses (ADR 0061).
	Admission *admission.Module
	// UserLogin is the User's Login: signing in by password, Second factor or Passkey (ADR 0020).
	UserLogin *userlogin.Module
	// SignUp is the Sign-up and every step that makes a User Verified with its first Workspace (a
	// domain module of identity, ADR 0102): the verification and reset links, a Sign-up without verification and
	// the provider sign-in.
	SignUp *signup.Module
	// UserDeletion is a User's deletion of themself (a use case, ADR 0050, ADR 0111).
	UserDeletion *userdeletion.UseCase
	// Passkeys registers a User's Passkeys (ADR 0052).
	Passkeys *passkeys.Module
	// Clock is the Instance clock (app.Clock) the handlers read: the site session's expiry and a
	// Two-factor requirement's grace among others (ADR 0020). Required; tests inject one to move
	// past a session's lifetime or a grace period.
	Clock func() time.Time
	// AccountLink mints the Owner's Account link token; nil when the installation is
	// not configured for it, which leaves the operation answering 404.
	AccountLink *accountlink.Link
	// WorkspaceView reads a Workspace as its members see it (a use case, ADR 0111): its Holds
	// come from the module the send path reads, so the same license gate applies (ADR 0009).
	WorkspaceView *workspaceview.UseCase
	// SignupSurvey is the Sign-up survey module (built with signupsurveyresponses.Enabled).
	SignupSurvey *signupsurveyresponses.Module
	// SignupItems is the Instance's Sign-up items and their Legal documents.
	SignupItems *signupitems.Module
	// ConsentRecords is the Users' decisions on the Sign-up items.
	ConsentRecords *consentrecords.Module
	// Signin is the Sign-in providers the Instance enabled (ADR 0048); none enabled when
	// no provider is configured.
	Signin *signinprovider.Providers
	// Migrations runs the pending migrations from the error page of a development server
	// (ADR 0033); nil on any other, which leaves the operation answering 404.
	Migrations Migrations
	// Unsubscribe records an opt-out (a use case, ADR 0102).
	Unsubscribe *unsubscriberecording.UseCase
	// Suppressions adds, lists and lifts the Workspace's Suppressions.
	Suppressions *suppressions.Module
	// Confirmations performs a double opt-in and records and reads a Contact's SMS consent.
	Confirmations *confirmations.Module
	// ConfirmationRequests asks for a Contact's confirmation email, from the console or from the page
	// of an expired link, and reads what that page shows (ADR 0013).
	ConfirmationRequests *confirmationrequests.Module
	// Tracking records and reads the Engagement tracking consent of a Contact's Destinations.
	Tracking *engagementtracking.Module
	// ChannelStops records an SMS opt-out of a Contact's phone by hand.
	ChannelStops *channelstop.Module
	// Exports is the Data export of a Contact (ADR 0021), projected onto this surface's contract
	// (resources.ExportMapper).
	Exports *dataexport.Exporter
	// ContactImports is the CSV import of Contacts (ADR 0138).
	ContactImports *contactimports.Module
}

// Migrations is the seam of the error page's button: it runs the migrations the database has
// not run and reports how many ran (db.PageMigrations).
type Migrations interface {
	Apply(ctx context.Context) (int, error)
}

func NewHandlers(d *Deps) *Handlers {
	now := d.Clock
	if now == nil {
		panic("site: Deps.Clock is required: the handlers read the Instance clock")
	}
	h := &Handlers{
		users: d.Users, invitations: d.Invitations, workspaces: d.Workspaces, revenues: d.Revenues, memberships: d.Memberships, deletion: d.Deletion, bus: d.Bus, webhooks: d.Webhooks, identityTokens: d.IdentityTokens, outbound: d.Outbound,
		segments: d.Segments, contactsExport: d.ContactsExport, segmentSaving: d.SegmentSaving, contacts: d.Contacts, erasure: d.Erasure, tags: d.Tags, tagDeletion: d.TagDeletion, customFieldRetyping: d.CustomFieldRetyping, unsubscribe: d.Unsubscribe, bindings: d.Bindings, templates: d.Templates, templateViews: d.TemplateViews, brandKit: d.BrandKit,
		automations: d.Automations, automationViews: d.AutomationViews, rules: d.Rules, broadcasts: d.Broadcasts, broadcastViews: d.BroadcastViews,
		sendingDomains: d.SendingDomains, trackingDomains: d.TrackingDomains, joinDomains: d.JoinDomains, integrations: d.Integrations, integrationDeletion: d.IntegrationDeletion, sendingDomainDeletion: d.SendingDomainDeletion, captured: d.CapturedMessages, links: users.NewLinks(d.Users, d.Tokens), requests: users.NewRequests(d.Users, d.Attempts), tracker: d.Tracker, appURL: d.AppURL,
		oauth: d.OAuth, apiTokens: d.APITokens, audit: d.Audit, attention: d.Attention, setupChecklist: d.SetupChecklist, supportEmail: d.SupportEmail, origins: d.Origins, analytics: d.Analytics, sessions: d.Sessions, secondFactor: d.SecondFactor, admission: d.Admission, signUp: d.SignUp, userDeletion: d.UserDeletion, passkeys: d.Passkeys, now: now, instance: d.Instance, accountLink: d.AccountLink, workspaceView: d.WorkspaceView, signupSurvey: d.SignupSurvey, signupItems: d.SignupItems, consentRecords: d.ConsentRecords,
		suppressions: d.Suppressions, confirmations: d.Confirmations, confirmationRequests: d.ConfirmationRequests, tracking: d.Tracking, channelStops: d.ChannelStops, exports: d.Exports, contactImports: d.ContactImports,
		signin:     d.Signin,
		migrations: d.Migrations,
		login:      d.UserLogin,
	}
	return h
}

var _ siteapi.Handler = (*Handlers)(nil)

// NewError answers a refused or failed request with the contract's Problem: the status and
// the body are decided once for every surface (internal/api/problem).
func (*Handlers) NewError(ctx context.Context, err error) *siteapi.ProblemDetailsStatusCode {
	return problem.Site(ctx, err)
}

// actor is the signed-in User as the actor of an Audit entry (ADR 0022), with the
// display name snapshotted from the User the security handler loaded.
func (*Handlers) actor(ctx context.Context) events.Actor {
	a := auth.GetSiteAuth(ctx)
	if a == nil {
		return events.Actor{}
	}
	return events.Actor{Kind: events.ActorUser, ID: publicid.Encode(a.User.ID), Name: a.User.Name}
}
