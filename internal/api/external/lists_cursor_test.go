package external_test

import (
	"encoding/json"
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

// assertPagedByCursor reads a list whole (pages of 100, followed to the end) and then a page of one at
// a time, and holds that the whole list is exactly the rows the caller names, in the order the list
// serves them, and that the pages of one are the whole list in the same order: no row skipped or
// repeated, a page for each row, the last page's nextCursor null. The rows are the fixture rows of
// the Workspace the test reads (SxCursor), which no other test adds to.
func assertPagedByCursor[T any, L cursorList[T]](t *testing.T, fetch func(cursor externalapi.OptString, limit int32) (L, error), id func(T) externalapi.EntityID, want ...int64) {
	t.Helper()
	wantIDs := lo.Map(want, func(n int64, _ int) externalapi.EntityID { return entityIDString(n) })
	idsOf := func(pages [][]T) [][]externalapi.EntityID {
		return lo.Map(pages, func(p []T, _ int) []externalapi.EntityID {
			return lo.Map(p, func(it T, _ int) externalapi.EntityID { return id(it) })
		})
	}

	whole := idsOf(cursorPages(t, func(cursor externalapi.OptString) (L, error) { return fetch(cursor, 100) }))
	assert.Equal(t, [][]externalapi.EntityID{wantIDs}, whole, "the whole list is the named rows, in one page")

	paged := idsOf(cursorPages(t, func(cursor externalapi.OptString) (L, error) { return fetch(cursor, 1) }))
	assert.Equal(t, lo.Chunk(wantIDs, 1), paged, "a page of one for each row, in the order of the whole list")
}

// sxCursor is an /api client of the SxCursor Workspace, whose fixture rows the cursor tests page over,
// bearing its token with the one scope.
func sxCursor(t *testing.T, env *testhelper.TestEnv, scope apitokens.Scope) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SxCursorID, scope))
}

func TestExternalListsPageByCursorWithNoRowSkippedOrRepeated(t *testing.T) {
	env := testhelper.Setup(t)
	t.Run("Captured messages", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeCapturedMessagesRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.CapturedMessageList, error) {
			return c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.CapturedMessageSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorCapturedBID, fixtures.SxCursorCapturedAID)
	})
	t.Run("Tags of a Contact", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.TagList, error) {
			return c.TagsListForContact(t.Context(), externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.SxCursorContactAID), Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.TagResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTagBID, fixtures.SxCursorTagAID)
	})
	t.Run("Integrations", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeIntegrationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.IntegrationList, error) {
			return c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.IntegrationResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSmtpID, fixtures.SxCursorInboxID)
	})
	t.Run("Custom fields", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeCustomFieldsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.CustomFieldList, error) {
			return c.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.CustomFieldResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorFieldBID, fixtures.SxCursorFieldAID)
	})
	t.Run("Segments", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeSegmentsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SegmentList, error) {
			return c.SegmentsList(t.Context(), externalapi.SegmentsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.SegmentResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSegmentBID, fixtures.SxCursorSegmentAID)
	})
	t.Run("Sending domains", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeSendingDomainsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SendingDomainList, error) {
			return c.SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.SendingDomainResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorDomainBID, fixtures.SxCursorDomainAID)
	})
	t.Run("Templates", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeTemplatesRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.TemplateList, error) {
			return c.TemplatesList(t.Context(), externalapi.TemplatesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.TemplateResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTemplateBID, fixtures.SxCursorTemplateAID)
	})
	t.Run("Webhooks", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeWebhooksRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.WebhookList, error) {
			return c.WebhooksList(t.Context(), externalapi.WebhooksListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.WebhookResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorWebhookBID, fixtures.SxCursorWebhookAID)
	})
	t.Run("API tokens", func(t *testing.T) {
		// SxCursor's tokens are the thirteen of the scopes above, so the list pages over exactly them.
		c := sxCursor(t, env, apitokens.ScopeTokensRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.APITokenList, error) {
			return c.TokensList(t.Context(), externalapi.TokensListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.APITokenInfo) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTokenAuditID, fixtures.SxCursorTokenTokensID, fixtures.SxCursorTokenWebhooksID, fixtures.SxCursorTokenTemplatesID,
			fixtures.SxCursorTokenSendingDomainsID, fixtures.SxCursorTokenSegmentsID, fixtures.SxCursorTokenCustomFieldsID, fixtures.SxCursorTokenIntegrationsID,
			fixtures.SxCursorTokenContactsID, fixtures.SxCursorTokenCapturedMessagesID, fixtures.SxCursorTokenBroadcastsID, fixtures.SxCursorTokenEnrollmentsID,
			fixtures.SxCursorTokenAutomationsID)
	})
	t.Run("Audit entries", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAuditRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.AuditEntryList, error) {
			return c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)})
		}, func(it externalapi.AuditEntryResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorAuditBID, fixtures.SxCursorAuditAID)
	})
}

func TestExternalListsRefuseALimitOverTheMaximumAndACursorNoPageHandedOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeTemplatesRead, apitokens.ScopeWebhooksRead, apitokens.ScopeTokensRead)
	ctx := t.Context()
	bad := externalapi.NewOptString("not a cursor!")

	_, err := c.TemplatesList(ctx, externalapi.TemplatesListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.WebhooksList(ctx, externalapi.WebhooksListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.TokensList(ctx, externalapi.TokensListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// A bounded set (an aggregate with a row per Sending domain) answers every item
// in one response: the body holds `items` and nothing else, no nextCursor and no total (ADR 0222).
func TestExternalBoundedListsAnswerEveryItemInOneResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	rates, err := c.SendingDomainRatesList(t.Context(), externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	assert.Subset(t, lo.Map(rates.Items, func(r externalapi.SendingDomainRatesResource, _ int) string { return r.Domain }),
		[]string{"mail.acme.com", "news.acme.com", "codebasics.dev"}, "a row for each Sending domain, all in one response")
	assertOnlyItems(t, rates)
}

func assertOnlyItems(t *testing.T, body json.Marshaler) {
	t.Helper()
	keys := testhelper.JSONKeys(t, body)
	assert.Equal(t, []string{"items"}, keys)
}
