// Package insightevents is the domain event type of the insights context that only the Enterprise
// Edition publishes: the Abuse warning (ADR 0026). It lives in ee, so the core neither declares nor
// registers it (ADR 0263); the core reads it through a method its Notice consumer declares.
//
// Governed by ee/LICENSE, not the AGPL.
package insightevents

import "github.com/getsphericon/sphericon/internal/infra/events"

// NameWorkspaceAbuseWarned is the name of the event: the abuse detector warned the Workspace of a breach (ADR 0026).
const NameWorkspaceAbuseWarned = "workspace.abuse_warned"

// Register adds the insights events to r. The Enterprise Edition's composition calls it beside the
// core's registration (internal/app's EventRegistry).
func Register(r *events.Registry) {
	r.Register(NameWorkspaceAbuseWarned, func() events.DomainEvent { return &AbuseWarned{} })
}

// AbuseWarned is the abuse detector's warning of a breach on the Workspace's sending domain
// Domain, worded by the detector as it found it: the breached rate's name (Metric), its value and
// its limit as percentages, and the counts behind the rate. It belongs to its Workspace and is not
// Projected: no Event row, no automation trigger, no webhook.
type AbuseWarned struct {
	WorkspaceID int64  `json:"workspaceId"`
	Domain      string `json:"domain"`
	Metric      string `json:"metric"`
	Rate        string `json:"rate"`
	Limit       string `json:"limit"`
	Count       int64  `json:"count"`
	Total       int64  `json:"total"`
}

func (*AbuseWarned) EventName() string  { return NameWorkspaceAbuseWarned }
func (*AbuseWarned) EventVersion() int  { return 1 }
func (e *AbuseWarned) Workspace() int64 { return e.WorkspaceID }

// AbuseWarning is the warning as the core's Notice words it: the data of the Owners' mail.
func (e *AbuseWarned) AbuseWarning() map[string]any {
	return map[string]any{
		"Domain": e.Domain, "Metric": e.Metric, "Rate": e.Rate, "Limit": e.Limit,
		"Count": e.Count, "Total": e.Total,
	}
}
