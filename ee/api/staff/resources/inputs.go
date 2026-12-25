package resources

import (
	"strings"
	"time"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// StaffInputs maps the Enterprise Staff API's requests onto the module's inputs: the input
// direction of the contract, so a handler only hands the module what the request says. The acting
// Staff member comes from the session, never the request: each method ignores it and the handler
// assigns it after the call.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name StaffInputsImpl
// goverter:output:file ./staff_inputs_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend StaffeeEntityID
// goverter:extend StaffeeEntityKey
// goverter:extend staffStringIn
// goverter:extend staffMaxPerDayIn
// goverter:extend staffTimestampIn
// goverter:extend staffHoldActionURLIn
type StaffInputs interface {
	// goverter:map . Hold
	// goverter:ignore By Key
	SetHold(source *staffeeapi.HoldInput) workspaceoversight.SetStaffHoldInput
	HoldSet(source *staffeeapi.HoldInput) holds.Input
	// goverter:map HoldKey Key
	// goverter:ignore By
	ClearHold(source staffeeapi.StaffWorkspacesClearHoldParams) workspaceoversight.ClearStaffHoldInput
	// goverter:map HoldKey Key
	// goverter:ignore By
	GetHold(source staffeeapi.StaffWorkspacesGetHoldParams) workspaceoversight.GetStaffHoldInput

	// goverter:map Search | staffSearchIn
	// goverter:map Review Reviews | staffReviewsIn
	// goverter:map Review Reasons | staffReasonsIn
	WorkspacesList(source staffeeapi.StaffWorkspacesListParams) workspaceoversight.ListWorkspacesInput

	// goverter:map . Page | staffAuditPageIn
	AuditEntries(source staffeeapi.StaffWorkspaceAuditListParams) workspaceoversight.AuditEntriesInput

	// goverter:ignore By
	SendCapSet(source *staffeeapi.StaffSendCapInput) workspaceoversight.SetSendCapInput
	// Clearing the Send cap is no cap at all: PerDay stays nil.
	// goverter:ignore By PerDay
	SendCapClear(source staffeeapi.StaffWorkspacesClearSendCapParams) workspaceoversight.SetSendCapInput

	// goverter:ignore By
	WorkspaceSuspend(source *staffeeapi.StaffSuspendInput) workspaceoversight.SuspendWorkspaceInput

	// Whether the Workspace is exempt after the change is the operation's, which the handler
	// assigns.
	// goverter:ignore By Exempt
	AbuseExempt(source staffeeapi.StaffWorkspacesExemptParams) workspaceoversight.SetAbuseExemptInput
	// goverter:ignore By Exempt
	AbuseUnexempt(source staffeeapi.StaffWorkspacesUnexemptParams) workspaceoversight.SetAbuseExemptInput
}

// staffReviewsIn is the review states of the filter a list is narrowed by, and staffReasonsIn the
// reasons: the console sends them as one enum, which the module takes apart by what each reads.
func staffReviewsIn(source []staffeeapi.StaffWorkspaceReview) []abusedetector.Review {
	var out []abusedetector.Review
	for _, r := range source {
		switch r {
		case staffeeapi.StaffWorkspaceReviewWarned:
			out = append(out, abusedetector.ReviewWarned)
		case staffeeapi.StaffWorkspaceReviewSystemFrozen:
			out = append(out, abusedetector.ReviewSystemFrozen)
		case staffeeapi.StaffWorkspaceReviewDeleted:
			out = append(out, abusedetector.ReviewDeleted)
		case staffeeapi.StaffWorkspaceReviewBounceHeld, staffeeapi.StaffWorkspaceReviewSenderRejections, staffeeapi.StaffWorkspaceReviewVolumeJump:
			// a reason: staffReasonsIn
		}
	}
	return out
}

func staffReasonsIn(source []staffeeapi.StaffWorkspaceReview) []workspaceoversight.ReasonKind {
	var out []workspaceoversight.ReasonKind
	for _, r := range source {
		switch r {
		case staffeeapi.StaffWorkspaceReviewBounceHeld:
			out = append(out, workspaceoversight.ReasonBounceHeld)
		case staffeeapi.StaffWorkspaceReviewSenderRejections:
			out = append(out, workspaceoversight.ReasonSenderRejections)
		case staffeeapi.StaffWorkspaceReviewVolumeJump:
			out = append(out, workspaceoversight.ReasonVolumeJump)
		case staffeeapi.StaffWorkspaceReviewWarned, staffeeapi.StaffWorkspaceReviewSystemFrozen, staffeeapi.StaffWorkspaceReviewDeleted:
			// a review state: staffReviewsIn
		}
	}
	return out
}

// staffAuditPageIn is the page the request asks of a Workspace's Audit log.
func staffAuditPageIn(p staffeeapi.StaffWorkspaceAuditListParams) pagination.Params {
	return pagination.ParamsOf(p.Page, p.PageSize)
}

func staffStringIn(o staffeeapi.OptString) string { return o.Or("") }
func staffSearchIn(o staffeeapi.OptString) string { return strings.TrimSpace(o.Value) }
func staffMaxPerDayIn(v staffeeapi.MaxPerDay) *int {
	perDay := int(v)
	return &perDay
}

func staffTimestampIn(t staffeeapi.Timestamp) time.Time { return time.Time(t) }
func staffHoldActionURLIn(o staffeeapi.OptNilHoldActionURL) *string {
	return convert.PtrVia(o, func(v staffeeapi.HoldActionURL) string { return string(v) })
}
