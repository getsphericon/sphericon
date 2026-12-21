package staff

import (
	"context"
	"encoding/json"

	"github.com/getsphericon/sphericon/internal/api/staff/resources"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/instance/instanceauditentries"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// StaffInstanceGetDefaultSendCap is the Send cap new Workspaces start with, as it stands (ADR 0067);
// not found on an Instance that has no Send caps.
func (h *Handlers) StaffInstanceGetDefaultSendCap(ctx context.Context) (*staffapi.StaffDefaultSendCap, error) {
	d, err := h.instance.GetDefaultSendCap(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.DefaultSendCapToResource(d)), nil
}

// StaffInstanceSetDefaultSendCap sets the Send cap of new Workspaces as the signed-in Staff member
// (ADR 0067); not found on an Instance that has no Send caps.
func (h *Handlers) StaffInstanceSetDefaultSendCap(ctx context.Context, req *staffapi.StaffDefaultSendCapInput) (*staffapi.StaffDefaultSendCapChange, error) {
	perDay := int(req.PerDay)
	change, err := h.instance.SetDefaultSendCap(ctx, auth.StaffMember(ctx), &perDay)
	if err != nil {
		return nil, err
	}
	return new(mapper.DefaultSendCapChangeToResource(change)), nil
}

// StaffInstanceClearDefaultSendCap removes the Send cap of new Workspaces as the signed-in Staff
// member; not found on an Instance that has no Send caps.
func (h *Handlers) StaffInstanceClearDefaultSendCap(ctx context.Context) (*staffapi.StaffDefaultSendCapChange, error) {
	change, err := h.instance.SetDefaultSendCap(ctx, auth.StaffMember(ctx), nil)
	if err != nil {
		return nil, err
	}
	return new(mapper.DefaultSendCapChangeToResource(change)), nil
}

// StaffInstanceSetSignUp opens or closes sign-up for the whole Instance as the signed-in Staff
// member (ADR 0237) and answers the switch as it now stands.
func (h *Handlers) StaffInstanceSetSignUp(ctx context.Context, req *staffapi.StaffInstanceSignUpInput) (*staffapi.StaffInstanceSignUp, error) {
	state, err := h.instance.SetSignUp(ctx, auth.StaffMember(ctx), req.Open)
	if err != nil {
		return nil, err
	}
	return new(mapper.InstanceSignUpToResource(state)), nil
}

// StaffInstanceListAuditEntries is a page of the Instance audit log (ADR 0070), newest first.
func (h *Handlers) StaffInstanceListAuditEntries(ctx context.Context, params staffapi.StaffInstanceListAuditEntriesParams) (*staffapi.StaffInstanceListAuditEntriesOK, error) {
	page, err := h.instance.AuditEntries(ctx, instanceauditentries.EntriesInput{Action: params.Action.Or(""), Page: pagination.ParamsOf(params.Page, params.PageSize)})
	if err != nil {
		return nil, err
	}
	return mapper.InstanceAuditEntriesListPage(page), nil
}

// StaffInstanceGetState is the Instance's own settings and state (ADR 0032, ADR 0063).
func (h *Handlers) StaffInstanceGetState(ctx context.Context) (*staffapi.StaffInstanceState, error) {
	s, err := h.instance.State(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.InstanceStateToResource(s)), nil
}

// StaffInstanceGetLicense is the License in effect, open to every signed-in Staff member.
func (h *Handlers) StaffInstanceGetLicense(context.Context) (*staffapi.StaffLicense, error) {
	return new(mapper.LicenseToResource(h.instance.License())), nil
}

// StaffInstanceGetWriteOptions reports the controls available to Instance settings writers.
func (h *Handlers) StaffInstanceGetWriteOptions(context.Context) (*staffapi.StaffInstanceWriteOptions, error) {
	return new(mapper.InstanceWriteOptionsToResource(h.instance.WriteOptions())), nil
}

// StaffInstanceSetTelemetry stores the Staff member's Telemetry report choice; 409 while the
// environment decides.
func (h *Handlers) StaffInstanceSetTelemetry(ctx context.Context, req *staffapi.StaffInstanceTelemetryInput) error {
	return h.instance.SetTelemetry(ctx, req.Enabled)
}

// StaffInstanceAcknowledgeNotice records that a Staff member saw the one-time notice, which the
// first report waits for.
func (h *Handlers) StaffInstanceAcknowledgeNotice(ctx context.Context) error {
	return h.instance.AcknowledgeNotice(ctx)
}

// StaffInstancePreviewTelemetryReport is the Telemetry report exactly as the Instance would send
// it now, whether or not sending is on: the body of the same builder the daily send uses.
func (h *Handlers) StaffInstancePreviewTelemetryReport(ctx context.Context) (staffapi.JSONObject, error) {
	report, err := h.telemetry.TelemetryReport(ctx)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(report)
	if err != nil {
		return nil, err
	}
	var fields staffapi.JSONObject
	if err := json.Unmarshal(body, &fields); err != nil {
		return nil, err
	}
	return fields, nil
}

// StaffInstanceGetEmailFigures is the exact count of email messages of the last 30 days that a
// provider accepted, and of those that ended Unconfirmed.
func (h *Handlers) StaffInstanceGetEmailFigures(ctx context.Context) (*staffapi.StaffInstanceEmailFigures, error) {
	got, err := h.telemetry.EmailFigures(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.EmailFiguresToResource(got)), nil
}

// StaffInstanceGetActivityDestination reads the Workspace receiving new Instance activity.
func (h *Handlers) StaffInstanceGetActivityDestination(ctx context.Context) (*staffapi.StaffActivityDestination, error) {
	row, err := h.activity.ActivityDestination(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.ActivityDestinationToResource(row)), nil
}

// StaffInstanceSetActivityDestination selects the Workspace receiving new Instance activity.
func (h *Handlers) StaffInstanceSetActivityDestination(ctx context.Context, req *staffapi.StaffActivityDestinationInput) error {
	id := resources.EntityKey(req.WorkspaceID)
	return h.activity.SetActivityDestination(ctx, auth.StaffSession(ctx), &id)
}

// StaffInstanceClearActivityDestination stops collecting Instance activity.
func (h *Handlers) StaffInstanceClearActivityDestination(ctx context.Context) error {
	return h.activity.SetActivityDestination(ctx, auth.StaffSession(ctx), nil)
}

// StaffInstanceListActivityWorkspaces finds live Workspaces for the destination picker.
func (h *Handlers) StaffInstanceListActivityWorkspaces(ctx context.Context, params staffapi.StaffInstanceListActivityWorkspacesParams) (*staffapi.StaffActivityWorkspaceList, error) {
	rows, err := h.activity.ActivityWorkspaces(ctx, params.Search.Or(""))
	if err != nil {
		return nil, err
	}
	return mapper.ActivityWorkspacesListPage(pagination.Whole(rows)), nil
}

// StaffInstanceGetTelemetry is the Telemetry report setting as it applies right now (ADR 0032).
func (h *Handlers) StaffInstanceGetTelemetry(ctx context.Context) (*staffapi.StaffInstanceTelemetry, error) {
	s, err := h.instance.State(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.InstanceStateToResource(s).Telemetry), nil
}

// StaffInstanceGetSignUp is the Instance's sign-up switch as it now stands (ADR 0237).
func (h *Handlers) StaffInstanceGetSignUp(ctx context.Context) (*staffapi.StaffInstanceSignUp, error) {
	s, err := h.instance.State(ctx)
	if err != nil {
		return nil, err
	}
	return new(mapper.InstanceSignUpToResource(s.SignUp)), nil
}
