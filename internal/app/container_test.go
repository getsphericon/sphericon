package app_test

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	sharedsmtp "github.com/getsphericon/integrations/providers/smtp"
	"github.com/samber/do/v2"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/inbox"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// What queues work never reaches the job client: Integrations and bindings, then Outbound send,
// which takes both, build without the job client or its pool. Were the queue the job client,
// whose workers drive Outbound send, the modules would need each other and the container could
// not build them in this order.
func TestQueueingWorkNeedsNoJobClient(t *testing.T) {
	noDatabase(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })

	_, err = do.Invoke[*integrations.Module](injector)
	require.NoError(t, err)
	_, err = do.Invoke[*bindings.Chats](injector)
	require.NoError(t, err)
	_, err = do.Invoke[*outboundmessages.Module](injector)
	require.NoError(t, err)

	for _, s := range injector.ListInvokedServices() {
		assert.False(t, strings.HasSuffix(s.Service, ".jobsClient") || strings.HasSuffix(s.Service, ".riverPool"),
			"%s was built", s.Service)
	}
}

// The image library's storage is checked where the container opens it: with more than one replica,
// storage only one of them sees is refused, naming the setting that fixes it.
func TestStorageOneReplicaSeesRefused(t *testing.T) {
	_, err := do.Invoke[app.Storage](storageContainer(t, 2))
	require.ErrorContains(t, err, "SPHERICON_BLOB_URL")
}

// One replica keeps storage only it sees.
func TestStorageOfOneReplicaOpens(t *testing.T) {
	storage, err := do.Invoke[app.Storage](storageContainer(t, 1))
	require.NoError(t, err)
	bucket := storage.Bucket
	assert.NotNil(t, bucket)
}

// storageContainer is the container of an Instance of the given replicas on in-memory storage.
func storageContainer(t *testing.T, replicas int) *do.RootScope {
	t.Helper()
	noDatabase(t)
	t.Setenv("SPHERICON_BLOB_URL", "mem://")
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.Replicas = replicas
	injector := app.Container(cfg)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	return injector
}

func TestSystemSenderRejectsAnUnknownProvider(t *testing.T) {
	cfg := &config.Config{SystemEmailProvider: "unfamiliar", SystemEmailFrom: "system@example.com"}
	_, err := do.Invoke[app.SystemSender](app.Container(cfg))
	require.ErrorContains(t, err, "unfamiliar")
}

func TestSystemSMTPAndTestInboxWorkDuringAWorkspaceExecutorOutage(t *testing.T) {
	noDatabase(t)
	relay := testhelper.NewMailSink(t)
	cfg, err := config.Load(config.EnvTest)
	require.NoError(t, err)
	cfg.ProviderOptions = `{"smtp":{"allowPrivateHosts":true}}`
	cfg.SystemEmailCredentials = fmt.Sprintf(`{"host":%q,"port":%q}`, relay.Host, strconv.Itoa(relay.Port))
	cfg.SystemEmailProvider = providers.ID("smtp")
	cfg.SystemEmailFrom = "system@example.com"

	embedded := providerexec.NewRegistry()
	require.NoError(t, embedded.Register(sharedsmtp.New(sharedsmtp.Connection{}, true)))
	remote, err := grpc.NewClient("passthrough:///outage", grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	require.NoError(t, remote.Close())
	router, err := providerexecutor.New(embedded, map[string]providerexec.Executor{"remote": providerexec.NewRemote(remote)},
		providerexecutor.Policy{Now: time.Now, Routes: map[string]string{sharedsmtp.ID: "remote"}})
	require.NoError(t, err)
	injector := app.Container(cfg)
	do.OverrideValue[providerexec.Executor](injector, router)
	t.Cleanup(func() { app.ReportShutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })

	catalog, err := do.Invoke[*messaging.Catalog](injector)
	require.NoError(t, err)
	workspace, err := catalog.BuildEmail("", []byte(`{"address":"workspace@example.com"}`), messaging.Deps{
		Channel: channels.Email,
		AccountAuthorization: messaging.AccountAuthorization{
			Provider: sharedsmtp.ID, SettingsVersion: 1,
			Credentials: map[string]string{"host": relay.Host, "port": strconv.Itoa(relay.Port)},
		},
	})
	require.NoError(t, err)
	msg := messaging.EmailMessage{To: "owner@example.com", Subject: "SMTP test", Text: "Hello", Unsigned: true}
	_, err = workspace.Send(t.Context(), msg)
	// Discovery failed before handover, so only this Workspace send can be retried.
	require.ErrorIs(t, err, messaging.ErrBusy)

	system, err := do.Invoke[app.SystemSender](injector)
	require.NoError(t, err)
	_, err = system.Send(t.Context(), msg)
	require.NoError(t, err)

	capture := new(capturedInbox)
	testInbox, err := catalog.BuildEmail(inbox.ID, []byte("{}"), messaging.Deps{Capturer: capture})
	require.NoError(t, err)
	msg.From = "workspace@example.com"
	receipt, err := testInbox.Send(t.Context(), msg)
	require.NoError(t, err)
	assert.True(t, receipt.DeliveryConfirmed)
	assert.Equal(t, receipt.MessageID, capture.message.MessageID)

	from := lo.Map(relay.Messages(), func(message testhelper.SunkMail, _ int) string {
		return message.Header.Get("From")
	})
	assert.Equal(t, []string{`"sphericon" <system@example.com>`}, from)
}

type capturedInbox struct {
	message messaging.Captured
}

func (i *capturedInbox) Capture(_ context.Context, message messaging.Captured) error {
	i.message = message
	return nil
}
