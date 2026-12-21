// Package resources maps Enterprise Staff inputs and outputs to and from the business types.
package resources

import (
	"time"

	"github.com/go-faster/jx"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/ent"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupsurveyresponses"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupsurvey"
	"github.com/getsphericon/sphericon/internal/vocabulary/suspensionactor"
)

// StaffConverter maps ent rows and the console's read models to the Enterprise Staff API
// resources.
//
// goverter:converter
// goverter:useEmptyOnNil:slice
// goverter:annotate:unmapped
// goverter:name StaffConverterImpl
// goverter:output:file ./staff_converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend StaffeeEntityID
// goverter:extend StaffeeEntityKey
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
	// goverter:map Entries Items
	// goverter:map Next NextCursor | omitEmpty
	AuditEntryList(source auditlog.Page) *staffeeapi.StaffAuditEntryList
	// goverter:context staffMemberID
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
	AuditEntriesToResources(source []auditlog.View) []staffeeapi.StaffAuditEntryResource

	// One User's Sign-up survey answers. The enums share the contract's values.
	// goverter:map CreatedAt AnsweredAt
	SignupSurveyResponseToResource(source *ent.SignupSurveyResponse) staffeeapi.StaffSignupSurveyResponseResource
	// The answers counted per question: each question's tally is its choices and its `other`
	// texts, two lists in the contract. A choice is the stored value, which the contract shares.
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

func omitEmpty(s string) staffeeapi.NilString { return convert.NilNonZero[staffeeapi.NilString](s) }

func nilTimestamp(t *time.Time) staffeeapi.NilTimestamp {
	return staffeeapi.NewNilTimestampFromPtr((*staffeeapi.Timestamp)(t))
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

func staffAuditDiff(d map[string]jx.Raw) staffeeapi.NilJSONObject {
	return convert.NilObject[staffeeapi.NilJSONObject](staffeeapi.JSONObject(d))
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
func StaffeeEntityID(key int64) staffeeapi.EntityID { return convert.ID[staffeeapi.EntityID](key) }

func StaffeeEntityKey(id staffeeapi.EntityID) int64 { return convert.Key(id) }

// WorkspaceChange is whether a Staff action changed the Workspace.
type WorkspaceChange struct{ Changed bool }
