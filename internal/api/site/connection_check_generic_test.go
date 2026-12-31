package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The check calls the adapter of a Provider the app has never heard of the way it calls any other,
// and reports what it found as a code and the property it concerns (ADR 0319).
func TestSiteConnectionsCheckReportsAMadeUpProvidersWarningAsACodeAndProperty(t *testing.T) {
	for name, tc := range map[string]struct {
		account  int64
		warnings []siteapi.SenderWarning
	}{
		"a key it warns of": {fixtures.ConnectionHarborWarnedID, []siteapi.SenderWarning{{Code: siteapi.SenderWarningCodeSettingNotFound, Property: "apiKey"}}},
		"a clean account":   {fixtures.ConnectionHarborMailID, []siteapi.SenderWarning{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithProviderExecutor(testhelper.FixtureSendingExecutor(t)))
			owner := env.SiteActor(t, fixtures.HarborOwnerEmail)
			params := siteapi.SiteConnectionsCheckParams{WorkspaceID: eid(fixtures.HarborID), ConnectionID: eid(tc.account)}

			report, err := owner.SiteConnectionsCheck(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.ConnectionCheckStateAvailable, report.Access)
			assert.Equal(t, tc.warnings, report.Warnings)
			assert.Contains(t, report.Features, siteapi.ConnectionFeatureCheck{
				Capability: siteapi.ProviderCapabilityEmailSend, Availability: siteapi.ConnectionCheckStateAvailable,
			})
		})
	}
}
