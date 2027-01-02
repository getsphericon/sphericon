// Package occurrenceskip is why an occurrence of a Broadcast series makes no issue (ADR 0135, ADR 0312),
// where that turns on the clock or on a Hold.
package occurrenceskip

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// lateBound is how late the app may come to an occurrence and still send it.
const lateBound = time.Hour

// Late reports whether the app that comes to the occurrence at now comes too late to send it.
func Late(occursAt, now time.Time) bool { return now.Sub(occursAt) > lateBound }

// UnderHold is the reason an occurrence under the Hold is skipped for: what the series sends with is gone,
// or a Hold stands that may lift, when an issue made under it would go out stale.
func UnderHold(hold holdreason.Reason) seriesdef.SkipReason {
	switch hold {
	case holdreason.NoIntegration, holdreason.TemplateUnavailable:
		return seriesdef.SkipNotSendable
	case holdreason.WorkspaceSuspended, holdreason.WorkspacePendingDeletion, holdreason.StaffHold, holdreason.NoConnection,
		holdreason.UnverifiedDomain, holdreason.SettingsUnusable, holdreason.ProviderStopped, holdreason.ProviderRefused,
		holdreason.HighBounces, holdreason.ContentRefused:
	}
	return seriesdef.SkipHeld
}
