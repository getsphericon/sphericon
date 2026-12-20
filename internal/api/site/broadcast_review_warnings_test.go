package site_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The console's API, /api and so MCP answer the same warnings for one draft (ADR 0272).
func TestTheReviewServesTheSameWarningsOnBothSurfaces(t *testing.T) {
	env := testhelper.Setup(t)
	id := int64(fixtures.BroadcastDraftID)

	site := reviewOf(t, env, id)
	api, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).BroadcastsReview(t.Context(), externalapi.BroadcastsReviewParams{BroadcastId: testhelper.EID[externalapi.EntityId](id)})
	require.NoError(t, err)

	require.NotEmpty(t, site.Warnings, "the draft's message has a Content check to warn of")
	siteJSON, err := json.Marshal(site.Warnings)
	require.NoError(t, err)
	apiJSON, err := json.Marshal(api.Warnings)
	require.NoError(t, err)
	assert.JSONEq(t, string(apiJSON), string(siteJSON))
}
