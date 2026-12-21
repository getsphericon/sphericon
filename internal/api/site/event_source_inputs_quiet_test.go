package site_test

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestNeedsAttentionTracksEveryEventSourceInputIndependently(t *testing.T) {
	env, clock, _ := setupQuiet(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.HushedOwnerEmail)
	workspaceID := hushed()
	website := testhelper.EID[siteapi.EntityID](fixtures.EventSourceHushedSegmentDefaultID)
	key, err := owner.SiteEventSourcesAddInput(ctx, &siteapi.SiteCreateEventSourceInput{Name: "Backend"},
		siteapi.SiteEventSourcesAddInputParams{WorkspaceID: workspaceID, Platform: "segment"})
	require.NoError(t, err)
	backend := key.Resource.InputID
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default"})

	// test writes: deliveries a minute apart align the two inputs' clocks (a delivery within a
	// minute of the last leaves the moment as it was, ADR 0326), then advance only Website's.
	postEventSourceInput(t, env, key.Key, fmt.Sprintf(backfillCall, "backend-first"), http.StatusOK)
	clock.Advance(time.Minute)
	delivered := clock.Now()
	postEventSourceInput(t, env, key.Key, fmt.Sprintf(backfillCall, "backend-backfill"), http.StatusOK)
	postToSegment(t, env, trackCall, "website-initial", http.StatusOK)

	clock.Set(delivered.Add(24*time.Hour - time.Second))
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{})
	clock.Advance(time.Second)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default", backend: "Backend"})
	clock.Advance(time.Second)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default", backend: "Backend"})

	_, err = owner.SiteEventSourcesUpdate(ctx, &siteapi.SiteUpdateEventSourceInput{Name: "Orders"},
		siteapi.SiteEventSourcesUpdateParams{WorkspaceID: workspaceID, InputID: backend})
	require.NoError(t, err)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default", backend: "Orders"})
	postToSegment(t, env, trackCall, "website-busy", http.StatusOK)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{backend: "Orders"})

	require.NoError(t, owner.SiteEventSourcesDisable(ctx, siteapi.SiteEventSourcesDisableParams{
		WorkspaceID: workspaceID, InputID: backend,
	}))
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{})
	require.NoError(t, owner.SiteEventSourcesEnable(ctx, siteapi.SiteEventSourcesEnableParams{
		WorkspaceID: workspaceID, InputID: backend,
	}))
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{backend: "Orders"})

	require.NoError(t, owner.SiteEventSourcesArchive(ctx, siteapi.SiteEventSourcesArchiveParams{
		WorkspaceID: workspaceID, InputID: backend,
	}))
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{})
	require.NoError(t, owner.SiteEventSourcesUnarchive(ctx, siteapi.SiteEventSourcesUnarchiveParams{
		WorkspaceID: workspaceID, InputID: backend,
	}))
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{})
	_, err = owner.SiteEventSourcesCreateKey(ctx, siteapi.SiteEventSourcesCreateKeyParams{
		WorkspaceID: workspaceID, InputID: backend,
	})
	require.NoError(t, err)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{backend: "Orders"})

	for _, age := range []time.Duration{7*24*time.Hour - time.Second, 7 * 24 * time.Hour} {
		clock.Set(delivered.Add(age))
		assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default", backend: "Orders"})
	}
	clock.Advance(time.Second)
	assertQuietInputNames(t, env, map[siteapi.EntityID]string{website: "Default"})
}

// assertQuietInputNames checks the same inputs, names and delivery times on both HTTP surfaces.
func assertQuietInputNames(t *testing.T, env *testhelper.TestEnv, want map[siteapi.EntityID]string) {
	t.Helper()
	type input struct {
		ID       string
		SourceID string
		Platform string
		Name     string
		Since    time.Time
	}
	siteItems := quietSources(t, env)
	site := lo.Map(siteItems, func(it quietItem, _ int) input {
		assert.Equal(t, siteapi.AttentionSeverityDegraded, it.Severity)
		return input{string(it.Source.InputID), string(it.Source.ID), it.Source.Platform, it.Source.InputName, it.Since}
	})
	bearer := env.ScopedBearerFor(t, fixtures.HushedID, apitokens.ScopeAttentionRead)
	report, err := env.ExternalWithToken(t, bearer).AttentionGet(t.Context())
	require.NoError(t, err)
	external := lo.FilterMap(report.Items, func(it externalapi.AttentionItem, _ int) (input, bool) {
		if it.Kind != externalapi.AttentionKindEventSourceQuiet {
			return input{}, false
		}
		subject, ok := it.Object.Value.OneOf.GetAttentionEventSourceObject()
		assert.True(t, ok)
		assert.Equal(t, externalapi.AttentionSeverityDegraded, it.Severity)
		return input{string(subject.InputID), string(subject.ID), subject.Platform, subject.InputName, time.Time(it.Since.Value).UTC()}, true
	})
	assert.ElementsMatch(t, site, external)
	names := lo.SliceToMap(siteItems, func(it quietItem) (siteapi.EntityID, string) {
		return it.Source.InputID, it.Source.InputName
	})
	assert.Equal(t, want, names)
}
