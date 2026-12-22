package resources

import (
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/infra/jobqueue"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/signupitemkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/staffpermission"
)

// Inputs maps request bodies onto the modules' inputs: the input direction of the contract, so a
// handler only hands the module what the request says. The extends below bind the generated option
// types of this surface to the shared conversions of internal/kernel/convert.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name InputsImpl
// goverter:output:file ./inputs_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend EntityID
// goverter:extend EntityKey
// goverter:extend stringIn
// goverter:extend limitIn
// goverter:extend boolIn
// goverter:extend boolPtrIn
// goverter:extend titlePtrIn
type Inputs interface {
	StaffInvitationCreate(source *staffapi.StaffInvitationInput) staffmembers.InvitationInput
	StaffActivationCreate(source *staffapi.StaffActivationStartInput) staffmembers.ActivationInput
	// goverter:enum:transform value
	StaffInvitationPermission(source staffapi.StaffPermission) staffpermission.Permission

	ChangePassword(source *staffapi.StaffChangePasswordInput) staffmembers.ChangePasswordInput
	ReplaceAuthenticator(source *staffapi.StaffReplaceAuthenticatorInput) staffmembers.ReplaceAuthenticatorInput
	JobList(source staffapi.StaffJobsListParams) jobqueue.ListInput
	// goverter:map . Page | instanceAuditPageIn
	InstanceAuditEntries(source staffapi.StaffInstanceListAuditEntriesParams) instanceauditentries.EntriesInput
	SignupItemCreate(source *staffapi.StaffSignupItemInput) signupitems.Input
	// The item is the path's, which the handler sets.
	// goverter:ignore ID
	SignupItemUpdate(source *staffapi.StaffSignupItemUpdate) signupitems.UpdateInput
	// The item is the path's, which the handler sets.
	// goverter:ignore ID
	SignupItemPublish(source *staffapi.StaffLegalDocumentPublishInput) signupitems.PublishInput
	// The new order of the Sign-up items, by id.
	SignupItemOrder(source []staffapi.EntityID) []int64

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	SignupItemKind(source staffapi.SignupItemKind) signupitemkind.Kind
}

// instanceAuditPageIn is the page the request asks of the Instance audit log.
func instanceAuditPageIn(p staffapi.StaffInstanceListAuditEntriesParams) pagination.Params {
	return pagination.ParamsOf(p.Page, p.PageSize)
}

func stringIn(o staffapi.OptString) string { return o.Or("") }
func limitIn(o staffapi.OptInt32) int      { return int(o.Value) }

func boolIn(o staffapi.OptBool) bool                   { return o.Or(false) }
func boolPtrIn(o staffapi.OptBool) *bool               { return o.Ptr() }
func titlePtrIn(o staffapi.OptSignupItemTitle) *string { return (*string)(o.Ptr()) }
