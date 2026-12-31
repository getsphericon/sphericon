package site_test

import (
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/go-faster/jx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The revision a save names is not compared, so a save made on a Segment that has changed since it was
// read is written over the change, and the last write wins (ADR 0205). One that names no revision is
// written the same. SegmentRenewalAudience is at revision 2.
func TestSiteSegmentSaveWritesOverANewerRevision(t *testing.T) {
	for name, revision := range map[string]jx.Raw{
		"naming the revision it read": asRead(siteapi.Revision(1)),
		"naming none":                 nil,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentRenewalAudienceID)}
			form := fakeSegmentForm(t, gofakeit.New(1))
			form.Revision = revision
			form.Name = siteapi.NewOptName("Second")
			form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, taggedVip))

			second, err := john.SiteSegmentsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, "Second", second.Name)
			assert.Equal(t, siteapi.Revision(3), second.Revision)
			condition := testhelper.JSONOf(t, &second.Condition)
			assert.JSONEq(t, taggedVip, condition)
		})
	}
}
