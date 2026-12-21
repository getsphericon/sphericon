package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"
	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
)

// StaffWorkspaceAuditList is a page of one Workspace's Audit log, newest first. An
// Staff member's entry shows as "Sphericon staff" with no id, as it does to the customer.
func (h *Handlers) StaffWorkspaceAuditList(ctx context.Context, params staffeeapi.StaffWorkspaceAuditListParams) (*staffeeapi.StaffWorkspaceAuditListOK, error) {
	page, err := h.module.AuditEntries(ctx, resources.StaffeeEntityKey(params.WorkspaceID), workspaceoversight.AuditEntriesInput{Action: params.Action.Or(""), Page: pagination.ParamsOf(params.Page, params.PageSize)})
	if err != nil {
		return nil, err
	}
	return staffMapper.AuditEntriesListPage(page), nil
}
