package jobs_test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	appdb "github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A client that LISTENs works a job another process inserted as soon as the insert commits: it
// does not wait for its poll, which with a listener runs only every few seconds. It runs on a
// database of its own, since a notification is only sent on commit.
func TestAListeningClientWorksAJobInsertedElsewhereAtOnce(t *testing.T) {
	// The job client is stopped by a cleanup, which runs after t.Context() is done.
	ctx := context.WithoutCancel(t.Context())
	url := testhelper.RealDBURL(t)
	pool, err := sql.Open("pgx", url)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Close(pool, "pool") })
	listener, err := appdb.OpenRiverListener(ctx, url)
	require.NoError(t, err)
	t.Cleanup(listener.Close)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cipher := testhelper.Cipher(t)
	entClient := entclient.Core.New(pool)
	bus := events.New(pool, entclient.Core.NewTx, time.Now)
	mail := &testhelper.CapturingSender{}
	client, err := jobs.NewClient(riverdatabasesql.NewWithPgxListener(pool, listener), jobs.Deps{
		Ent: entClient, Bus: bus, Outbound: outboundmessages.New(bus, nil, nil, messagetoken.New("test-secret", "http://local", time.Now), outboundmessages.Modules{}, outboundmessages.Deps{}, outboundmessages.Config{}, time.Now),
		Cipher: cipher, SystemSender: mail, Delivery: webhook.NewClientAllowing(webhook.DeliveryTimeout, cfg.OutboundAllow), Clock: time.Now,
		Workspaces: workspaces.New(entClient, bus, time.Now),
	})
	require.NoError(t, err)
	require.NoError(t, client.Start(ctx))
	t.Cleanup(func() { cleanup.Report("stop the job client", client.Stop(context.WithoutCancel(t.Context()))) })
	require.Eventually(t, func() bool {
		n, err := testhelper.Listeners(ctx, pool)
		return err == nil && n > 0
	}, 10*time.Second, 20*time.Millisecond, "the client LISTENs")

	elsewhere, err := jobs.NewInserter(pool)
	require.NoError(t, err)
	_, err = elsewhere.Insert(ctx, jobs.SendNoticeArgs{EventID: "01LISTENED", To: "listened@example.com", Subject: "Welcome", Text: "Listened"}, nil)
	require.NoError(t, err)

	require.Eventually(t, func() bool { return len(mail.To("listened@example.com")) > 0 }, 2*time.Second, 20*time.Millisecond,
		"worked well before the listener's fallback poll")
}
