package site_test

import (
	"testing"
	"time"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The summary of an Event source counts its inputs but the archived ones. An input that is
// quiet or has no Key asks for attention while it is on, next to one that received lately too, and a source whose every input is paused is off.
func TestSiteDataSourcesSummarizeTheInputsOfAnEventSource(t *testing.T) {
	type summary struct {
		connections, enabled, attention int32
		disabled                        bool
	}
	for name, tc := range map[string]struct {
		owner       string
		workspaceID int64
		want        summary
		last        time.Duration
	}{
		"a quiet input and one without a Key beside a recent one": {fixtures.EventInputsOwnerEmail, fixtures.EventInputsID, summary{connections: 7, enabled: 5, attention: 2}, 2 * time.Hour},
		"inputs quiet for longer than the notice stays":           {fixtures.HushedOwnerEmail, fixtures.HushedID, summary{connections: 3, enabled: 3, attention: 2}, 3 * 24 * time.Hour},
		"every input paused, one archived later":                  {fixtures.TidewaterOwnerEmail, fixtures.TidewaterID, summary{connections: 1, disabled: true}, 3 * 24 * time.Hour},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.SetupAtFixturesNow(t)
			owner := env.SiteActor(t, tc.owner)

			rows, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: eid(tc.workspaceID)})

			require.NoError(t, err)
			segment, found := lo.Find(rows, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == "segment" })
			require.True(t, found)
			assert.Equal(t, tc.want, summary{segment.ConnectionCount, segment.EnabledCount, segment.AttentionCount, segment.Disabled})
			assert.WithinDuration(t, env.FixturesNow().Add(-tc.last), time.Time(segment.LastActivityAt.Value), time.Second)
		})
	}
}

func dataSourceProviderID(summary siteapi.SiteDataSourceSummary, _ int) string {
	return summary.ProviderID
}

// An ad service shows Ad audiences while one is on, and nothing while none is.
func TestSiteDataSourcesSayAdAudiencesOnlyWhileOneIsOn(t *testing.T) {
	for name, tc := range map[string]struct {
		owner       string
		workspaceID int64
		want        []siteapi.ServiceUse
	}{
		"one is on":             {fixtures.AdreachOwnerRoseEmail, fixtures.AdreachID, []siteapi.ServiceUse{siteapi.ServiceUseAdAudiences}},
		"its one is turned off": {fixtures.TidewaterOwnerEmail, fixtures.TidewaterID, []siteapi.ServiceUse{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider((&integrationstest.AdPlatform{}).Provider()))
			owner := env.SiteActor(t, tc.owner)

			rows, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: eid(tc.workspaceID)})

			require.NoError(t, err)
			platform, found := lo.Find(rows, func(s siteapi.SiteDataSourceSummary) bool { return s.ProviderID == integrationstest.AdPlatformID })
			require.True(t, found)
			assert.Equal(t, tc.want, platform.Uses)
		})
	}
}

// A desk whose callbacks nobody can verify yet waits for its settings: it is off and asks for no attention.
func TestSiteDataSourcesCountTheDesksThatNeedSetup(t *testing.T) {
	type summary struct {
		connections, enabled, attention, needsSetup int32
		disabled                                    bool
	}
	for name, tc := range map[string]struct {
		owner       string
		workspaceID int64
		want        summary
	}{
		"without settings": {fixtures.DoorbellOwnerEmail, fixtures.DoorbellID, summary{connections: 1, needsSetup: 1, disabled: true}},
		"with settings":    {fixtures.LetterboxOwnerEmail, fixtures.LetterboxID, summary{connections: 2, enabled: 2}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithEmbeddedProvider(integrationstest.SupportDesk{}.Provider()))
			owner := env.SiteActor(t, tc.owner)

			rows, err := owner.SiteDataSourcesList(t.Context(), siteapi.SiteDataSourcesListParams{WorkspaceID: eid(tc.workspaceID)})

			require.NoError(t, err)
			desk, found := lo.Find(rows, func(s siteapi.SiteDataSourceSummary) bool {
				return s.ProviderID == integrationstest.SupportDeskProviderID
			})
			require.True(t, found)
			assert.Equal(t, tc.want, summary{desk.ConnectionCount, desk.EnabledCount, desk.AttentionCount, desk.NeedsSetupCount, desk.Disabled})
		})
	}
}
