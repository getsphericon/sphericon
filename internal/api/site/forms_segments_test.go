package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// everyContact is the Condition with no tests, which every Contact matches.
const everyContact = `{"kind":"group","combinator":"and","entries":[]}`

// fakeNewSegmentForm is a valid form of a new Segment of every Contact, its name filled from faker.
func fakeNewSegmentForm(t *testing.T, faker *gofakeit.Faker) *siteapi.CreateSegmentInput {
	t.Helper()
	return &siteapi.CreateSegmentInput{
		Name:      siteapi.Name(faker.ProductName()),
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyContact),
	}
}

// fakeSegmentForm is a valid form of a saved Segment of every Contact, its name filled from faker.
func fakeSegmentForm(t *testing.T, faker *gofakeit.Faker) *siteapi.SiteUpdateSegmentInput {
	t.Helper()
	return &siteapi.SiteUpdateSegmentInput{
		Name:      siteapi.NewOptName(siteapi.Name(faker.ProductName())),
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, everyContact)),
	}
}

// oneLeaf is a Condition of one leaf.
func oneLeaf(t *testing.T, leaf string) siteapi.SegmentConditionInput {
	t.Helper()
	return testhelper.ConditionInput[siteapi.SegmentConditionInput](t, testhelper.GroupOf(t, conditiontree.And, leaf))
}

// previewForm asks for the preview of a Condition of one leaf.
func previewForm(t *testing.T, leaf string) *siteapi.SitePreviewSegmentInput {
	t.Helper()
	return &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(oneLeaf(t, leaf))}
}
