// Package site implements the /site surface: the API of the frontend SPA, authenticated by the
// session cookie.
package site

import (
	"context"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/insights/dataexport"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/usecase/confirmationemailsaving"
	"github.com/getsphericon/sphericon/internal/usecase/segmentpreview"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/api/problem"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/api/surface"
	"github.com/getsphericon/sphericon/internal/domain/contacts/confirmations"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/identitytokens"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/tags"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/content/images"
	"github.com/getsphericon/sphericon/internal/domain/identity/accountlink"
	"github.com/getsphericon/sphericon/internal/domain/identity/admission"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/botcheck"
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
	"github.com/getsphericon/sphericon/internal/domain/sending/capturedmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/brandkitsaving"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/usecase/customfieldretyping"
	"github.com/getsphericon/sphericon/internal/usecase/eventlog"
	"github.com/getsphericon/sphericon/internal/usecase/imageupload"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/segmentsaving"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/usecase/tagdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/usecase/userdeletion"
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
	webhooks        *webhookendpoints.Module
	identityTokens  *identitytokens.Module
	broadcasts      *broadcasts.Module
	broadcastViews  *broadcasts.Views
	sendingDomains  *sendingdomains.Module
	trackingDomains *trackingdomains.Module
	eventSources    *eventsources.Module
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
	segmentPreview  *segmentpreview.UseCase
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

	confirmationEmailSaving *confirmationemailsaving.UseCase

	templates     *emailtemplates.Module
	templateViews *emailtemplates.Views
	brandKit      *brandkits.Module
	// brandKitSaving is the use case behind saving the Brand kit and making its starter Templates.
	brandKitSaving  *brandkitsaving.UseCase
	automations     *automations.Module
	automationViews *automations.Views
	rules           *rules.Module
	oauth           *oauthclients.Module
	apiTokens       *apitokens.Module
	audit           *auditlog.Log
	attention       *needsattentionreport.UseCase
	setupChecklist  *setupchecklist.Module
	locale          string
	supportEmail    string
	analytics       *analyticsreport.UseCase
	eventLog        *eventlog.UseCase
	sessions        *auth.Sessions
	secondFactor    *secondfactors.Module
	admission       *admission.Module
	signUp          *signup.Module
	userDeletion    *userdeletion.UseCase
	passkeys        *passkeys.Module
	now             func() time.Time
	accountLink     *accountlink.Link
	migrations      Migrations
	instance        *instancestates.Module
	workspaceView   *workspaceview.UseCase
	origins         Origins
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
	// botCheck gives the pages the widget's site key (ADR 0237).
	botCheck *botcheck.Guard
	// unsubscribe records an opt-out (a use case, ADR 0102).
	unsubscribe   *unsubscriberecording.UseCase
	suppressions  *suppressions.Module
	confirmations *confirmations.Module
	// confirmationRequests asks for a Contact's confirmation email and reads the confirmation page.
	confirmationRequests *confirmationrequests.Module
	tracking             *engagementtracking.Module
	consent              *consentview.UseCase
	exports              *dataexport.Exporter
	// contactImports is the CSV import of Contacts (ADR 0138).
	contactImports *contactimports.Module
	// imageUpload uploads a picture to a Workspace's image library (a use case, ADR 0078).
	imageUpload *imageupload.UseCase
	// images lists a Workspace's image library.
	images *images.Module
}

// Origins are the public origins besides the app's own that a Workspace resource names: where an
// AI agent connects (config.MCPOrigin) and where the tracker snippet loads from and posts to
// (config.TrackerOrigin). A new one is a field here, one line in the resource and one in the wiring.
type Origins struct {
	MCP     origin.Origin
	Tracker origin.Origin
}

