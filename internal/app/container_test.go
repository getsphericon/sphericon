package app_test

import (
	"context"
	"strings"
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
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
	t.Cleanup(func() { cleanup.Shutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })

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
	t.Cleanup(func() { cleanup.Shutdown(injector.ShutdownWithContext(context.WithoutCancel(t.Context()))) })
	return injector
}
