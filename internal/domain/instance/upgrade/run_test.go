package upgrade_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/instance/upgrade"
	"github.com/getsphericon/sphericon/internal/infra/releasehost/releasehosttest"
)

func TestCheckSucceedsWhenTheInstanceIsCurrent(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir(), releasehosttest.Published{Tag: "v0.2.0"})
	latest, err := upgrade.New(gh, upgrade.Seams{}).CheckLatest(t.Context(), "v0.2.0")

	require.NoError(t, err)
	assert.Equal(t, upgrade.Latest{Release: "0.2.0", Running: "v0.2.0"}, latest)
}

func TestCheckSignalsANewerRelease(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir(), releasehosttest.Published{Tag: "v0.3.0"})
	latest, err := upgrade.New(gh, upgrade.Seams{}).CheckLatest(t.Context(), "v0.2.0")

	require.NoError(t, err)
	assert.Equal(t, upgrade.Latest{Release: "0.3.0", Running: "v0.2.0", Newer: true}, latest)
}

func TestCheckIsCurrentWhenTheInstanceIsAheadOfTheLatest(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir(), releasehosttest.Published{Tag: "v0.1.0"})

	latest, err := upgrade.New(gh, upgrade.Seams{}).CheckLatest(t.Context(), "v0.2.0")

	require.NoError(t, err)
	assert.False(t, latest.Newer)
}

func TestCheckFailsWhenGitHubDoes(t *testing.T) {
	gh := releasehosttest.New(t, t.TempDir())

	_, err := upgrade.New(gh, upgrade.Seams{}).CheckLatest(t.Context(), "v0.2.0")

	require.ErrorContains(t, err, "releases/latest: 404")
}

// A check changes nothing, so it takes none of the options of an install (the command refuses
// --from and --restart, which choose the Upgrader's seams, the same way).
func TestCheckRefusesTheOptionsOfAnInstall(t *testing.T) {
	for _, r := range []upgrade.Request{
		{Check: true, Version: "v0.2.0"},
		{Check: true, Yes: true},
	} {
		_, err := drain(with(upgrade.Seams{}).Run(t.Context(), r))

		require.EqualError(t, err, upgrade.Usage, "%+v", r)
	}
}
