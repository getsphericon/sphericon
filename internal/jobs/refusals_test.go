package jobs_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

var errRefused = validation.Refuse("test: refused", i18n.ErrorsNameEmpty)

// A module's refusal ends the job for good, whatever the job; any other error is left to river's
// retry (ADR 0107), a provider's refusal too: its adapter sorts it (ADR 0079).
func TestARefusalEndsTheJobAndAnyOtherErrorRetriesIt(t *testing.T) {
	m := &jobs.RefusalsEnd{}
	work := func(err error) error {
		return m.Work(t.Context(), &rivertype.JobRow{Kind: "refused"}, func(context.Context) error { return err })
	}

	var cancel *river.JobCancelError
	require.ErrorAs(t, work(fmt.Errorf("wrapped: %w", errRefused)), &cancel)
	require.ErrorAs(t, work(validation.Fields(errRefused.On(fieldname.Name))), &cancel)

	broken := errors.New("db down")
	assert.Equal(t, broken, work(broken), "a fault is left to river's retry")
	provider := fmt.Errorf("send: %w", messaging.ErrRefused)
	assert.Equal(t, provider, work(provider), "a provider's refusal is its adapter's to sort")
	assert.NoError(t, work(nil))
}

// A job the stopping client cancelled is left to river: its error is the cancellation, also when it
// reports only that its transaction is done, and a refusal does not end it.
func TestAnInterruptedJobIsNotEnded(t *testing.T) {
	m := &jobs.RefusalsEnd{}
	ctx, shutDown := context.WithCancel(t.Context())
	shutDown()
	work := func(err error) error {
		return m.Work(ctx, &rivertype.JobRow{Kind: "interrupted"}, func(context.Context) error { return err })
	}

	done := work(sql.ErrTxDone)
	refused := work(errRefused)

	require.ErrorIs(t, done, context.Canceled)
	require.ErrorIs(t, refused, context.Canceled)
	var cancel *river.JobCancelError
	assert.NotErrorAs(t, refused, &cancel)
	assert.NoError(t, work(nil))
}
