package hooks_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// An Ingest hook is silent when its Integration sent and no Delivery notice came back. Declared's
// fixtures hold 19 sends at the fixtures' present: the newest is past the 24-hour waiting period a
// second later and the oldest has aged out two seconds after that.

// setupSilence is the env with its clock a duration away from the fixtures' present.
func setupSilence(t *testing.T, away time.Duration) (*testhelper.TestEnv, *testhelper.Clock, time.Time) {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	now := env.FixturesNow().Truncate(time.Second)
	clock.Set(now.Add(away))
	return env, clock, now
}

func TestASilentIngestHookNeedsAttentionWithinItsWindow(t *testing.T) {
	for _, tc := range []struct {
		name string
		away time.Duration
		want []int64
	}{
		{"the newest send is still waited on", -time.Second, []int64{}},
		{"both boundaries are included", 0, []int64{fixtures.IntegrationDeclaredDeliveriesID}},
		{"the oldest send has aged out", time.Second, []int64{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, _, _ := setupSilence(t, tc.away)
			owner := env.SiteActor(t, fixtures.DeclaredOwnerEmail)
			params := siteapi.SiteAttentionGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.DeclaredID)}

			report, err := owner.SiteAttentionGet(t.Context(), params)

			require.NoError(t, err)
			silent := lo.Filter([]int64{
				fixtures.IntegrationDeclaredNoneID, fixtures.IntegrationDeclaredDisabledID,
				fixtures.IntegrationDeclaredSMSID, fixtures.IntegrationDeclaredDeliveriesID,
			}, func(id int64, _ int) bool {
				_, found := testhelper.AttentionItemAbout(report.Items, siteapi.AttentionKindIntegrationSilentIngestHook, id)
				return found
			})
			assert.Equal(t, tc.want, silent)
		})
	}
}

func TestASilentIngestHookIsADegradedItemOnTheExternalAPI(t *testing.T) {
	env, _, _ := setupSilence(t, 0)
	agent := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.DeclaredID, apitokens.ScopeAttentionRead))

	report, err := agent.AttentionGet(t.Context())

	require.NoError(t, err)
	severities := lo.FilterMap(report.Items, func(i externalapi.AttentionItem, _ int) (externalapi.AttentionSeverity, bool) {
		return i.Severity, i.Kind == externalapi.AttentionKindIntegrationSilentIngestHook
	})
	assert.Equal(t, []externalapi.AttentionSeverity{externalapi.AttentionSeverityDegraded}, severities)
}

// silentHook is the Integration reported as one whose Ingest hook fell silent.
var silentHook = []int64{fixtures.IntegrationDeclaredDeliveriesID}

// Only a notice of the Integration's own, within the window, ends its silence.
func TestOnlyItsOwnNewNoticeEndsTheSilenceOfAnIngestHook(t *testing.T) {
	for _, tc := range []struct {
		name, key string
		ago       time.Duration
		silent    []int64
	}{
		{"its own notice", fixtures.IntegrationDeclaredDeliveriesIngestKey, 0, []int64{}},
		{"its own notice of over a week ago", fixtures.IntegrationDeclaredDeliveriesIngestKey, 7*24*time.Hour + time.Second, silentHook},
		{"a notice of another Workspace", fixtures.IntegrationAcmeGenericAIngestKey, 0, silentHook},
		{"a notice of another Integration", fixtures.IntegrationDeclaredComplaintsIngestKey, 0, silentHook},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env, clock, now := setupSilence(t, -tc.ago)

			rec := postFeedback(t, env, tc.key, secretA, failureBody("bounce", "receipt@example.com", false))

			require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
			clock.Set(now)
			items, err := testhelper.Module[*needsattentionreport.UseCase](env).Items(t.Context(), scoped.New(env.DB, fixtures.DeclaredID))
			require.NoError(t, err)
			silent := lo.FilterMap(items, func(i needsattentionreport.Item, _ int) (int64, bool) {
				return i.Subject.ID, i.Kind == needsattentionreport.KindIntegrationSilentIngestHook && i.Subject.ID == fixtures.IntegrationDeclaredDeliveriesID
			})
			assert.Equal(t, tc.silent, silent)
		})
	}
}
