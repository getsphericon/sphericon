package integrations_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// failingQueue is a job queue whose every insert fails with err.
type failingQueue struct{ err error }

func (q failingQueue) InsertTx(context.Context, *sql.Tx, river.JobArgs, *river.InsertOpts) (*rivertype.JobInsertResult, error) {
	return nil, q.err
}

func (q failingQueue) InsertManyTx(context.Context, *sql.Tx, []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	return nil, q.err
}

func (q failingQueue) JobRetryTx(context.Context, *sql.Tx, int64) (*rivertype.JobRow, error) {
	return nil, q.err
}

func (q failingQueue) JobListTx(context.Context, *sql.Tx, *river.JobListParams) (*river.JobListResult, error) {
	return nil, q.err
}

func (q failingQueue) JobDeleteManyTx(context.Context, *sql.Tx, *river.JobDeleteManyParams) (*river.JobDeleteManyResult, error) {
	return nil, q.err
}

// A miss of an edit is told at its write (ADR 0119): an edit whose quota lookup, queued in the
// edit's transaction after the write, fails with a not found is that failure, not a revision the
// Integration moved past.
func TestAnEditWhoseQuotaLookupIsNotFoundIsNotAStaleRevision(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	_, notFound := env.Unscoped.Integration.Get(ctx, 999999)
	missed := ent.IsNotFound(notFound)
	require.True(t, missed)
	bus := events.New(entclient.Core.New(env.SQLDB), time.Now, env.Bus.Registry())
	bus.UseJobs(failingQueue{err: notFound})
	module := integrations.New(bus, env.Cipher, testhelper.Module[*connections.Module](env), testhelper.Module[*providercatalog.Module](env), time.Now, integrations.Config{})
	row := reload(t, s, fixtures.IntegrationAcmeSesID)

	_, err := module.Update(ctx, s, row.ID, integrations.UpdateInput{
		Revision: new(row.Revision),
		Config:   patch.Set(emailSender(providers.ID("ses"), fixtures.ConnectionAcmeSesID, "noreply@mail.acme.com")),
	})

	after := reload(t, s, row.ID)

	require.ErrorIs(t, err, notFound)
	require.NotErrorIs(t, err, integrations.ErrRevisionChanged)
	assert.Equal(t, row.Revision, after.Revision, "the edit rolled back")
}
