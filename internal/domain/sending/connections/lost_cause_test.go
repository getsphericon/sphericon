package connections_test

import (
	"context"
	"testing"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// leftExecutor answers a translation as an executor whose caller left.
type leftExecutor struct{ providerexecutor.Providers }

func (leftExecutor) MigrateSettings(ctx context.Context, _ *v1.MigrateSettingsRequest) (*v1.MigrateSettingsResponse, error) {
	return nil, ctx.Err()
}

func TestATranslationItsCallerDidNotWaitForSaysSo(t *testing.T) {
	module := connections.New(connections.Deps{Executor: leftExecutor{}})
	manifest := integrationstest.NewVersionedMail(2).Provider().Manifest
	ctx, leave := context.WithCancel(t.Context())
	leave()

	_, err := module.TranslateSettings(ctx, connections.TranslateSettingsInput{Target: connections.SettingsTarget{Manifest: manifest}, From: 1})

	require.ErrorIs(t, err, connections.ErrVerificationUnavailable)
	require.ErrorIs(t, err, context.Canceled)
}

func TestAPreviewItsMemberDidNotWaitForSaysSo(t *testing.T) {
	f := setupFeed(t, "embedded", time.Hour)
	ctx, leave := context.WithCancel(t.Context())
	defer leave()
	f.feed.beforeImportPage = leave

	_, err := testhelper.Module[*connections.Module](f.env).PreviewCustomerImport(ctx, f.member(), f.stream(integrationstest.ChangingFeedPeople),
		connections.CustomerPreviewInput{SyncMode: "all"})

	require.ErrorIs(t, err, context.Canceled)
	require.ErrorContains(t, err, "import stream unavailable")
}
