package events

import (
	"context"
	"encoding/json"
	"slices"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/internal/kernel/optional"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/kernel/clientip"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// NameAuditEntry is the bus type of an Audit entry (ADR 0022). Core only carries the
// type and the publish seam; the table, the subscriber and the read surfaces live in
// an Edition (ADR 0393). In the core alone the event is published and nobody consumes it.
const NameAuditEntry = "audit.entry"

// Actor kinds of an Audit entry. Scopes built from a secret rather than a login carry
// ActorIngest, which the seam never records. The kinds and the Actor type live in the
// generated scoped client (package ent), which carries the actor of a scope.
const (
	ActorUser     = ent.ActorUser
	ActorAPIToken = ent.ActorAPIToken
	ActorStaff    = ent.ActorStaff
	// ActorOrganizationToken is an Organization token (ADR 0412).
	ActorOrganizationToken = ent.ActorOrganizationToken
	ActorService           = ent.ActorService
	ActorSystem            = ent.ActorSystem
	ActorIngest            = ent.ActorIngest
)

// StaffKinds are the actor kinds of the platform's own staff identity, a human Staff member or a
// Service credential: the kinds no customer-facing read may identify (ADR 0022).
func StaffKinds() []auditactor.Kind {
	return []auditactor.Kind{auditactor.Staff, auditactor.Service}
}

// IsStaff reports whether an actor kind is one of StaffKinds.
func IsStaff(kind string) bool { return slices.Contains(StaffKinds(), auditactor.Kind(kind)) }

// StaffLabel is how a platform Staff member appears to the customer on every read
// surface (ADR 0022): the staff identity is never exposed.
const StaffLabel = "Sphericon staff"

// Actor is who performed a change. Name is a display snapshot (a User's name) so the
// entry stays readable after the actor is gone.
type Actor = ent.Actor

// CLIStaff is the actor of what platform staff does from the server's command line: a Staff
// member named "cli", which customers see as every Staff member, StaffLabel (ADR 0022).
func CLIStaff() Actor { return Actor{Kind: ActorStaff, ID: "cli"} }

// Credential kinds: what an actor acted with (ADR 0132). The kinds and the Credential type live in
// the generated scoped client (package ent), beside the Actor that carries them.
const (
	CredentialSession           = ent.CredentialSession
	CredentialPersonalToken     = ent.CredentialPersonalToken
	CredentialAgentConnection   = ent.CredentialAgentConnection
	CredentialAPIToken          = ent.CredentialAPIToken
	CredentialOrganizationToken = ent.CredentialOrganizationToken
)

// Credential is what an actor acted with; its zero value is none.
type Credential = ent.ActorCredential

// SessionActor is the actor of what a User does in their own session in the app.
func SessionActor(userID int64, userName string) Actor {
	return Actor{Kind: ActorUser, ID: strconv.FormatInt(userID, 10), Name: userName, Credential: Credential{Kind: CredentialSession}}
}

// ActorToken is the token an actor acts with: its row id and a snapshot of its name.
type ActorToken struct {
	ID   int64
	Name string
}

// PersonalTokenActor is the actor of what a Personal token does (ADR 0061): its User, with the
// token as the credential, so the Audit log tells it apart from what the User did in their session.
func PersonalTokenActor(userID int64, userName string, token ActorToken) Actor {
	return Actor{Kind: ActorUser, ID: strconv.FormatInt(userID, 10), Name: userName, Credential: Credential{
		Kind: CredentialPersonalToken, TokenID: strconv.FormatInt(token.ID, 10), TokenName: token.Name,
	}}
}

// AgentConnectionClient is the OAuth client of an Agent connection as it declared itself: its name, and the host of its
// client id, empty unless that id is the URL of a Client ID Metadata Document.
type AgentConnectionClient struct {
	Name string
	Host string
}

// AgentConnectionActor is the actor of what an Agent connection does (ADR 0061): its User, with the Agent connection
// and the client the User approved as the credential. The kind stays the User's, which the Test
// send rule that mails only the asking User relies on.
func AgentConnectionActor(userID int64, userName string, token ActorToken, client AgentConnectionClient) Actor {
	return Actor{Kind: ActorUser, ID: strconv.FormatInt(userID, 10), Name: userName, Credential: Credential{
		Kind: CredentialAgentConnection, TokenID: strconv.FormatInt(token.ID, 10), TokenName: token.Name,
		ClientName: client.Name, ClientHost: client.Host,
	}}
}

// APITokenActor is the actor of what the Workspace's API token does: the token itself, which is
// also its credential.
func APITokenActor(token ActorToken) Actor {
	id := strconv.FormatInt(token.ID, 10)
	return Actor{Kind: ActorAPIToken, ID: id, Name: token.Name, Credential: Credential{
		Kind: CredentialAPIToken, TokenID: id, TokenName: token.Name,
	}}
}

// OrganizationTokenActor is the actor of what an Organization token does (ADR 0412): the token
// itself, which is also its credential.
func OrganizationTokenActor(token ActorToken) Actor {
	id := strconv.FormatInt(token.ID, 10)
	return Actor{Kind: ActorOrganizationToken, ID: id, Name: token.Name, Credential: Credential{
		Kind: CredentialOrganizationToken, TokenID: id, TokenName: token.Name,
	}}
}

// Actions recorded through the explicit seam (ADR 0022): raw-client packages and
// actions that are not a row write. A test drives every one of them and compares with
// ExplicitAuditActions, so adding an explicit path means listing it here.
const (
	// ActionAPITokenBootstrap: the Instance's bootstrap token minted its one API token (ADR 0373); the
	// actor is the system and the diff names the scopes.
	ActionAPITokenBootstrap = "api_token.bootstrap"
	// ActionBroadcastUpdate: an edit of only a draft's content, which lives in the unaudited rows of its Variants (ADR 0152).
	ActionBroadcastUpdate       = "broadcast.update"
	ActionConnectionConfigure   = "connection.configure"
	ActionConnectionSetupFailed = "connection.setup_failed"
	// ActionAdAudienceEnable and the three after it are a Member's operations on an Ad audience (ADR 0402).
	ActionAdAudienceEnable                           = "ad_audience.enable"
	ActionAdAudienceTakeVersion                      = "ad_audience.take_version"
	ActionAdAudienceTurnOff                          = "ad_audience.turn_off"
	ActionAdAudienceLeave                            = "ad_audience.leave"
	ActionConnectionBusinessEventDeliveryRetry       = "connection.business_event_delivery_retry"
	ActionConnectionBusinessEventDeliveryDiscard     = "connection.business_event_delivery_discard"
	ActionConnectionBusinessEventDeliveryAcknowledge = "connection.business_event_delivery_acknowledge"
	ActionMembershipUpdate                           = "membership.update"
	// ActionMembershipDeactivate: an Owner or Admin deactivated a member, who lost access until a Reactivation (ADR 0318).
	ActionMembershipDeactivate = "membership.deactivate"
	// ActionMembershipReactivate: an Owner or Admin gave a Deactivated member their access back (ADR 0318).
	ActionMembershipReactivate = "membership.reactivate"
	// ActionMembershipTakeOwnership: an Organization Owner made themself an Owner of the Workspace
	// (ADR 0411), whatever their Membership there was before.
	ActionMembershipTakeOwnership = "membership.take_ownership"
	// ActionMembershipDelete: a Membership was deleted: for good by an Owner or Admin, or by the User leaving (ADR 0050, ADR 0318).
	ActionMembershipDelete = "membership.delete"
	// ActionMembershipDomainJoin: a User became a member because they proved an address on a Join domain (ADR 0051); the
	// actor is the system and the diff names the domain.
	ActionMembershipDomainJoin = "membership.domain_join"
	// ActionMembershipLinkJoin: a User became a member by following the Workspace's Join link (ADR 0317); the actor is
	// the joiner and the diff names the link's creator.
	ActionMembershipLinkJoin = "membership.link_join"
	// ActionJoinLinkCreate: the Workspace's Join link was made, or replaced by a new one (ADR 0317).
	ActionJoinLinkCreate = "join_link.create"
	// ActionJoinLinkRevoke: the Workspace's Join link was revoked, so nobody joins by it any more (ADR 0317).
	ActionJoinLinkRevoke   = "join_link.revoke"
	ActionInvitationCreate = "invitation.create"
	ActionInvitationAccept = "invitation.accept"
	ActionInvitationRevoke = "invitation.revoke"
	// ActionUserLogin: a successful sign-in; its diff names the method: "password" or a Sign-in provider (ADR 0048).
	ActionUserLogin = "user.login"
	// ActionUserIdentityLink: a Sign-in provider account was linked to, or unlinked from, the User (ADR 0048); the
	// diff names the provider and never the subject.
	ActionUserIdentityLink   = "user.identity_link"
	ActionUserIdentityUnlink = "user.identity_unlink"
	// ActionUserEmailVerify: the User proved its email by the emailed link and set its password (ADR 0030).
	ActionUserEmailVerify    = "user.email_verify"
	ActionUserPasswordChange = "user.password_change"
	// ActionUserSignOutEverywhere: "Sign out everywhere", every session of the User ends (ADR 0020).
	ActionUserSignOutEverywhere = "user.sign_out_everywhere"
	// ActionUserSecondFactorEnroll starts the Second factor group (ADR 0020).
	ActionUserSecondFactorEnroll       = "user.second_factor_enroll"
	ActionUserSecondFactorDisable      = "user.second_factor_disable"
	ActionUserSecondFactorReset        = "user.second_factor_reset"
	ActionUserRecoveryCodesRegenerate  = "user.recovery_codes_regenerate"
	ActionUserRecoveryCodeUse          = "user.recovery_code_use"
	ActionWorkspaceCreate              = "workspace.create"
	ActionWorkspaceUpdate              = "workspace.update"
	ActionWorkspaceMarketingEmailArmed = "workspace.marketing_email_armed"
	ActionWorkspaceDelete              = "workspace.delete"
	ActionWorkspaceRestore             = "workspace.restore"
	ActionWorkspaceSuspend             = "workspace.suspend"
	ActionWorkspaceUnsuspend           = "workspace.unsuspend"
	ActionWorkspaceAbuseExempt         = "workspace.abuse_exempt"
	ActionWorkspaceAbuseUnexempt       = "workspace.abuse_unexempt"
	// ActionWorkspaceSendCapChange: a Staff member set, changed or cleared the Send cap (ADR 0067).
	ActionWorkspaceSendCapChange = "workspace.send_cap_change"
	// ActionWorkspaceSendingRulesChange: an Owner or Admin replaced the Frequency caps and the
	// Sending windows (ADR 0134, ADR 0137); the diff names each list that changed.
	ActionWorkspaceSendingRulesChange = "workspace.sending_rules_change"
	// ActionWorkspaceControlGroupChange: an Owner or Admin turned the Control group on or off,
	// changed its share or reset it (ADR 0163); the diff names what changed.
	ActionWorkspaceControlGroupChange = "workspace.control_group_change"
	ActionContactImport               = "contact.import"
	ActionSegmentErasure              = "segment.erasure"
	// ActionContactErasure: an erasure of the Contacts selected in the Contacts list ended (ADR 0283).
	ActionContactErasure = "contact.erasure"
	// ActionContactExport: a Member took Contacts out: one Contact's Data export (ADR 0021), or a
	// Segment's or every Contact as CSV (ADR 0138), recorded as the stream starts.
	ActionContactExport = "contact.export"
	// ActionUnsubscribeLift: the customer's server lifted an opt-out an API token had recorded (ADR 0270): the
	// target is the opt-out lifted, and the diff names its Channel and Sending source, never its address.
	ActionUnsubscribeLift = "unsubscribe.lift"
	ActionAuditLogExport  = "audit_log.export"
	// ActionWebhookEndpointTest: a sample event was sent to a Webhook endpoint (ADR 0039): no row changes.
	ActionWebhookEndpointTest = "webhook_endpoint.test"
)

// ExplicitAuditActions lists every action emitted by an explicit RecordAuditIn call.
var ExplicitAuditActions = []string{
	ActionAdAudienceEnable,
	ActionAdAudienceTakeVersion,
	ActionAdAudienceTurnOff,
	ActionAdAudienceLeave,
	ActionAPITokenBootstrap,
	ActionConnectionConfigure,
	ActionConnectionSetupFailed,
	ActionConnectionBusinessEventDeliveryRetry,
	ActionConnectionBusinessEventDeliveryDiscard,
	ActionConnectionBusinessEventDeliveryAcknowledge,
	ActionMembershipUpdate,
	ActionMembershipDeactivate,
	ActionMembershipReactivate,
	ActionMembershipTakeOwnership,
	ActionMembershipDelete,
	ActionMembershipDomainJoin,
	ActionMembershipLinkJoin,
	ActionJoinLinkCreate,
	ActionJoinLinkRevoke,
	ActionInvitationCreate,
	ActionInvitationAccept,
	ActionInvitationRevoke,
	ActionUserLogin,
	ActionUserIdentityLink,
	ActionUserIdentityUnlink,
	ActionUserEmailVerify,
	ActionUserPasswordChange,
	ActionUserSignOutEverywhere,
	ActionUserSecondFactorEnroll,
	ActionUserSecondFactorDisable,
	ActionUserSecondFactorReset,
	ActionUserRecoveryCodesRegenerate,
	ActionUserRecoveryCodeUse,
	ActionWorkspaceCreate,
	ActionWorkspaceUpdate,
	ActionWorkspaceMarketingEmailArmed,
	ActionWorkspaceDelete,
	ActionWorkspaceRestore,
	ActionWorkspaceSuspend,
	ActionWorkspaceUnsuspend,
	ActionWorkspaceAbuseExempt,
	ActionWorkspaceAbuseUnexempt,
	ActionWorkspaceSendCapChange,
	ActionWorkspaceSendingRulesChange,
	ActionWorkspaceControlGroupChange,
	ActionContactImport,
	ActionSegmentErasure,
	ActionContactErasure,
	ActionContactExport,
	ActionUnsubscribeLift,
	ActionAuditLogExport,
	ActionWebhookEndpointTest,
}

// The keys of one field's entry in an AuditEntry's Diff, the shape the scoped client's own
// diffs have (ent/template/scoped_audit.tmpl).
const (
	// DiffFrom is the value before the change; absent when the field was not set.
	DiffFrom = "from"
	// DiffTo is the value after the change; absent when the field was removed.
	DiffTo = "to"
)

// Change is the Diff entry of a field that went from one value to another.
func Change(from, to any) map[string]any {
	return map[string]any{DiffFrom: from, DiffTo: to}
}

// Became is the Diff entry of a field that was set where there was no value before.
func Became(to any) map[string]any {
	return map[string]any{DiffTo: to}
}

// DiffAfter reads what an Audit entry's Diff says field became, as a T: false when the Diff names
// none (the field was cleared, or is absent, such as a creator whose User is gone) or holds another
// type. A Diff read back from the queue holds JSON numbers, which an int64 T takes.
func DiffAfter[T any](diff map[string]any, field string) (T, bool) {
	var zero T
	change, _ := diff[field].(map[string]any)
	to := change[DiffTo]
	if v, ok := to.(T); ok {
		return v, true
	}
	switch v := to.(type) {
	case *T:
		if v == nil {
			return zero, false
		}
		return *v, true
	case float64:
		n, ok := any(int64(v)).(T)
		return n, ok
	case json.Number:
		i, err := v.Int64()
		n, ok := any(i).(T)
		return n, err == nil && ok
	}
	return zero, false
}

// ChangeOf is the Diff entry of an optional field that went from `from` to `to`, where nil is no
// value: the "from" is absent when there was none, the "to" when it was cleared. changed is false
// when both are the same value (or both are none), so the caller writes and records nothing.
func ChangeOf[T comparable](from, to *T) (entry map[string]any, changed bool) {
	if optional.Equal(from, to) {
		return nil, false
	}
	entry = map[string]any{}
	if from != nil {
		entry[DiffFrom] = *from
	}
	if to != nil {
		entry[DiffTo] = *to
	}
	return entry, true
}

// AuditEntry is emitted in the transaction of the change it records; the envelope id
// is the dedupe key, so at-least-once redelivery writes one row. It is not Projected: an
// administrative change, not a data-plane fact, so it has no Event row, the automations skip it
// and a Webhook endpoint receives it only when it names `audit.entry`.
type AuditEntry struct {
	WorkspaceID int64  `json:"workspaceId"`
	Actor       Actor  `json:"actor"`
	Action      string `json:"action"` // <entity>.<verb>
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId,omitempty"`
	// TargetName is the target's display name when the entry is written. A person is named by the
	// name they gave, never by an address (ADR 0050): an Invitation, whose only name is its address,
	// has none, and a User or Membership has the User's name.
	TargetName string         `json:"targetName,omitempty"`
	Diff       map[string]any `json:"diff,omitempty"`
	RequestID  string         `json:"requestId,omitempty"`
	IP         string         `json:"ip,omitempty"`
	UserAgent  string         `json:"userAgent,omitempty"`
}

// WorkspaceAudit is the Audit entry of an action on a Workspace itself: the Workspace is
// its own target.
func WorkspaceAudit(ws *ent.Workspace, actor Actor, action string, diff map[string]any) *AuditEntry {
	return &AuditEntry{
		WorkspaceID: ws.ID,
		Actor:       actor,
		Action:      action,
		TargetType:  workspace.Label,
		TargetID:    strconv.FormatInt(ws.ID, 10),
		TargetName:  ws.Name,
		Diff:        diff,
	}
}

func (*AuditEntry) EventName() string  { return NameAuditEntry }
func (*AuditEntry) EventVersion() int  { return 1 }
func (e *AuditEntry) Workspace() int64 { return e.WorkspaceID }

// WebhookOptIn marks the entry as an event an endpoint receives only when its filter names it.
func (*AuditEntry) WebhookOptIn() {}

// recordAudit is RecordAuditIn on the publisher's transaction, which the scoped client's audited
// writes reach too (PublishAudit).
func (p *txPublisher) recordAudit(ctx context.Context, entry *AuditEntry) error {
	if entry.Actor.Kind == "" || entry.Actor.Kind == ActorIngest {
		return nil
	}
	entry.RequestID, _ = logging.RequestIDFromContext(ctx)
	entry.IP = clientip.FromContext(ctx)
	entry.UserAgent = clientip.UserAgentFromContext(ctx)
	return p.Publish(ctx, entry)
}

// AuditFilter narrows the Audit log. Every field is optional and they combine with AND;
// the zero value matches every entry. The site list and the CSV export take the same
// filter, so an export matches what the page shows.
type AuditFilter struct {
	// From is inclusive and To exclusive; a zero time is unbounded.
	From, To   time.Time
	ActorKind  string
	ActorID    string
	Action     string
	TargetType string
	TargetID   string
	IP         string
	RequestID  string
}
