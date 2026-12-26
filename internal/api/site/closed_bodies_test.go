package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/segment"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// unknownProperty is the field error of a property the contract does not declare.
const unknownProperty = "unknown property: the contract does not declare it"

// A request body is a closed object at every depth (ADR 0148): a property the contract does not
// declare is a 400 naming its path, and the refused create stores nothing.
func TestSiteBroadcastRefusesAPropertyTheContractDoesNotDeclare(t *testing.T) {
	cases := []struct {
		name string
		edit func(body map[string]any)
		path string
	}{
		{"at the top", func(body map[string]any) { body["segment_id"] = "x" }, "segment_id"},
		{"in the Variant", func(body map[string]any) {
			body["variants"].([]any)[0].(map[string]any)["subjct"] = "Hello"
		}, "variants[0].subjct"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(tc.edit)))

			_, err := edited.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
				Name:      "Typo",
				Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hello")}),
				SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
			}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
			stored, existsErr := env.DB.Scoped(fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name("Typo")).Exist(ctx)

			require.NoError(t, existsErr)
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			reasons := map[string]string(refused.Fields)[tc.path]
			assert.Equal(t, unknownProperty, reasons)
			assert.False(t, refused.Form.Set, "the field message is the user-facing refusal")
			assert.False(t, stored, "a refused create stores nothing")
		})
	}
}

// A value of the wrong type gets the same answer, under its own path, with a user-facing reason.
func TestSiteBroadcastRefusesAValueOfTheWrongTypeByItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["variants"].([]any)[0].(map[string]any)["subject"] = 3
	})))

	_, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Wrong type",
		Variants:  testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{Subject: siteapi.NewOptString("Hello")}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "invalid value type", refused.Fields["variants[0].subject"])
}

// A property nested in a Condition's leaf, an item of its entries, is refused by its path, and no
// Segment is stored.
func TestSiteSegmentRefusesAnUnknownPropertyOfAnEntryOfItsCondition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		entries := body["condition"].(map[string]any)["entries"].([]any)
		entries[0].(map[string]any)["bogus"] = true
	})))

	_, err := edited.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Pros",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	stored, existsErr := env.DB.Scoped(fixtures.AcmeID).Segment().Query().Where(segment.Name("Pros")).Exist(ctx)

	require.NoError(t, existsErr)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	reasons := map[string]string(refused.Fields)["condition.entries[0].bogus"]
	assert.Equal(t, unknownProperty, reasons)
	assert.False(t, stored, "a refused create stores nothing")
}
