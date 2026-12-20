// Package resources holds the goverter-generated mapper from ent rows and core module values to
// the core Staff API (gen/staff) resources. The implementation (ConverterImpl) lives in
// converter_gen.go; internal/api/staff instantiates it.
package resources

import (
	"time"

	"github.com/riverqueue/river/rivertype"

	"github.com/getsphericon/sphericon/ent"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/totp"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffinvitationdelivery"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// Converter maps ent rows and module values to the core Staff API resources.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name ConverterImpl
// goverter:output:file ./converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend EntityID
// goverter:extend EntityKey
// goverter:extend timestamp
// goverter:extend optTimestamp
// goverter:extend position
// goverter:extend omitEmpty
// goverter:extend optVersion
// goverter:extend github.com/getsphericon/sphericon/gen/staff:NewOptStringFromPtr
// goverter:extend optLapse
// goverter:extend optLock
// goverter:extend optDefaultSendCap
// goverter:extend optStaffMember
// goverter:extend nilMaxPerDay
// goverter:extend instanceAuditDiff
// goverter:extend nilTimestamp
type Converter interface {
	// goverter:useEmptyOnNil:slice
	// goverter:map . NextCursor | jobNextCursor
	JobListPage(source pagination.CursorPage[*rivertype.JobRow]) *staffapi.StaffJobList
	JobToResource(source *rivertype.JobRow) staffapi.StaffJob
	// goverter:enum:transform value
	JobStateToResource(source rivertype.JobState) staffapi.StaffJobState
	// goverter:useEmptyOnNil:slice
	QueuesToResources(source []*rivertype.Queue) []staffapi.StaffJobQueue
	// goverter:useEmptyOnNil:slice
	QueuesListPage(source pagination.Page[*rivertype.Queue]) *staffapi.StaffJobQueueList
	// goverter:useEmptyOnNil:slice
	StaffMembersListPage(source pagination.Page[*ent.StaffMember]) *staffapi.StaffMemberList
	// goverter:useEmptyOnNil:slice
	StaffInvitationsListPage(source pagination.Page[*ent.StaffInvitation]) *staffapi.StaffInvitationList
	// goverter:useEmptyOnNil:slice
	ActivityWorkspacesListPage(source pagination.Page[*ent.Workspace]) *staffapi.StaffActivityWorkspaceList
	// goverter:useEmptyOnNil:slice
	SignupItemsListPage(source pagination.Page[signupitems.Item]) *staffapi.StaffSignupItemList
	// goverter:useEmptyOnNil:slice
	VersionsListPage(source pagination.Page[signupitems.Version]) *staffapi.StaffLegalDocumentVersionList
	// A page of the Instance audit log: its cursor is null on the last page.
	// goverter:useEmptyOnNil:slice
	// goverter:map Entries Items
	// goverter:map Next NextCursor | omitEmpty
	InstanceAuditEntryList(source instanceauditentries.Page) *staffapi.StaffInstanceAuditEntryList
	EmailFiguresToResource(source instancestates.EmailFigures) staffapi.StaffInstanceEmailFigures
	StaffMemberToResource(source *ent.StaffMember) staffapi.StaffResource
	// The caller's own view: the Staff member of the session and when the session last confirmed
	// its TOTP.
	// goverter:useEmptyOnNil:slice
	// goverter:autoMap Member
	// goverter:map . TotpConfirmedAt | sessionTOTPConfirmedAt
	StaffMemberToMeResource(source *staffmembers.AuthenticatedSession) staffapi.StaffMeResource
	// goverter:useEmptyOnNil:slice
	StaffMemberToAccessResource(source *ent.StaffMember) staffapi.StaffMemberResource
	// goverter:useEmptyOnNil:slice
	StaffMembersToResources(source []*ent.StaffMember) []staffapi.StaffMemberResource
	// goverter:enum:transform value
	StaffPermissionToResource(source staffpermission.Permission) staffapi.StaffPermission

	// goverter:useEmptyOnNil:slice
	StaffInvitationToResource(source *ent.StaffInvitation) staffapi.StaffInvitationResource
	// goverter:enum:transform value
	StaffInvitationDeliveryStateToResource(source staffinvitationdelivery.State) staffapi.StaffInvitationDeliveryState
	// goverter:useEmptyOnNil:slice
	StaffInvitationsToResources(source []*ent.StaffInvitation) []staffapi.StaffInvitationResource
	// goverter:map . Delivery | invitationDelivery
	IssuedInvitationToResource(source staffmembers.IssuedInvitation) staffapi.StaffInvitationIssued
	ActivationStartToResource(source staffmembers.ActivationStart) staffapi.StaffActivationStartResult
	TOTPKeyToEnrolment(source *totp.Key) staffapi.StaffEnrolment
	// The challenge of the second login step, and the key to enrol when the Staff member has none.
	// goverter:map Result.Challenge Challenge
	// goverter:map . Outcome | loginOutcome
	// goverter:map . ChallengeLifetimeSeconds | challengeLifetimeSeconds
	// goverter:map Enrolment | optEnrolment
	StaffLoginToResult(source staffmembers.PasswordStep) staffapi.StaffLoginResult
	// goverter:map Key Enrolment
	AuthenticatorReplacementToResource(source AuthenticatorReplacement) staffapi.StaffAuthenticatorReplacement
	// goverter:map . Response
	// goverter:map . CacheControl | noStore
	AuthenticatorReplacementHeaders(source AuthenticatorReplacement) staffapi.StaffAuthenticatorReplacementHeaders

	ActivityWorkspaceToResource(source *ent.Workspace) staffapi.StaffActivityWorkspace
	// The Workspace receiving new Instance activity, absent while none does.
	// goverter:map . Workspace | optActivityWorkspace
	ActivityDestinationToResource(source *ent.Workspace) staffapi.StaffActivityDestination
	// goverter:useEmptyOnNil:slice
	ActivityWorkspacesToResources(source []*ent.Workspace) []staffapi.StaffActivityWorkspace

	InstanceWriteOptionsToResource(source instancestates.WriteOptions) staffapi.StaffInstanceWriteOptions
	// goverter:useEmptyOnNil:slice
	InstanceStateToResource(source instancestates.State) staffapi.StaffInstanceState
	// goverter:useEmptyOnNil:slice
	LicenseToResource(source instancestates.License) staffapi.StaffLicense
	InstanceSignUpToResource(source instancestates.SignUp) staffapi.StaffInstanceSignUp
	DefaultSendCapToResource(source instancestates.DefaultSendCap) staffapi.StaffDefaultSendCap
	DefaultSendCapChangeToResource(source instancestates.DefaultSendCapChange) staffapi.StaffDefaultSendCapChange

	// An entry's actor is the Staff member it was loaded with, never deleted (ADR 0026), none for a
	// change the Instance made itself.
	// goverter:map CreatedAt OccurredAt
	// goverter:map Edges.StaffMember Actor
	InstanceAuditEntryToResource(source *ent.InstanceAuditEntry) staffapi.StaffInstanceAuditEntryResource
	// goverter:useEmptyOnNil:slice
	InstanceAuditEntriesToResources(source []*ent.InstanceAuditEntry) []staffapi.StaffInstanceAuditEntryResource

	SignupItemToResource(source signupitems.Item) staffapi.StaffSignupItemResource
	SignupItemsToResources(source []signupitems.Item) []staffapi.StaffSignupItemResource
	VersionToResource(source signupitems.Version) staffapi.StaffLegalDocumentVersion
	VersionsToResources(source []signupitems.Version) []staffapi.StaffLegalDocumentVersion

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// The Staff member deciding is no lock: optLock leaves it out.
	// goverter:enum:transform value
	// goverter:enum:map LockNone @panic
	InstanceTelemetryLockToResource(source instancestates.Lock) staffapi.StaffInstanceTelemetryLock
	// A License feature is matched by the value its key names, so a feature the contract lacks fails the
	// generation.
	// goverter:enum:transform value
	LicenseFeatureToResource(source instancestates.LicenseFeature) staffapi.StaffLicenseFeature
	// goverter:enum:transform value
	SignupItemKindToResource(source signupitemkind.Kind) staffapi.SignupItemKind
}

func timestamp(t time.Time) staffapi.Timestamp { return staffapi.Timestamp(t) }

func nilTimestamp(t *time.Time) staffapi.NilTimestamp {
	if t == nil {
		return staffapi.NilTimestamp{Null: true}
	}
	return staffapi.NewNilTimestamp(staffapi.Timestamp(*t))
}

func jobNextCursor(page pagination.CursorPage[*rivertype.JobRow]) staffapi.NilString {
	if !page.HasMore {
		return staffapi.NilString{Null: true}
	}
	return staffapi.NewNilString(page.NextCursor)
}

func optTimestamp(t *time.Time) staffapi.OptTimestamp {
	return staffapi.NewOptTimestampFromPtr((*staffapi.Timestamp)(t))
}

// sessionTOTPConfirmedAt is the last TOTP confirmation of the session, absent when it has none.
func sessionTOTPConfirmedAt(s *staffmembers.AuthenticatedSession) staffapi.OptTimestamp {
	return optTimestamp(s.TOTPConfirmedAt())
}

func omitEmpty(s string) staffapi.NilString { return convert.NilNonZero[staffapi.NilString](s) }

func position(p int) int32 { return narrow.Int32(p) }

// optLapse is when the license key expired, absent unless it has lapsed.
func optLapse(t time.Time) staffapi.OptTimestamp {
	if t.IsZero() {
		return staffapi.OptTimestamp{}
	}
	return staffapi.NewOptTimestamp(staffapi.Timestamp(t))
}

// optLock is what decides the Telemetry report, absent while the Staff member does.
func optLock(c Converter, l instancestates.Lock) staffapi.OptStaffInstanceTelemetryLock {
	if l == instancestates.LockNone {
		return staffapi.OptStaffInstanceTelemetryLock{}
	}
	return staffapi.NewOptStaffInstanceTelemetryLock(c.InstanceTelemetryLockToResource(l))
}

// optDefaultSendCap is the default Send cap, absent on an Instance that has no Send caps.
func optDefaultSendCap(c Converter, d *instancestates.DefaultSendCap) staffapi.OptStaffDefaultSendCap {
	return convert.OptVia[staffapi.OptStaffDefaultSendCap](d, c.DefaultSendCapToResource)
}

// optStaffMember is the Staff member of an entry, absent for a change the Instance made itself.
func optStaffMember(c Converter, m *ent.StaffMember) staffapi.OptStaffResource {
	return convert.OptVia[staffapi.OptStaffResource](m, func(member ent.StaffMember) staffapi.StaffResource {
		return c.StaffMemberToResource(&member)
	})
}

// nilMaxPerDay renders a Send cap: null when there is none.
func nilMaxPerDay(v *int) staffapi.NilMaxPerDay {
	return convert.NilVia[staffapi.NilMaxPerDay](v, func(n int) staffapi.MaxPerDay { return staffapi.MaxPerDay(narrow.Int32(n)) })
}

// instanceAuditDiff is an entry's stored diff as the contract's object.
func instanceAuditDiff(d map[string]any) staffapi.JsonObject {
	return convert.RawObject[staffapi.JsonObject](d)
}

func optVersion(c Converter, v *signupitems.Version) staffapi.OptStaffLegalDocumentVersion {
	return convert.OptVia[staffapi.OptStaffLegalDocumentVersion](v, c.VersionToResource)
}

func invitationDelivery(in staffmembers.IssuedInvitation) staffapi.StaffInvitationDelivery {
	if in.ActivationURL == nil {
		return staffapi.StaffInvitationDeliveryEmail
	}
	return staffapi.StaffInvitationDeliveryCopy
}

// EntityID and EntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func EntityID(key int64) staffapi.EntityId { return convert.ID[staffapi.EntityId](key) }

func EntityKey(id staffapi.EntityId) int64 { return convert.Key(id) }

// AuthenticatorReplacement is the pending key of a Staff member's new authenticator and the
// challenge that confirms it.
type AuthenticatorReplacement struct {
	Key       *totp.Key
	Challenge string
}

// loginOutcome is an enrolment while the Staff member has no confirmed key, else a challenge.
func loginOutcome(step staffmembers.PasswordStep) staffapi.StaffLoginOutcome {
	if step.Enrolment != nil {
		return staffapi.StaffLoginOutcomeEnrolment
	}
	return staffapi.StaffLoginOutcomeChallenge
}

// challengeLifetimeSeconds is how long the challenge of the second step stands.
func challengeLifetimeSeconds(staffmembers.PasswordStep) int32 {
	return int32(staffmembers.ChallengeLifetime / time.Second)
}

// optEnrolment is the key to enrol, absent for a Staff member that has confirmed one.
func optEnrolment(c Converter, key *totp.Key) staffapi.OptStaffEnrolment {
	if key == nil {
		return staffapi.OptStaffEnrolment{}
	}
	return staffapi.NewOptStaffEnrolment(c.TOTPKeyToEnrolment(key))
}

// noStore keeps the secret key out of every cache.
func noStore(AuthenticatorReplacement) string { return "no-store" }

// optActivityWorkspace is the Workspace receiving new Instance activity, absent for none.
func optActivityWorkspace(c Converter, ws *ent.Workspace) staffapi.OptStaffActivityWorkspace {
	if ws == nil {
		return staffapi.OptStaffActivityWorkspace{}
	}
	return staffapi.NewOptStaffActivityWorkspace(c.ActivityWorkspaceToResource(ws))
}
