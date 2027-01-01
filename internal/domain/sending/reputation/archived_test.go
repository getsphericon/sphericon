package reputation_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An archived Sending domain still has its rates: archiving never changes past figures.
func TestRatesIncludeArchivedDomains(t *testing.T) {
	env := testhelper.Setup(t)
	rates, err := ratesOf(1).Rates(t.Context(), scoped.New(env.DB, fixtures.AcmeID), reputation.Trailing(7*day, time.Now()))
	require.NoError(t, err)

	byName := byDomain(t, rates)
	_, listed := byName[fixtures.SendingDomainArchivedDomain]
	assert.True(t, listed, "the archived domain keeps its rates")
}
