// Package resources holds goverter-generated mappers from ent rows and the platform read models
// to the Enterprise Staff API (gen/staffee) and service API (gen/service) resources, plus the custom
// conversions goverter cannot infer on its own. The implementations live in
// staff_converter_gen.go and service_converter_gen.go; ee/api/staff instantiates them.
package resources

import (
	"time"

	"github.com/go-faster/jx"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/usages"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupsurvey"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
)

// PeriodLayout is how a Usage period is written on the wire: the calendar month, YYYY-MM.
const PeriodLayout = "2006-01"

// StaffConverter maps ent rows and the console's read models to the Enterprise Staff API
// resources.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name StaffConverterImpl
// goverter:output:file ./staff_converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend StaffeeEntityID
// goverter:extend StaffeeEntityKey
// goverter:extend ServiceEntityID
// goverter:extend ServiceEntityKey
// goverter:extend staffTimestamp
// goverter:extend github.com/getsphericon/sphericon/gen/staffee:NewNilStringFromPtr
// goverter:extend nilTimestamp
// goverter:extend omitEmpty
// goverter:extend staffAuditDiff
// goverter:extend staffAuditCredential
// goverter:extend github.com/getsphericon/sphericon/gen/staffee:NewNilFloat64FromPtr
// goverter:extend count
// goverter:extend nilSource
type StaffConverter interface {
	// The console's view of a Workspace: metadata and suspension state only. The Staff
	// member sees the real actor id, which a customer never does.
	// goverter:autoMap Workspace
	// goverter:map Workspace.AbuseExempt Exempt
	// goverter:map Workspace Warned | abuseWarned
	// goverter:map Workspace Suspension | workspaceSuspension
	WorkspaceToResource(source workspaceoversight.WorkspaceListing) staffeeapi.StaffWorkspaceResource

	// The detail page is the metadata of WorkspaceToResource plus figures read through other
	// modules (the active holds, the abuse state, the deliverability counts), all of the
	// module's view. The Staff member reading is the context: it marks the Holds they set.
	// goverter:context staffMemberID
	// goverter:autoMap Workspace
	// goverter:map Workspace.AbuseExempt Exempt
	// goverter:map Workspace Warned | abuseWarned
	// goverter:map Workspace Suspension | workspaceSuspension
	// goverter:map . Abuse
	// The Send cap is present only on an Instance that has Send caps.
	// goverter:map . SendCap | optSendCap
	WorkspaceDetailToResource(source workspaceoversight.WorkspaceDetail, staffMemberID int64) staffeeapi.StaffWorkspaceDetailResource

	// goverter:map Workspace.SendCap PerDay | nilMaxPerDay
	// goverter:map SentLast24h SentLast24h | sentCount
	SendCapToResource(source workspaceoversight.WorkspaceDetail) staffeeapi.StaffSendCap

	// A Hold the reading Staff member set is marked; any other leaves the mark absent.
	// goverter:context staffMemberID
	// goverter:map . SetByCurrentStaff | setByCurrentStaff
	HoldToResource(source *ent.Hold, staffMemberID int64) staffeeapi.StaffHold
	WorkspaceChangeToResult(source WorkspaceChange) staffeeapi.StaffWorkspaceChange
	// A page of one Workspace's Audit log: its cursor is null on the last page.
	// goverter:useEmptyOnNil:slice
	// goverter:map Entries Items
	// goverter:map Next NextCursor | omitEmpty
	AuditEntryList(source auditlog.Page) *staffeeapi.StaffAuditEntryList
	// goverter:context staffMemberID
	// goverter:useEmptyOnNil:slice
	HoldsToResources(source []*ent.Hold, staffMemberID int64) []staffeeapi.StaffHold

	// The detected breach, if any, is the warning.
	// goverter:autoMap Workspace
	// goverter:map Workspace.AbuseExempt Exempt
	// goverter:map Workspace WarningNotifiedAt | abuseWarningNotifiedAt
	// goverter:map Workspace FreezeNotifiedAt | abuseFreezeNotifiedAt
	// goverter:map Warning Warning | abuseWarning
	AbuseToResource(source workspaceoversight.WorkspaceDetail) staffeeapi.StaffAbuse
	// goverter:map . Rate | warningRate
	// goverter:map Numerator Count | narrowCount
	// goverter:map Denominator Total | narrowCount
	WarningToResource(source reputation.Warning) staffeeapi.AbuseWarning

	// goverter:map Complaint ComplaintRate
	// goverter:map Bounce BounceRate
	DomainRatesToResource(source abusedetector.DomainRates) staffeeapi.StaffDomainRates
	RateToResource(source reputation.Rate) staffeeapi.StaffRate
	// goverter:map Window WindowHours | windowHours
	DeliverabilityToResource(source abusedetector.Deliverability) staffeeapi.StaffDeliverability

	// goverter:map . Actor
	// goverter:map . Target
	AuditEntryToResource(source auditlog.View) staffeeapi.StaffAuditEntryResource
	// An entry's actor and target are columns of the entry, nested in the contract.
	// goverter:map ActorKind Kind
	// goverter:map ActorID ID
	// goverter:map ActorName Name
	AuditActorToResource(source auditlog.View) staffeeapi.StaffAuditActor
	AuditCredentialToResource(source auditlog.Credential) staffeeapi.AuditCredential
	// goverter:map TargetType Type
	// goverter:map TargetID ID
	// goverter:map TargetName Name
	AuditTargetToResource(source auditlog.View) staffeeapi.AuditTarget
	// goverter:useEmptyOnNil:slice
	AuditEntriesToResources(source []auditlog.View) []staffeeapi.StaffAuditEntryResource

	// One User's Sign-up survey answers. The enums share the contract's values.
	// goverter:map UserID UserId
	// goverter:map CreatedAt AnsweredAt
	SignupSurveyResponseToResource(source *ent.SignupSurveyResponse) staffeeapi.StaffSignupSurveyResponseResource
	// The answers counted per question: each question's tally is its choices and its `other`
	// texts, two lists in the contract. A choice is the stored value, which the contract shares.
	// goverter:useEmptyOnNil:slice
	// goverter:map Role.Choices Role
	// goverter:map Role.Others RoleOtherTexts
	// goverter:map CompanySize.Choices CompanySize
	// goverter:map CompanySize.Others CompanySizeOtherTexts
	// goverter:map MainGoal.Choices MainGoal
	// goverter:map MainGoal.Others MainGoalOtherTexts
	// goverter:map HeardFrom.Choices HeardFrom
	// goverter:map HeardFrom.Others HeardFromOtherTexts
	SignupSurveyCountsToResource(source signupsurveyresponses.Counts) staffeeapi.StaffSignupSurveyCounts

	// Pages: a list response is the module's pagination.Page mapped whole.
	// goverter:useEmptyOnNil:slice
	WorkspacesListPage(source pagination.Page[workspaceoversight.WorkspaceListing]) *staffeeapi.StaffWorkspacesListOK

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	AbuseMetricToResource(source reputation.Metric) staffeeapi.AbuseMetric
	// The reason's kind is worded in the console's camel case.
	// goverter:enum:map ReasonBounceHeld StaffWorkspaceReasonKindBounceHeld
	// goverter:enum:map ReasonSenderRejections StaffWorkspaceReasonKindSenderRejections
	// goverter:enum:map ReasonVolumeJump StaffWorkspaceReasonKindVolumeJump
	StaffReasonKindToResource(source workspaceoversight.ReasonKind) staffeeapi.StaffWorkspaceReasonKind
	StaffReasonToResource(source workspaceoversight.Reason) staffeeapi.StaffWorkspaceReason
	// goverter:enum:transform value
	SignupCompanySizeToResource(source signupsurvey.CompanySize) staffeeapi.SignupCompanySize
	// goverter:enum:transform value
	SignupGoalToResource(source signupsurvey.MainGoal) staffeeapi.SignupGoal
	// goverter:enum:transform value
	SignupRoleToResource(source signupsurvey.Role) staffeeapi.SignupRole
	// goverter:enum:transform value
	SignupSourceToResource(source signupsurvey.HeardFrom) staffeeapi.SignupSource
	// goverter:enum:transform value
	SuspensionActorKindToResource(source suspensionactor.Kind) staffeeapi.StaffSuspensionActorKind
}

