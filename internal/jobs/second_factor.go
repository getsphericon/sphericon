package jobs

import (
	"context"
	"time"
)

// secondFactorReminderInterval is how often the reminder sweep runs: a User is
// reminded within this long of their reminder becoming due.
const secondFactorReminderInterval = 15 * time.Minute

// RemindSecondFactorArgs is the periodic tick that reminds Users whose grace under a
// Two-factor requirement ends within secondfactors.ReminderLead (ADR 0020). It runs on the
// Instance clock: each reminder it claims is published, and the Notices' consumer mails it
// (ADR 0105).
type RemindSecondFactorArgs struct{}

func (RemindSecondFactorArgs) Kind() string { return "second_factor_remind" }

func (RemindSecondFactorArgs) run(ctx context.Context, d *Deps) error {
	return d.SecondFactor.RemindDeadlines(ctx, d.Unscoped)
}
