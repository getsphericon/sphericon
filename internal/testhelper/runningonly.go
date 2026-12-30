package testhelper

import (
	"context"
	"testing"
	"time"

	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

// listing is an executor that declares a manifest and answers nothing else.
type listing struct {
	integrationexecutor.Registry

	manifest *v1.ProviderManifest
}

func (l *listing) ListProviders(context.Context) ([]*v1.ProviderManifest, error) {
	return []*v1.ProviderManifest{l.manifest}, nil
}

// RunningOnly are the Providers of an Instance that runs the one of manifest.
func RunningOnly(tb testing.TB, manifest *v1.ProviderManifest) providerexecutor.Providers {
	tb.Helper()
	router, err := providerexecutor.New(&listing{manifest: manifest}, nil, providerexecutor.Policy{Now: time.Now, CheckCompatibility: connections.CheckManifest})
	require.NoError(tb, err)
	return router
}