// ServiceConverter maps ent rows and the usage figures to the service API resources.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name ServiceConverterImpl
// goverter:output:file ./service_converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend StaffeeEntityID
// goverter:extend StaffeeEntityKey
// goverter:extend ServiceEntityID
// goverter:extend ServiceEntityKey
// goverter:extend serviceTimestamp
// goverter:extend github.com/getsphericon/sphericon/gen/service:NewNilStringFromPtr
// goverter:extend serviceNilTimestamp
// goverter:extend serviceOptString
// goverter:extend serviceOptEmail
// goverter:extend serviceOptAddress
// goverter:extend serviceOptTimestamp
// goverter:extend serviceNilTimestampAt
// goverter:extend userFeedItem
// goverter:extend count
type ServiceConverter interface {
	// The calling credential as it sees itself.
	// goverter:useEmptyOnNil:slice
	IdentityToResource(source *ent.ServiceCredential) serviceapi.ServiceIdentityResource

	HoldToResource(source *ent.Hold) serviceapi.HoldResource
	HoldSetToResult(source holds.Change) serviceapi.HoldSetResult
	HoldClearToResult(source holds.Change) serviceapi.HoldClearResult
	// goverter:useEmptyOnNil:slice
	HoldsToResources(source []*ent.Hold) []serviceapi.HoldResource
	// goverter:useEmptyOnNil:slice
	HoldsListPage(source pagination.Page[*ent.Hold]) *serviceapi.HoldList

	// A Workspace of the feed with all of its owners.
	// goverter:autoMap Workspace
	WorkspaceToResource(source workspaceoversight.FeedEntry) serviceapi.ServiceWorkspaceResource
	// goverter:map ID UserId
	OwnerToResource(source *ent.User) serviceapi.ServiceWorkspaceOwner
	// goverter:useEmptyOnNil:slice
	OwnersToResources(source []*ent.User) []serviceapi.ServiceWorkspaceOwner

	// goverter:autoMap User
	// goverter:map Mailing.Accepted MailingsConsent
	// goverter:map Mailing MailingsConsentChangedAt | mailingDecidedAt
	// goverter:map . DeletedAt | notDeleted
	UserToResource(source feedUser) serviceapi.ServiceUserResource
	// A tombstone carries the deleted User's id and when they were deleted, nothing else.
	// goverter:map UserID ID
	// goverter:map CreatedAt DeletedAt
	// goverter:map . Name | tombstoneName
	// goverter:map . Email | tombstoneEmail
	// goverter:map . EmailVerifiedAt | tombstoneNull
	// goverter:map . CreatedAt | tombstoneCreatedAt
	// goverter:map . MailingsConsent | tombstoneConsent
	// goverter:map . MailingsConsentChangedAt | tombstoneNull
	TombstoneToResource(source *ent.UserTombstone) serviceapi.ServiceUserResource

	// goverter:map CreatedAt ChangedAt
	// goverter:map WorkspaceID WorkspaceId
	TrackingHostChangeToResource(source *ent.TrackingHostChange) serviceapi.ServiceTrackingHostChange

	UsageFigureToResource(source usages.Figure) serviceapi.UsageFigure
	// goverter:map WorkspaceID WorkspaceId
	// goverter:map Period Period | periodString
	UsageToResource(source usages.WorkspaceUsage) serviceapi.WorkspaceUsageResource

	// Pages: a list response is the module's pagination.Page mapped whole. Items the handler
	// maps itself (an extra per item) arrive as a page of resources (Page.Map).
	// goverter:useEmptyOnNil:slice
	// goverter:skipCopySameType
	UsageListPage(source pagination.Page[serviceapi.WorkspaceUsageResource]) *serviceapi.ServiceUsageListOK
	// A feed is the module's pagination.CursorPage mapped whole, each item with what its entry
	// carries (the owners, the mailings consent).
	// goverter:useEmptyOnNil:slice
	WorkspaceFeedPage(source pagination.CursorPage[workspaceoversight.FeedEntry]) *serviceapi.ServiceWorkspaceFeedPage
	// goverter:useEmptyOnNil:slice
	UserFeedPage(source pagination.CursorPage[workspaceoversight.UserFeedEntry]) *serviceapi.ServiceUserFeedPage
	// goverter:useEmptyOnNil:slice
	// goverter:skipCopySameType
	TrackingHostFeedPage(source pagination.CursorPage[serviceapi.ServiceTrackingHostChange]) *serviceapi.ServiceTrackingHostFeedPage

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	TrackingHostStateToResource(source trackinghost.ChangeState) serviceapi.ServiceTrackingHostState
	// goverter:enum:transform value
	UsageMetricToResource(source usages.Metric) serviceapi.UsageMetric
}

