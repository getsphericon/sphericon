package jobs

import "context"

// SweepSilentAccountsArgs is the minute's look for the providers that have not answered an account
// for an hour while something waits for it (ADR 0327).
type SweepSilentAccountsArgs struct{}

func (SweepSilentAccountsArgs) Kind() string { return "silent_account_sweep" }

func (SweepSilentAccountsArgs) run(ctx context.Context, d Deps) error {
	return d.Connections.ReportSilences(ctx, d.Unscoped)
}
