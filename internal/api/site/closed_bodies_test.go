package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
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
	for name, tc := range map[string]struct {
		edit func(body map[string]any)
		path string
	}{
		"at the top": {func(body map[string]any) { body["segment_id"] = "x" }, "segment_id"},
		"in the Variant": {func(body map[string]any) {
			body["variants"].([]any)[0].(map[string]any)["subjct"] = "Hello"
		}, "variants[0].subjct"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(tc.edit)))
			params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewBroadcastForm(gofakeit.New(1))

			_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

			refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, unknownProperty, refusal.Fields[tc.path])
			assert.False(t, refusal.Form.Set, "the field message is the user-facing refusal")
			stored := scoped.New(env.DB, fixtures.AcmeID).Broadcast().Query().Where(broadcast.Name(string(form.Name))).IDsX(t.Context())
			assert.Empty(t, stored, "a refused create stores nothing")
		})
	}
}

// A value of the wrong type gets the same answer, under its own path, with a user-facing reason.
func TestSiteBroadcastRefusesAValueOfTheWrongTypeByItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["variants"].([]any)[0].(map[string]any)["subject"] = 3
	})))
	params := siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewBroadcastForm(gofakeit.New(1))

	_, err := john.SiteEmailBroadcastsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "invalid value type", refusal.Fields["variants[0].subject"])
}

// A property nested in a Condition's leaf, an item of its entries, is refused by its path, and no
// Segment is stored.
func TestSiteSegmentRefusesAnUnknownPropertyOfAnEntryOfItsCondition(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		entries := body["condition"].(map[string]any)["entries"].([]any)
		entries[0].(map[string]any)["bogus"] = true
	})))
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Condition = testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`)

	_, err := john.SiteSegmentsCreate(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, unknownProperty, refusal.Fields["condition.entries[0].bogus"])
	stored := scoped.New(env.DB, fixtures.AcmeID).Segment().Query().Where(segment.Name(string(form.Name))).IDsX(t.Context())
	assert.Empty(t, stored, "a refused create stores nothing")
}