// setByCurrentStaff marks a Hold the reading Staff member set; any other leaves the mark absent.
//
// goverter:context staffMemberID
func setByCurrentStaff(h *ent.Hold, staffMemberID int64) staffeeapi.OptBool {
	if h.StaffMemberID != nil && *h.StaffMemberID == staffMemberID {
		return staffeeapi.NewOptBool(true)
	}
	return staffeeapi.OptBool{}
}

// optSendCap is the Workspace's Send cap with its sends over the last 24 hours; absent on an
// Instance without Send caps, where the module reads no sends.
func optSendCap(c StaffConverter, d workspaceoversight.WorkspaceDetail) staffeeapi.OptStaffSendCap {
	if d.SentLast24h == nil {
		return staffeeapi.OptStaffSendCap{}
	}
	return staffeeapi.NewOptStaffSendCap(c.SendCapToResource(d))
}

func sentCount(n *int) int32 {
	if n == nil {
		return 0
	}
	return narrow.Int32(*n)
}

// abuseWarning is the core's deliverability warning now: null when the Workspace is under none.
func abuseWarning(c StaffConverter, w *reputation.Warning) staffeeapi.NilAbuseWarning {
	if w == nil {
		return staffeeapi.NilAbuseWarning{Null: true}
	}
	return staffeeapi.NewNilAbuseWarning(c.WarningToResource(*w))
}

