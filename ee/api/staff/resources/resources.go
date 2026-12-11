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
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupsurveyresponse"
	"github.com/getsphericon/sphericon/ent/trackinghostchange"
	"github.com/getsphericon/sphericon/ent/workspace"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/abusewarning"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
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
// goverter:extend staffAuditDiff
// goverter:extend staffAuditCredential
// goverter:extend github.com/getsphericon/sphericon/gen/staffee:NewNilFloat64FromPtr
// goverter:extend count
// goverter:extend nilSource
type StaffConverter interface {
	// The console's view of a Workspace: metadata and suspension state only. The Staff
	// member sees the real actor id, which a customer never does.
	// goverter:map AbuseExempt Exempt
	// goverter:map . Warned | abuseWarned
	// goverter:map . Suspension | workspaceSuspension
	WorkspaceToResource(source *ent.Workspace) staffeeapi.StaffWorkspaceResource

	// The detail page is the metadata of WorkspaceToResource plus figures read through other
	// modules (the active holds, the abuse state, the deliverability counts): the handler
	// attaches them, each through its own converter method.
	// goverter:map AbuseExempt Exempt
	// goverter:map . Warned | abuseWarned
	// goverter:map . Suspension | workspaceSuspension
	// The Send cap is attached through SendCapToResource only on an Instance that has Send caps.
	// goverter:ignore Holds
	// goverter:ignore Abuse
	// goverter:ignore Deliverability
	// goverter:ignore SendCap
	WorkspaceDetailToResource(source *ent.Workspace) staffeeapi.StaffWorkspaceDetailResource

	// goverter:map SendCap PerDay | nilMaxPerDay
	// The sends of the last 24 hours are read through the Workspace's scope (Module.SentLast24h),
	// which the mapper cannot see: the handler attaches them.
	// goverter:ignore SentLast24h
	SendCapToResource(source *ent.Workspace) staffeeapi.StaffSendCap

	// goverter:ignore SetByCurrentStaff
	HoldToResource(source *ent.Hold) staffeeapi.StaffHold
	// goverter:useEmptyOnNil:slice
	HoldsToResources(source []*ent.Hold) []staffeeapi.StaffHold

	// The detected breach, if any, is attached by the handler.
	// goverter:map AbuseExempt Exempt
	// goverter:map . WarningNotifiedAt | abuseWarningNotifiedAt
	// goverter:map . FreezeNotifiedAt | abuseFreezeNotifiedAt
	// goverter:ignore Warning
	AbuseToResource(source *ent.Workspace) staffeeapi.StaffAbuse
	// goverter:map . Rate | breachRate
	BreachToWarning(source abusedetector.Breach) staffeeapi.AbuseWarning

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
	WorkspacesListPage(source pagination.Page[*ent.Workspace]) *staffeeapi.StaffWorkspacesListOK

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	AbuseMetricToResource(source abusewarning.Metric) staffeeapi.AbuseMetric
	// goverter:enum:transform value
	SignupCompanySizeToResource(source signupsurveyresponse.CompanySize) staffeeapi.SignupCompanySize
	// goverter:enum:transform value
	SignupGoalToResource(source signupsurveyresponse.MainGoal) staffeeapi.SignupGoal
	// goverter:enum:transform value
	SignupRoleToResource(source signupsurveyresponse.Role) staffeeapi.SignupRole
	// goverter:enum:transform value
	SignupSourceToResource(source signupsurveyresponse.HeardFrom) staffeeapi.SignupSource
	// goverter:enum:transform value
	SuspensionActorKindToResource(source workspace.SuspendedByKind) staffeeapi.StaffSuspensionActorKind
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
// goverter:extend serviceOptTimestamp
// goverter:extend serviceNilTimestampAt
// goverter:extend count
type ServiceConverter interface {
	// The calling credential as it sees itself.
	// goverter:useEmptyOnNil:slice
	IdentityToResource(source *ent.ServiceCredential) serviceapi.ServiceIdentityResource

	HoldToResource(source *ent.Hold) serviceapi.HoldResource
	// goverter:useEmptyOnNil:slice
	HoldsToResources(source []*ent.Hold) []serviceapi.HoldResource

	// The owners are the feed entry's, which the mapper cannot see: the handler attaches them.
	// goverter:ignore Owners
	WorkspaceToResource(source *ent.Workspace) serviceapi.ServiceWorkspaceResource
	// goverter:map ID UserId
	OwnerToResource(source *ent.User) serviceapi.ServiceWorkspaceOwner
	// goverter:useEmptyOnNil:slice
	OwnersToResources(source []*ent.User) []serviceapi.ServiceWorkspaceOwner

	// The mailings consent is the feed entry's, which the mapper cannot see: the handler
	// attaches it.
	// goverter:ignore DeletedAt
	// goverter:ignore MailingsConsent
	// goverter:ignore MailingsConsentChangedAt
	UserToResource(source *ent.User) serviceapi.ServiceUserResource
	// A tombstone carries the deleted User's id and when they were deleted, nothing else.
	// goverter:map UserID ID
	// goverter:map CreatedAt DeletedAt
	// goverter:ignore Name
	// goverter:ignore Email
	// goverter:ignore EmailVerifiedAt
	// goverter:ignore CreatedAt
	// goverter:ignore MailingsConsent
	// goverter:ignore MailingsConsentChangedAt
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
	// A feed is the module's pagination.CursorPage mapped whole. Each feed item carries an extra
	// the mapper cannot see (the owners, the mailings consent, the Workspace's public id), so the
	// handler maps the items (CursorPage.Map) and the page arrives as resources.
	// goverter:useEmptyOnNil:slice
	// goverter:skipCopySameType
	WorkspaceFeedPage(source pagination.CursorPage[serviceapi.ServiceWorkspaceResource]) *serviceapi.ServiceWorkspaceFeedPage
	// goverter:useEmptyOnNil:slice
	// goverter:skipCopySameType
	UserFeedPage(source pagination.CursorPage[serviceapi.ServiceUserResource]) *serviceapi.ServiceUserFeedPage
	// goverter:useEmptyOnNil:slice
	// goverter:skipCopySameType
	TrackingHostFeedPage(source pagination.CursorPage[serviceapi.ServiceTrackingHostChange]) *serviceapi.ServiceTrackingHostFeedPage

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	TrackingHostStateToResource(source trackinghostchange.State) serviceapi.ServiceTrackingHostState
	// goverter:enum:transform value
	UsageMetricToResource(source usages.Metric) serviceapi.UsageMetric
}

func staffTimestamp(t time.Time) staffeeapi.Timestamp { return staffeeapi.Timestamp(t) }

func serviceTimestamp(t time.Time) serviceapi.Timestamp { return serviceapi.Timestamp(t) }

func nilTimestamp(t *time.Time) staffeeapi.NilTimestamp {
	return staffeeapi.NewNilTimestampFromPtr((*staffeeapi.Timestamp)(t))
}

func serviceNilTimestamp(t *time.Time) serviceapi.NilTimestamp {
	return serviceapi.NewNilTimestampFromPtr((*serviceapi.Timestamp)(t))
}

func serviceOptString(v string) serviceapi.OptString { return serviceapi.NewOptString(v) }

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

func breachRate(b abusedetector.Breach) float64 { return b.Rate() }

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
	if w.SuspendedByKind != nil && *w.SuspendedByKind == workspace.SuspendedByKindStaff && w.SuspendedByID != nil {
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

func nilSource(c StaffConverter, v *signupsurveyresponse.HeardFrom) staffeeapi.NilSignupSource {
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
