package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// StaffWorkspaceAuditList is a page of one Workspace's Audit log, newest first. An
// Staff member's entry shows as "Sphericon staff" with no id, as it does to the customer.
func (h *Handlers) StaffWorkspaceAuditList(ctx context.Context, params staffeeapi.StaffWorkspaceAuditListParams) (*staffeeapi.StaffAuditEntryList, error) {
	page, err := h.module.AuditEntries(ctx, resources.StaffeeEntityKey(params.WorkspaceId), staffInputs.AuditEntries(params))
	if err != nil {
		return nil, err
	}
	out := &staffeeapi.StaffAuditEntryList{Items: staffMapper.AuditEntriesToResources(page.Entries)}
	out.NextCursor = convert.NilNonZero[staffeeapi.NilString](page.Next)
	return out, nil
}
