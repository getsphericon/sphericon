package external_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// assertSameAsFrontend reads the same pages of a list on /api and on /ui and holds that each page
// has the same rows in the same order, and that the totals are the same (ADR 0342): both read the
// module's one list. The rows are compared by a label both APIs show; the list of the Workspace the
// test reads has to fill the first page, or the comparison holds nothing.
func assertSameAsFrontend[A, S any](
	t *testing.T,
	api func(page int32) (items []A, totalItems, totalPages int32),
	frontend func(page int32) (items []S, totalItems, totalPages int32),
	apiLabel func(A) string, frontendLabel func(S) string,
) {
	t.Helper()
	firstPage, _, _ := api(1)
	require.NotEmpty(t, firstPage, "the Workspace has rows to compare")
	for _, page := range []int32{1, 2, 3} {
		apiItems, apiTotal, apiPages := api(page)
		frontendItems, frontendTotal, frontendPages := frontend(page)
		assert.Equal(t, lo.Map(frontendItems, func(it S, _ int) string { return frontendLabel(it) }),
			lo.Map(apiItems, func(it A, _ int) string { return apiLabel(it) }), "page %d", page)
		assert.Equal(t, frontendTotal, apiTotal, "page %d", page)
		assert.Equal(t, frontendPages, apiPages, "page %d", page)
	}
}

// Each list that /api pages by number is in the order of the frontend's, with the same totals.
func TestExternalListsAreInTheOrderOfTheFrontend(t *testing.T) {
	env := testhelper.Setup(t)
	frontend := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ws := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	opt, sopt := externalapi.NewOptInt32, siteapi.NewOptInt32

	t.Run("Segments", func(t *testing.T) {
		api := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
		assertSameAsFrontend(t, func(page int32) ([]externalapi.SegmentSummary, int32, int32) {
			got, err := api.SegmentsList(t.Context(), externalapi.SegmentsListParams{Page: opt(page), PageSize: opt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(page int32) ([]siteapi.SiteSegmentListItem, int32, int32) {
			got, err := frontend.SiteSegmentsList(t.Context(), siteapi.SiteSegmentsListParams{WorkspaceID: ws, Page: sopt(page), PageSize: sopt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(it externalapi.SegmentSummary) string { return it.Name }, func(it siteapi.SiteSegmentListItem) string { return it.Name })
	})
	t.Run("Segment versions", func(t *testing.T) {
		api := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
		assertSameAsFrontend(t, func(page int32) ([]externalapi.SegmentVersionResource, int32, int32) {
			got, err := api.SegmentVersionsList(t.Context(), externalapi.SegmentVersionsListParams{SegmentID: entityIDString(fixtures.SegmentProPlanID), Page: opt(page), PageSize: opt(1)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(page int32) ([]siteapi.SegmentVersionResource, int32, int32) {
			got, err := frontend.SiteSegmentVersionsList(t.Context(), siteapi.SiteSegmentVersionsListParams{
				WorkspaceID: ws, SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID), Page: sopt(page), PageSize: sopt(1),
			})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(it externalapi.SegmentVersionResource) string { return strconv.FormatInt(int64(it.Number), 10) },
			func(it siteapi.SegmentVersionResource) string { return strconv.FormatInt(int64(it.Number), 10) })
	})
	t.Run("Templates", func(t *testing.T) {
		api := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
		assertSameAsFrontend(t, func(page int32) ([]externalapi.TemplateSummary, int32, int32) {
			got, err := api.TemplatesList(t.Context(), externalapi.TemplatesListParams{Page: opt(page), PageSize: opt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(page int32) ([]siteapi.SiteEmailTemplateResource, int32, int32) {
			got, err := frontend.SiteTemplatesList(t.Context(), siteapi.SiteTemplatesListParams{WorkspaceID: ws, Page: sopt(page), PageSize: sopt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(it externalapi.TemplateSummary) string { return it.Name }, func(it siteapi.SiteEmailTemplateResource) string { return it.Name })
	})
	t.Run("Topics", func(t *testing.T) {
		api := env.ExternalScoped(t, apitokens.ScopeTopicsRead)
		assertSameAsFrontend(t, func(page int32) ([]externalapi.TopicResource, int32, int32) {
			got, err := api.TopicsList(t.Context(), externalapi.TopicsListParams{Page: opt(page), PageSize: opt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(page int32) ([]siteapi.SiteTopicResource, int32, int32) {
			got, err := frontend.SiteTopicsList(t.Context(), siteapi.SiteTopicsListParams{WorkspaceID: ws, Page: sopt(page), PageSize: sopt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(it externalapi.TopicResource) string { return it.Name }, func(it siteapi.SiteTopicResource) string { return it.Name })
	})
	t.Run("Captured messages", func(t *testing.T) {
		api := env.ExternalScoped(t, apitokens.ScopeCapturedMessagesRead)
		assertSameAsFrontend(t, func(page int32) ([]externalapi.CapturedMessageSummary, int32, int32) {
			got, err := api.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{Page: opt(page), PageSize: opt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(page int32) ([]siteapi.SiteCapturedMessageSummary, int32, int32) {
			got, err := frontend.SiteCapturedMessagesList(t.Context(), siteapi.SiteCapturedMessagesListParams{WorkspaceID: ws, Page: sopt(page), PageSize: sopt(2)})
			require.NoError(t, err)
			return got.Items, got.TotalItems, got.TotalPages
		}, func(it externalapi.CapturedMessageSummary) string { return it.Recipient + "|" + it.Subject },
			func(it siteapi.SiteCapturedMessageSummary) string { return it.Recipient + "|" + it.Subject })
	})
}
