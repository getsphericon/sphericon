package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The members see the Send cap the platform set on their Workspace (ADR 0067) with the Workspace's sends over
// the last 24 hours, through every Integration: Allowance has three inside the window, two through the default
// Integration and one through the SES one, and an older one outside it. Quota has no cap, which reads null, and
// on an Instance without Send caps a stored value has no effect, so none is shown either.
func TestSiteWorkspacesGetCarriesTheSendCap(t *testing.T) {
	for name, tc := range map[string]struct {
		mode        config.Mode
		email       string
		workspaceID int64
		want        siteapi.NilSendCap
	}{
		"with a cap":                       {config.ModeSaaS, fixtures.AllowanceOwnerEmail, fixtures.AllowanceID, siteapi.NewNilSendCap(siteapi.SendCap{PerDay: 5000, SentLast24h: 3})},
		"without one":                      {config.ModeSaaS, fixtures.QuotaOwnerQuinnEmail, fixtures.QuotaID, siteapi.NilSendCap{Null: true}},
		"on an Instance without Send caps": {config.ModeSelfHosted, fixtures.AllowanceOwnerEmail, fixtures.AllowanceID, siteapi.NilSendCap{Null: true}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(tc.mode))
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteWorkspacesGetParams{WorkspaceID: eid(tc.workspaceID)}

			read, err := owner.SiteWorkspacesGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, read.SendCap)
		})
	}
}
