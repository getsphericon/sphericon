// Package reactions is the one definition of the Events orchestration reacts to: those the
// Automations evaluate their Triggers against and the Rules start from (rules.Fires adds the
// Rules' own limits). It is a leaf below both, read by the event consumers' filters, which read
// only the published event and never the database.
package reactions

import (
	"github.com/getsphericon/sphericon/internal/infra/events"
)

// Reactive tells whether p is an Event a Contact's Automations and Rules may react to: one with a
// Contact, live (history, a Backfill or an import's, enrolls nobody, ends no Enrollment and wakes no
// Wait for event: events.IsHistory) and made by a person (a scanner's open or click neither enrolls
// nor ends an Enrollment, ADR 0053), whose reaction is not suppressed and that is no outcome kept
// only for history (events.NonreactiveOutcome, ADRs 0301 and 0302). An administrative action (an
// Audit entry) is never one.
func Reactive(p events.Published) bool {
	if events.IsHistory(p.Envelope) {
		return false
	}
	return p.Projected && p.Projection.ContactID != 0 && !p.Projection.Machine &&
		!p.Projection.ReactionSuppressed && !events.NonreactiveOutcome(p.Projection.Action, p.Projection.Properties)
}
