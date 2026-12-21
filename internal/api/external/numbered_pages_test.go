package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// numberedList is a page of any list /api reads by number (ADR 0342): the generated named page of
// each resource has these getters.
type numberedList[T any] interface {
	GetItems() []T
	GetTotalItems() int32
	GetTotalPages() int32
}

// assertPagedByNumber reads a list whole (a page of 100) and then a page of one at a time, and holds
// that the whole list is exactly the rows the caller names, in the order the list serves them, with
// their count as its totals; that the pages of one are the whole list in the same order, no row
// skipped or repeated; and that a page past the end is empty with the same totals. The rows are the
// fixture rows of the Workspace the test reads (SxCursor), which no other test adds to. A resource
// that pages by number calls it with a fetch of its list and the ids of the rows it holds there.
func assertPagedByNumber[T any, L numberedList[T]](t *testing.T, fetch func(page, pageSize int32) (L, error), id func(T) externalapi.EntityID, want ...int64) {
	t.Helper()
	wantIDs := lo.Map(want, func(n int64, _ int) externalapi.EntityID { return entityIDString(n) })
	idsOf := func(items []T) []externalapi.EntityID {
		return lo.Map(items, func(it T, _ int) externalapi.EntityID { return id(it) })
	}
	read := func(page, pageSize int32) L {
		got, err := fetch(page, pageSize)
		require.NoError(t, err)
		return got
	}
	total := int32(len(want))

	whole := read(1, 100)
	assert.Equal(t, wantIDs, idsOf(whole.GetItems()), "the whole list is the named rows, in one page")
	assert.Equal(t, total, whole.GetTotalItems())
	assert.Equal(t, int32(1), whole.GetTotalPages())

	var paged [][]externalapi.EntityID
	for page := int32(1); page <= total; page++ {
		got := read(page, 1)
		paged = append(paged, idsOf(got.GetItems()))
		assert.Equal(t, total, got.GetTotalItems(), "every page carries the totals of the list")
		assert.Equal(t, total, got.GetTotalPages(), "a page of one for each row")
	}
	assert.Equal(t, lo.Chunk(wantIDs, 1), paged, "a page of one for each row, in the order of the whole list")

	past := read(total+1, 1)
	assert.Empty(t, past.GetItems(), "a page past the end is empty")
	assert.Equal(t, total, past.GetTotalItems(), "and carries the totals")
	assert.Equal(t, total, past.GetTotalPages())
}

func TestExternalListsPageByNumberWithNoRowSkippedOrRepeated(t *testing.T) {
	env := testhelper.Setup(t)
	t.Run("Tags of the Workspace", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.TagPage, error) {
			return c.TagsList(t.Context(), externalapi.TagsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.TagResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTagAID, fixtures.SxCursorTagBID, fixtures.SxCursorTagCID)
	})
	t.Run("Audit entries, newest first", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAuditRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.AuditEntryPage, error) {
			return c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.AuditEntryResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorAuditBID, fixtures.SxCursorAuditAID)
	})
	t.Run("Segments", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeSegmentsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.SegmentPage, error) {
			return c.SegmentsList(t.Context(), externalapi.SegmentsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.SegmentResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSegmentAID, fixtures.SxCursorSegmentBID)
	})
	t.Run("Templates", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeTemplatesRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.TemplatePage, error) {
			return c.TemplatesList(t.Context(), externalapi.TemplatesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.TemplateResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTemplateAID, fixtures.SxCursorTemplateBID)
	})
	t.Run("Captured messages", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeCapturedMessagesRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.CapturedMessagePage, error) {
			return c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.CapturedMessageSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorCapturedBID, fixtures.SxCursorCapturedAID)
	})
}

// A page or a page size the contract bounds is refused with a field error, never answered with
// another page (ADR 0342).
func TestExternalListsRefuseAPageOutOfBounds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeAuditRead)

	_, err := c.TagsList(t.Context(), externalapi.TagsListParams{PageSize: externalapi.NewOptInt32(101)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.NotEmpty(t, refused.Errors, "a field error names the page size")
	_, err = c.TagsList(t.Context(), externalapi.TagsListParams{Page: externalapi.NewOptInt32(0)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.NotEmpty(t, refused.Errors, "a field error names the page")

	_, err = c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{PageSize: externalapi.NewOptInt32(101)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.NotEmpty(t, refused.Errors, "a field error names the page size")
	_, err = c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Page: externalapi.NewOptInt32(0)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.NotEmpty(t, refused.Errors, "a field error names the page")

	// The page and page size of every other list that pages by number are bounded by the same contract.
	for name, list := range map[string]func(externalapi.OptInt32, externalapi.OptInt32) error{
		"Segments": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeSegmentsRead).SegmentsList(t.Context(), externalapi.SegmentsListParams{Page: page, PageSize: size})
			return err
		},
		"Segment versions": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeSegmentsRead).SegmentVersionsList(t.Context(), externalapi.SegmentVersionsListParams{SegmentID: entityIDString(fixtures.SegmentProPlanID), Page: page, PageSize: size})
			return err
		},
		"Templates": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).TemplatesList(t.Context(), externalapi.TemplatesListParams{Page: page, PageSize: size})
			return err
		},
		"Topics": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeTopicsRead).TopicsList(t.Context(), externalapi.TopicsListParams{Page: page, PageSize: size})
			return err
		},
		"Captured messages": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeCapturedMessagesRead).CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{Page: page, PageSize: size})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			refused := testhelper.ExternalRefusal(t, list(externalapi.OptInt32{}, externalapi.NewOptInt32(101)), http.StatusBadRequest)
			assert.NotEmpty(t, refused.Errors, "a field error names the page size")
			refused = testhelper.ExternalRefusal(t, list(externalapi.NewOptInt32(0), externalapi.OptInt32{}), http.StatusBadRequest)
			assert.NotEmpty(t, refused.Errors, "a field error names the page")
		})
	}
}
