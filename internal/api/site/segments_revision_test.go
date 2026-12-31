package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Two Saves of a Segment made on one revision: the revision is not compared, so the second is written
// over the first, and the Condition is the second Save's (ADR 0205).
func TestSiteSegmentSavesOnOneRevisionAreBothWritten(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentProPlanID)}
	read, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams(params))
	require.NoError(t, err)
	firstCondition := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"first","operator":"has"}]}`
	secondCondition := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"second","operator":"has"}]}`

	first, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Revision: asRead(read.Revision), Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, firstCondition)),
	}, params)
	require.NoError(t, err)
	second, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Revision: asRead(read.Revision), Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, secondCondition)),
	}, params)

	require.NoError(t, err)
	assert.Equal(t, read.Revision+1, first.Revision)
	stored := env.Unscoped.Segment.GetX(ctx, fixtures.SegmentProPlanID)
	storedCondition := testhelper.Document(t, stored.Condition)
	assert.JSONEq(t, secondCondition, storedCondition)
	assert.EqualValues(t, second.Revision, stored.Revision)
}

// An update that names no revision writes over whatever revision the Segment is at, and the last
// write wins (ADR 0205): one made after a write the frontend never read goes through.
func TestSiteSegmentUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentProPlanID)}
	first, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("First")}, params)
	require.NoError(t, err)

	second, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.Unscoped.Segment.GetX(ctx, fixtures.SegmentProPlanID)
	assert.Equal(t, "Second", stored.Name)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}