func staffTimestamp(t time.Time) staffeeapi.Timestamp { return staffeeapi.Timestamp(t) }

func serviceTimestamp(t time.Time) serviceapi.Timestamp { return serviceapi.Timestamp(t) }

func omitEmpty(s string) staffeeapi.NilString { return convert.NilNonZero[staffeeapi.NilString](s) }

func nilTimestamp(t *time.Time) staffeeapi.NilTimestamp {
	return staffeeapi.NewNilTimestampFromPtr((*staffeeapi.Timestamp)(t))
}

func serviceNilTimestamp(t *time.Time) serviceapi.NilTimestamp {
	return serviceapi.NewNilTimestampFromPtr((*serviceapi.Timestamp)(t))
}

// feedUser is a feed entry of a User who exists, with the consent to the operator's mailings the
// entry carries. It is its own type so the one that maps a whole entry (userFeedItem) is not
// the method that maps it.
type feedUser struct {
	User    *ent.User
	Mailing *consentrecords.Mailing
}

// userFeedItem is a feed entry as a resource: a tombstone, or the User with the mailings consent
// the entry carries.
func userFeedItem(c ServiceConverter, e workspaceoversight.UserFeedEntry) serviceapi.ServiceUserResource {
	if e.Tombstone != nil {
		return c.TombstoneToResource(e.Tombstone)
	}
	return c.UserToResource(feedUser{User: e.User, Mailing: e.Mailing})
}

// mailingDecidedAt is when the User last decided on the operator's mailings; null when they
// never did.
func mailingDecidedAt(m *consentrecords.Mailing) serviceapi.NilTimestamp {
	if m == nil {
		return serviceapi.NilTimestamp{Null: true}
	}
	return serviceapi.NewNilTimestamp(serviceapi.Timestamp(m.DecidedAt))
}

// notDeleted is the deletion time of a User who exists: null.
func notDeleted(feedUser) serviceapi.NilTimestamp {
	return serviceapi.NilTimestamp{Null: true}
}

// A tombstone carries no profile: its name, email and creation time are absent, its
// verification and consent times null and its consent false.
func tombstoneName(*ent.UserTombstone) serviceapi.OptString { return serviceapi.OptString{} }
func tombstoneEmail(*ent.UserTombstone) serviceapi.OptEmailAddress {
	return serviceapi.OptEmailAddress{}
}
func tombstoneCreatedAt(*ent.UserTombstone) serviceapi.OptTimestamp { return serviceapi.OptTimestamp{} }
func tombstoneConsent(*ent.UserTombstone) bool                      { return false }
func tombstoneNull(*ent.UserTombstone) serviceapi.NilTimestamp {
	return serviceapi.NilTimestamp{Null: true}
}

func serviceOptString(v string) serviceapi.OptString { return serviceapi.NewOptString(v) }

func serviceOptAddress(a emailaddress.Address) serviceapi.OptEmailAddress {
	return serviceOptEmail(a.String())
}

func serviceOptEmail(v string) serviceapi.OptEmailAddress {
	return serviceapi.NewOptEmailAddress(serviceapi.EmailAddress(v))
}

