package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		{"at the top", func(body map[string]any) { body["segment_id"] = "x" }, "/segment_id"},
		{"in the content", func(body map[string]any) {
			body["content"].(map[string]any)["subjct"] = "Hello"
		}, "/content/subjct"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			c := env.SiteActor(t, fixtures.OwnerJohnEmail)
			edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, testhelper.EditBody(tc.edit))
			list := siteapi.SiteBroadcastsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
			before, err := c.SiteBroadcastsList(ctx, list)
			require.NoError(t, err)

			_, err = edited.SiteEmailBroadcastsCreate(ctx, &siteapi.SiteCreateEmailBroadcastInput{
				Name:      "Typo",
				Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hello")}),
				SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
			}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
			after, listErr := c.SiteBroadcastsList(ctx, list)

			require.NoError(t, listErr)
			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			reasons := testhelper.FieldDetails(refused.Errors)[tc.path]
			assert.Equal(t, []string{unknownProperty}, reasons)
			assert.Equal(t, before.TotalItems, after.TotalItems, "a refused create stores nothing")
		})
	}
}

// A value of the wrong type gets the same answer, under its own path, with the decoder's reason.
func TestSiteBroadcastRefusesAValueOfTheWrongTypeByItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, testhelper.EditBody(func(body map[string]any) {
		body["content"].(map[string]any)["subject"] = 3
	}))

	_, err := c.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name:      "Wrong type",
		Content:   testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{Subject: siteapi.NewOptString("Hello")}),
		SegmentId: siteapi.NewOptEntityId(testhelper.EID[siteapi.EntityId](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/content/subject")
}

// A property nested in a Condition's leaf, an item of its entries, is refused by its path, and no
// Segment is stored.
func TestSiteSegmentRefusesAnUnknownPropertyOfAnEntryOfItsCondition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	edited := env.SiteActorVia(t, fixtures.OwnerJohnEmail, testhelper.EditBody(func(body map[string]any) {
		entries := body["condition"].(map[string]any)["entries"].([]any)
		entries[0].(map[string]any)["bogus"] = true
	}))
	list := siteapi.SiteSegmentsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	before, err := c.SiteSegmentsList(ctx, list)
	require.NoError(t, err)

	_, err = edited.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "Pros",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	after, listErr := c.SiteSegmentsList(ctx, list)

	require.NoError(t, listErr)
	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	reasons := testhelper.FieldDetails(refused.Errors)["/condition/entries/0/bogus"]
	assert.Equal(t, []string{unknownProperty}, reasons)
	assert.Equal(t, before.TotalItems, after.TotalItems, "a refused create stores nothing")
}
