package site_test

import (
	"encoding/json"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// fakeNewSplitTestForm is a valid form of a new SMS Split test of two Variants, filled from faker. It
// names no settings of the test.
func fakeNewSplitTestForm(faker *gofakeit.Faker) *siteapi.SiteCreateSMSBroadcastInput {
	return &siteapi.SiteCreateSMSBroadcastInput{
		Name: siteapi.Name(faker.ProductName()),
		Variants: []siteapi.SMSBroadcastVariantInput{
			{Channel: siteapi.SMSBroadcastVariantInputChannelSMS, Text: siteapi.NewOptString(faker.ProductName())},
			{Channel: siteapi.SMSBroadcastVariantInputChannelSMS, Text: siteapi.NewOptString(faker.ProductName())},
		},
	}
}

// storedDraftForm is the form of BroadcastDraft as the fixtures store it: what its editor sends back
// when nothing was changed.
func storedDraftForm(faker *gofakeit.Faker) *siteapi.SiteUpdateEmailBroadcastInput {
	form := fakeBroadcastForm(faker)
	form.Name = fixtures.BroadcastDraftName
	form.IntegrationID = siteapi.NilEntityID{Null: true}
	form.Variants[0].ID = siteapi.NewOptEntityID(eid(fixtures.BroadcastDraftID))
	form.Variants[0].Subject = draftSubject
	form.Variants[0].FromName = "CodeBasics"
	return form
}

// draftSubject is the subject of BroadcastDraft in the fixtures.
const draftSubject = "A summer treat is coming \U0001F31E"

// decodedDocument is a document's blocks as values: the database writes the JSON of a document in its own
// order and spacing, so two documents are compared by what they hold.
func decodedDocument(t *testing.T, doc []siteapi.EmailBlock) []map[string]any {
	t.Helper()
	raw, err := json.Marshal(doc)
	require.NoError(t, err)
	var blocks []map[string]any
	require.NoError(t, json.Unmarshal(raw, &blocks))
	return blocks
}
