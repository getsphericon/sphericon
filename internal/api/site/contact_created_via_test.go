package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func TestSiteContactsCreateRecordsAContactCreatedByHand(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteContactsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewContactForm(gofakeit.New(1))

	created, err := john.SiteContactsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored, err := env.Unscoped.Contact.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.Equal(t, createdvia.Manual, stored.CreatedVia)
}

// A Condition tests how a Contact was created on the property createdVia of contact.created. Nora was created by hand.
func TestSiteSegmentsPreviewTestsWhatAContactWasCreatedVia(t *testing.T) {
	for via, want := range map[string]int32{"manual": 1, "api": 0} {
		t.Run(via, func(t *testing.T) {
			env := testhelper.Setup(t)
			rhea := env.SiteActor(t, fixtures.ContactRecordsOwnerRheaEmail)
			params := siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.ContactRecordsID)}
			condition := `{"kind":"group","combinator":"and","entries":[{"kind":"attribute","attribute":"email","test":{"kind":"text","operator":"eq","value":"` + fixtures.ContactRecordsNoraEmail + `"}},` +
				`{"kind":"event","selection":{"kind":"system","action":"contact.created","channels":[]},"operator":"atLeast","times":1,"filter":{"kind":"group","combinator":"and","entries":[` +
				`{"kind":"property","key":"createdVia","test":{"kind":"text","operator":"eq","value":"` + via + `"}}]}}]}`
			form := &siteapi.SitePreviewSegmentInput{
				Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, condition)),
			}

			preview, err := rhea.SiteSegmentsPreview(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, want, preview.Count)
		})
	}
}
