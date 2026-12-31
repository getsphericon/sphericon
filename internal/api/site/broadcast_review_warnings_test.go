package site_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// draftWarnings is what the review of Acme's draft warns of, the same on the frontend's API and on
// /api, and so over MCP (ADR 0272).
const draftWarnings = `[
	{
		"code": "content",
		"message": "the message has no {{ unsubscribe_url }}: the send will add an unsubscribe line",
		"finding": {
			"code": "missing_unsubscribe_url", "element": "body",
			"message": "the message has no {{ unsubscribe_url }}: the send will add an unsubscribe line"
		},
		"figures": {}
	},
	{
		"code": "content",
		"message": "the message has no {{ postal_address }} or {{ postal_address_line }}: the send will add the Postal address",
		"finding": {
			"code": "missing_postal_address", "element": "body",
			"message": "the message has no {{ postal_address }} or {{ postal_address_line }}: the send will add the Postal address"
		},
		"figures": {}
	}
]`

func TestTheReviewServesItsWarningsToTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteBroadcastsReviewParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastID: eid(fixtures.BroadcastDraftID)}

	review, err := john.SiteBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	warnings, err := json.Marshal(review.Warnings)
	require.NoError(t, err)
	assert.JSONEq(t, draftWarnings, string(warnings))
}

func TestTheReviewServesTheSameWarningsToTheExternalAPI(t *testing.T) {
	env := testhelper.Setup(t)
	client := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
	params := externalapi.EmailBroadcastsReviewParams{BroadcastID: testhelper.EID[externalapi.EntityID](fixtures.BroadcastDraftID)}

	review, err := client.EmailBroadcastsReview(t.Context(), params)

	require.NoError(t, err)
	warnings, err := json.Marshal(review.Warnings)
	require.NoError(t, err)
	assert.JSONEq(t, draftWarnings, string(warnings))
}
