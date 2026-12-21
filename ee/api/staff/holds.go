package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"

	serviceapi "github.com/getsphericon/sphericon/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// ServiceHoldsList lists a Workspace's active Service holds.
func (h *ServiceHandlers) ServiceHoldsList(ctx context.Context, params serviceapi.ServiceHoldsListParams) (*serviceapi.HoldList, error) {
	rows, err := h.module.ActiveServiceHolds(ctx, resources.ServiceEntityKey(params.WorkspaceId))
	if err != nil {
		return nil, err
	}
	return serviceMapper.HoldsListPage(pagination.Whole(rows)), nil
}

// ServiceHoldsSet sets or renews a hold.
func (h *ServiceHandlers) ServiceHoldsSet(ctx context.Context, req *serviceapi.HoldInput, params serviceapi.ServiceHoldsSetParams) (*serviceapi.HoldSetResult, error) {
	in := serviceInputs.SetHold(req)
	in.Credential, in.Key = CurrentService(ctx), params.HoldKey
	change, err := h.module.SetHold(ctx, resources.ServiceEntityKey(params.WorkspaceId), in)
	if err != nil {
		return nil, err
	}
	return new(serviceMapper.HoldSetToResult(change)), nil
}

// ServiceHoldsClear clears a hold; a missing one is cleared already.
func (h *ServiceHandlers) ServiceHoldsClear(ctx context.Context, params serviceapi.ServiceHoldsClearParams) (*serviceapi.HoldClearResult, error) {
	in := serviceInputs.ClearHold(params)
	in.Credential = CurrentService(ctx)
	change, err := h.module.ClearHold(ctx, resources.ServiceEntityKey(params.WorkspaceId), in)
	if err != nil {
		return nil, err
	}
	return new(serviceMapper.HoldClearToResult(change)), nil
}

// StaffWorkspacesSetHold sets or renews a hold for the signed-in Staff member.
func (h *Handlers) StaffWorkspacesSetHold(ctx context.Context, req *staffeeapi.HoldInput, params staffeeapi.StaffWorkspacesSetHoldParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.SetHold(req)
	in.By, in.Key = auth.StaffMember(ctx), params.HoldKey
	changed, err := h.module.SetStaffHold(ctx, resources.StaffeeEntityKey(params.WorkspaceId), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}

// StaffWorkspacesClearHold clears the signed-in Staff member's hold, if present.
func (h *Handlers) StaffWorkspacesClearHold(ctx context.Context, params staffeeapi.StaffWorkspacesClearHoldParams) (*staffeeapi.StaffWorkspaceChange, error) {
	in := staffInputs.ClearHold(params)
	in.By = auth.StaffMember(ctx)
	changed, err := h.module.ClearStaffHold(ctx, resources.StaffeeEntityKey(params.WorkspaceId), in)
	if err != nil {
		return nil, err
	}
	return new(staffMapper.WorkspaceChangeToResult(resources.WorkspaceChange{Changed: changed})), nil
}
