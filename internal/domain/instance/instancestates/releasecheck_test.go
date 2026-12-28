package instancestates_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

type fixedSource struct {
	version string
	err     error
}

func (s fixedSource) LatestRelease(context.Context) (string, error) { return s.version, s.err }

func releases(t *testing.T, running string, src instancestates.ReleaseSource) *instancestates.Releases {
	t.Helper()
	env := testhelper.Setup(t)
	return instancestates.NewReleases(env.Unscoped, instancestates.Environment{ReleaseCheck: true, Build: buildinfo.Info{Version: running}}, time.Now,
		src, slog.New(slog.DiscardHandler))
}

func TestAnUnreachableSourceDoesNotFailTheCheck(t *testing.T) {
	mod := releases(t, "0.1.0", fixedSource{err: errors.New("connection refused")})

	require.NoError(t, mod.CheckRelease(t.Context()))
}

func TestLatestReleaseReadsTheCachedResultWithoutAskingTheSource(t *testing.T) {
	mod := releases(t, "0.1.0", fixedSource{version: "0.2.0"})
	empty, err := mod.LatestRelease(t.Context())
	require.NoError(t, err)
	assert.Empty(t, empty)

	require.NoError(t, mod.CheckRelease(t.Context()))
	latest, err := mod.LatestRelease(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "0.2.0", latest)
}