// Deps is everything the /site handlers are built from: the modules /api is built from too
// (surface.Shared), which the composition root provides once so the surfaces cannot diverge on how a
// module is constructed, and the ones only /site calls.
type Deps struct {
	surface.Shared

	ConfirmationEmailSaving *confirmationemailsaving.UseCase

	// Links mints and reads the links the self-service account flows mail and the reference of a
	// pending sign-up.
	Links *users.Links
	Users *users.Module
	// Invitations issues, revokes and looks up the Invitations of a Workspace (ADR 0102).
	Invitations *invitations.Module
	// Memberships is the lookup of a scope, the Roles and their changes (ADR 0102).
	Memberships *memberships.Module
	// Instance is the Instance state, whose Release check (ADR 0032) finds the newer release an
	// owner is told of.
	Instance *instancestates.Module
	// Requests applies the per-address mail budgets (ADR 0025, ADR 0223).
	Requests *users.Requests
	OAuth    *oauthclients.Module
	// APITokens mints, lists and revokes the Workspace's API tokens, its Agent connections and the
	// Personal tokens of its members (ADR 0061).
	APITokens *apitokens.Module
	// IdentityTokens keeps the Identity secret (ADR 0171).
	IdentityTokens  *identitytokens.Module
	ContactsExport  *contactsexport.Module
	TemplateViews   *emailtemplates.Views
	AutomationViews *automations.Views
	JoinDomains     *joindomains.Module
	// EventSources keeps the Workspace's Event sources and their Keys (ADR 0236).
	EventSources *eventsources.Module
	Tracker      *messagetoken.Tracker
	AppURL       origin.Origin
	// SetupChecklist reads the Setup checklist and stamps its first completion.
	SetupChecklist *setupchecklist.Module
	// SupportEmail is where a suspended Workspace's owner appeals (SPHERICON_SUPPORT_EMAIL).
	SupportEmail string
	Locale       string
	// Origins are the public origins a Workspace's pages point at besides the app's own.
	Origins   Origins
	Analytics *analyticsreport.UseCase
	// EventLog lists the Event log, each Event with what its row names.
	EventLog *eventlog.UseCase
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
	// AccountLink mints the Owner's Account link token; nil when the installation is
	// not configured for it, which leaves the operation answering 404.
	AccountLink *accountlink.Link
	// SignupSurvey is the Sign-up survey module (built with signupsurveyresponses.Enabled).
	SignupSurvey *signupsurveyresponses.Module
	// SignupItems is the Instance's Sign-up items and their Legal documents.
	SignupItems *signupitems.Module
	// ConsentRecords is the Users' decisions on the Sign-up items.
	ConsentRecords *consentrecords.Module
	// Signin is the Sign-in providers the Instance enabled (ADR 0048); none enabled when
	// no provider is configured.
	Signin *signinprovider.Providers
	// BotCheck is the bot check of the guarded requests (ADR 0237); nil or off without the
	// operator's Turnstile keys.
	BotCheck *botcheck.Guard
	// Migrations runs the pending migrations from the error page of a development server
	// (ADR 0033); nil on any other, which leaves the operation answering 404.
	Migrations Migrations
	// Exports is the Data export of a Contact (ADR 0021), projected onto this surface's contract
	// (resources.ExportMapper).
	Exports *dataexport.Exporter
	// ContactImports is the CSV import of Contacts (ADR 0138).
	ContactImports *contactimports.Module
	// ImageUpload uploads a picture to a Workspace's image library (ADR 0078).
	ImageUpload *imageupload.UseCase
	// Images is a Workspace's image library, which a Member lists to reuse a picture.
	Images *images.Module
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
		users: d.Users, invitations: d.Invitations, workspaces: d.Workspaces, revenues: d.Revenues, memberships: d.Memberships, webhooks: d.Webhooks, identityTokens: d.IdentityTokens, outbound: d.Outbound,
		segments: d.Segments, contactsExport: d.ContactsExport, segmentSaving: d.SegmentSaving, segmentPreview: d.SegmentPreview, contacts: d.Contacts, erasure: d.Erasure, tags: d.Tags, tagDeletion: d.TagDeletion, customFieldRetyping: d.CustomFieldRetyping, unsubscribe: d.Unsubscribe, templates: d.Templates, templateViews: d.TemplateViews, brandKit: brandkits.New(), brandKitSaving: d.BrandKitSaving,
		automations: d.Automations, automationViews: d.AutomationViews, rules: d.Rules, broadcasts: d.Broadcasts, broadcastViews: d.BroadcastViews,
		sendingDomains: d.SendingDomains, trackingDomains: d.TrackingDomains, eventSources: d.EventSources, joinDomains: d.JoinDomains, integrations: d.Integrations, integrationDeletion: d.IntegrationDeletion, sendingDomainDeletion: d.SendingDomainDeletion, confirmationEmailSaving: d.ConfirmationEmailSaving, captured: d.CapturedMessages, links: d.Links, requests: d.Requests, tracker: d.Tracker, appURL: d.AppURL,
		oauth: d.OAuth, apiTokens: d.APITokens, audit: d.Audit, attention: d.Attention, setupChecklist: d.SetupChecklist, locale: i18n.Normalize(d.Locale), supportEmail: d.SupportEmail, origins: d.Origins, analytics: d.Analytics, eventLog: d.EventLog, sessions: d.Sessions, secondFactor: d.SecondFactor, admission: d.Admission, signUp: d.SignUp, userDeletion: d.UserDeletion, passkeys: d.Passkeys, now: now, instance: d.Instance, accountLink: d.AccountLink, workspaceView: d.WorkspaceView, signupSurvey: d.SignupSurvey, signupItems: d.SignupItems, consentRecords: d.ConsentRecords,
		suppressions: d.Suppressions, confirmations: d.Confirmations, confirmationRequests: d.ConfirmationRequests, tracking: d.Tracking, consent: d.Consent, exports: d.Exports, contactImports: d.ContactImports, imageUpload: d.ImageUpload, images: d.Images,
		signin:     d.Signin,
		botCheck:   d.BotCheck,
		migrations: d.Migrations,
		login:      d.UserLogin,
	}
	return h
}

var _ siteapi.Handler = (*Handlers)(nil)

// NewError answers a refused or failed request with the contract's Problem: the status and
// the body are decided once for every surface (internal/api/problem).
func (*Handlers) NewError(ctx context.Context, err error) *siteapi.ProblemDetailsStatusCodeWithHeaders {
	return problem.Site(ctx, err)
}

// actor is the signed-in User in their session as the actor of an Audit entry (ADR 0022), with
// the display name snapshotted from the User the security handler loaded.
func (*Handlers) actor(ctx context.Context) events.Actor {
	a := auth.GetSiteAuth(ctx)
	if a == nil {
		return events.Actor{}
	}
	return events.SessionActor(a.User.ID, a.User.Name)
}