func serviceOptTimestamp(t time.Time) serviceapi.OptTimestamp {
	return serviceapi.NewOptTimestamp(serviceapi.Timestamp(t))
}

func serviceNilTimestampAt(t time.Time) serviceapi.NilTimestamp {
	return serviceapi.NewNilTimestamp(serviceapi.Timestamp(t))
}

// abuseWarned reports whether the Workspace's owners were warned of the current breach: its
// standing, read with it (workspaces.StandingOf).
func abuseWarned(w *ent.Workspace) bool {
	return workspaces.StandingOf(w).AbuseWarningNotifiedAt != nil
}

// abuseWarningNotifiedAt is when the Workspace's owners were warned of the current breach.
func abuseWarningNotifiedAt(w *ent.Workspace) staffeeapi.NilTimestamp {
	return nilTimestamp(workspaces.StandingOf(w).AbuseWarningNotifiedAt)
}

// abuseFreezeNotifiedAt is when the Workspace's owners were told of its freeze.
func abuseFreezeNotifiedAt(w *ent.Workspace) staffeeapi.NilTimestamp {
	return nilTimestamp(workspaces.StandingOf(w).AbuseFreezeNotifiedAt)
}

func warningRate(w reputation.Warning) float64 { return w.Rate() }

func narrowCount(n int) int32 { return narrow.Int32(n) }

func periodString(t time.Time) string { return t.Format(PeriodLayout) }

// workspaceSuspension is the Workspace's suspension and who set it; absent unless it is suspended.
func workspaceSuspension(c StaffConverter, w *ent.Workspace) staffeeapi.NilStaffSuspension {
	if w.SuspendedAt == nil {
		return staffeeapi.NilStaffSuspension{Null: true}
	}
	// Only a StaffMember's suspension names its actor: the system's and the CLI's carry a null id.
	actor := staffeeapi.StaffSuspensionActor{ID: staffeeapi.NilString{Null: true}}
	if w.SuspendedByKind != nil {
		actor.Kind = c.SuspensionActorKindToResource(*w.SuspendedByKind)
	}
	if w.SuspendedByKind != nil && *w.SuspendedByKind == suspensionactor.Staff && w.SuspendedByID != nil {
		actor.ID = staffeeapi.NewNilString(*w.SuspendedByID)
	}
	return staffeeapi.NewNilStaffSuspension(staffeeapi.StaffSuspension{
		At:     staffeeapi.Timestamp(*w.SuspendedAt),
		Actor:  actor,
		Reason: staffeeapi.NewNilStringFromPtr(w.SuspensionReason),
	})
}

func staffAuditDiff(d map[string]jx.Raw) staffeeapi.NilJsonObject {
	return convert.NilObject[staffeeapi.NilJsonObject](staffeeapi.JsonObject(d))
}

// nilMaxPerDay renders a Send cap: null when the Workspace has none.
func nilMaxPerDay(v *int) staffeeapi.NilMaxPerDay {
	return convert.NilVia[staffeeapi.NilMaxPerDay](v, func(n int) staffeeapi.MaxPerDay { return staffeeapi.MaxPerDay(narrow.Int32(n)) })
}

// count narrows a count to the contract's int32.
func count(n int) int32 { return narrow.Int32(n) }

func nilSource(c StaffConverter, v *signupsurvey.HeardFrom) staffeeapi.NilSignupSource {
	return convert.NilVia[staffeeapi.NilSignupSource](v, c.SignupSourceToResource)
}

func windowHours(d time.Duration) int32 { return narrow.Int32(d / time.Hour) }

// staffAuditCredential is an entry's credential, null when the entry stores none.
func staffAuditCredential(c StaffConverter, v *auditlog.Credential) staffeeapi.NilAuditCredential {
	return convert.NilVia[staffeeapi.NilAuditCredential](v, c.AuditCredentialToResource)
}

// StaffeeEntityID and StaffeeEntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func StaffeeEntityID(key int64) staffeeapi.EntityId { return convert.ID[staffeeapi.EntityId](key) }

func StaffeeEntityKey(id staffeeapi.EntityId) int64 { return convert.Key(id) }

// ServiceEntityID and ServiceEntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func ServiceEntityID(key int64) serviceapi.EntityId { return convert.ID[serviceapi.EntityId](key) }

func ServiceEntityKey(id serviceapi.EntityId) int64 { return convert.Key(id) }

// WorkspaceChange is whether a Staff action changed the Workspace.
type WorkspaceChange struct{ Changed bool }
