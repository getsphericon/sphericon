package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// StaffWorkspacesGetHold is the hold the signed-in Staff member set under the key.
func (h *Handlers) StaffWorkspacesGetHold(ctx context.Context, params staffeeapi.StaffWorkspacesGetHoldParams) (*staffeeapi.StaffHold, error) {
	in := staffInputs.GetHold(params)
	in.By = auth.StaffMember(ctx)
	row, err := h.module.GetStaffHold(ctx, resources.StaffeeEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.HoldToResource(row, in.By.ID)), nil
}

// StaffWorkspacesSetHold sets or renews a hold for the signed-in Staff member.
func (h *Handlers) StaffWorkspacesSetHold(ctx context.Context, req *staffeeapi.HoldInput, params staffeeapi.StaffWorkspacesSetHoldParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.SetHold(req)
	in.By, in.Key = auth.StaffMember(ctx), params.HoldKey
	changed, err := h.module.SetStaffHold(ctx, resources.StaffeeEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}

// StaffWorkspacesClearHold clears the signed-in Staff member's hold, if present.
func (h *Handlers) StaffWorkspacesClearHold(ctx context.Context, params staffeeapi.StaffWorkspacesClearHoldParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.ClearHold(params)
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.ClearStaffHold(ctx, resources.StaffeeEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}
