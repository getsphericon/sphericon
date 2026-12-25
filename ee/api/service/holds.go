package service

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/service/resources"

	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"

	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// ServiceHoldsList lists a Workspace's active Service holds.
func (h *ServiceHandlers) ServiceHoldsList(ctx context.Context, params serviceapi.ServiceHoldsListParams) (*serviceapi.HoldList, error) {
	rows, err := h.module.ActiveServiceHolds(ctx, resources.ServiceEntityKey(params.WorkspaceID))
	if err != nil {
		return nil, err
	}
	return serviceMapper.HoldsListPage(pagination.Whole(rows)), nil
}

// ServiceHoldsSet sets or renews a hold.
func (h *ServiceHandlers) ServiceHoldsSet(ctx context.Context, req *serviceapi.HoldInput, params serviceapi.ServiceHoldsSetParams) (*serviceapi.HoldSetResult, error) {
	in := serviceInputs.SetHold(req)
	in.Credential, in.Key = CurrentService(ctx), params.HoldKey
	change, err := h.module.SetHold(ctx, resources.ServiceEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(serviceMapper.HoldSetToResult(change)), nil
}

// ServiceHoldsClear clears a hold; a missing one is cleared already.
func (h *ServiceHandlers) ServiceHoldsClear(ctx context.Context, params serviceapi.ServiceHoldsClearParams) (*serviceapi.HoldClearResult, error) {
	in := serviceInputs.ClearHold(params)
	in.Credential = CurrentService(ctx)
	change, err := h.module.ClearHold(ctx, resources.ServiceEntityKey(params.WorkspaceID), in)
	if err != nil {
		return nil, err
	}
	return new(serviceMapper.HoldClearToResult(change)), nil
}
