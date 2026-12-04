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

// Two Saves of a Segment made on one revision: the second is a 409 revision_changed, and the
// Condition is the first Save's (ADR 0119).
func TestSiteSegmentSaveOnAStaleRevisionIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.SegmentProPlanID)}
	read, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams(params))
	require.NoError(t, err)
	firstCondition := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"first","operator":"has"}]}`
	secondCondition := `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"second","operator":"has"}]}`

	first, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Revision: siteapi.NewOptRevision(read.Revision), Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, firstCondition)),
	}, params)
	require.NoError(t, err)
	_, err = c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Revision: siteapi.NewOptRevision(read.Revision), Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, secondCondition)),
	}, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, siteapi.ProblemCodeRevisionChanged, refused.Code.Value)
	assert.Equal(t, read.Revision+1, first.Revision)
	stored := env.DB.Segment.GetX(ctx, fixtures.SegmentProPlanID)
	storedCondition := testhelper.Document(t, stored.Condition)
	assert.JSONEq(t, firstCondition, storedCondition)
	assert.EqualValues(t, first.Revision, stored.Revision)
}

// An update that names no revision writes over whatever revision the Segment is at, and the last
// write wins (ADR 0205): one made after a write the console never read goes through.
func TestSiteSegmentUpdateWithoutARevisionWritesOverANewerOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceId: fixtures.AcmeID, ID: idStr(fixtures.SegmentProPlanID)}
	before := env.DB.Segment.GetX(ctx, fixtures.SegmentProPlanID)
	first, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Revision: siteapi.NewOptRevision(siteapi.Revision(before.Revision)), Name: siteapi.NewOptName("First"),
	}, params)
	require.NoError(t, err)

	second, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{Name: siteapi.NewOptName("Second")}, params)

	require.NoError(t, err)
	stored := env.DB.Segment.GetX(ctx, fixtures.SegmentProPlanID)
	assert.Equal(t, "Second", stored.Name)
	assert.Equal(t, first.Revision+1, second.Revision)
	assert.EqualValues(t, second.Revision, stored.Revision)
}
