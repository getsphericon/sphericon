package external_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// assertPagedByCursor reads a list whole (one page of at most 100) and then a page of one at a time,
// and holds that the pages are the whole list in the same order: no row skipped or repeated, a page
// for each row, the last page's nextCursor null.
func assertPagedByCursor[T any, L cursorList[T]](t *testing.T, fetch func(cursor externalapi.OptString, limit int32) (L, error), id func(T) externalapi.EntityId) {
	t.Helper()
	whole, err := fetch(externalapi.OptString{}, 100)
	require.NoError(t, err)
	want := lo.Map(whole.GetItems(), func(it T, _ int) externalapi.EntityId { return id(it) })
	require.True(t, whole.GetNextCursor().Null, "no list in the fixtures is longer than a page of 100")

	pages := cursorPages(t, func(cursor externalapi.OptString) (L, error) { return fetch(cursor, 1) })

	got := lo.Map(lo.Flatten(pages), func(it T, _ int) externalapi.EntityId { return id(it) })
	assert.Equal(t, want, got)
	pageIDs := lo.Map(lo.Filter(pages, func(p []T, _ int) bool { return len(p) > 0 }), func(p []T, _ int) []externalapi.EntityId {
		return lo.Map(p, func(it T, _ int) externalapi.EntityId { return id(it) })
	})
	assert.Equal(t, lo.Chunk(want, 1), pageIDs, "a page of one for each row")
}

func TestExternalListsPageByCursorWithNoRowSkippedOrRepeated(t *testing.T) {
	env := testhelper.Setup(t)
	t.Run("Automations", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.AutomationList, error) {
			return testhelper.ResponseOf(c.AutomationsList(t.Context(), externalapi.AutomationsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.AutomationResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Enrollments", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeEnrollmentsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.EnrollmentList, error) {
			return testhelper.ResponseOf(c.EnrollmentsList(t.Context(), externalapi.EnrollmentsListParams{AutomationId: entityIDString(fixtures.AutomationWelcomeSeriesID), Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.EnrollmentResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Skipped entries", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SkippedEntryList, error) {
			return testhelper.ResponseOf(c.SkippedEntriesList(t.Context(), externalapi.SkippedEntriesListParams{AutomationId: entityIDString(fixtures.AutomationWelcomeSeriesID), Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.SkippedEntryResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Broadcasts", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.BroadcastList, error) {
			return testhelper.ResponseOf(c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.BroadcastSummary) externalapi.EntityId { return it.ID })
	})
	t.Run("Captured messages", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeCapturedMessagesRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.CapturedMessageList, error) {
			return testhelper.ResponseOf(c.CapturedMessagesList(t.Context(), externalapi.CapturedMessagesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.CapturedMessageSummary) externalapi.EntityId { return it.ID })
	})
	t.Run("Tags of the Workspace", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.TagList, error) {
			return testhelper.ResponseOf(c.TagsList(t.Context(), externalapi.TagsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.TagResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Tags of a Contact", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.TagList, error) {
			return testhelper.ResponseOf(c.TagsListForContact(t.Context(), externalapi.TagsListForContactParams{ContactId: entityIDString(fixtures.ContactLiamID), Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.TagResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Integrations", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.IntegrationList, error) {
			return testhelper.ResponseOf(c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.IntegrationResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Rules", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.RuleList, error) {
			return testhelper.ResponseOf(c.RulesList(t.Context(), externalapi.RulesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.RuleResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Rule firings", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.RuleFiringList, error) {
			return testhelper.ResponseOf(c.RuleFiringsList(t.Context(), externalapi.RuleFiringsListParams{RuleId: entityIDString(fixtures.RuleTagClickedID), Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.RuleFiringResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Custom fields", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeCustomFieldsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.CustomFieldList, error) {
			return testhelper.ResponseOf(c.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.CustomFieldResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Segments", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeSegmentsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SegmentList, error) {
			return testhelper.ResponseOf(c.SegmentsList(t.Context(), externalapi.SegmentsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.SegmentResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Sending domains", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.SendingDomainList, error) {
			return testhelper.ResponseOf(c.SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.SendingDomainResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Templates", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.TemplateList, error) {
			return testhelper.ResponseOf(c.TemplatesList(t.Context(), externalapi.TemplatesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.TemplateResource) externalapi.EntityId { return it.ID })
	})
	t.Run("Webhooks", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeWebhooksRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.WebhookList, error) {
			return testhelper.ResponseOf(c.WebhooksList(t.Context(), externalapi.WebhooksListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.WebhookResource) externalapi.EntityId { return it.ID })
	})
	t.Run("API tokens", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeTokensRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.ApiTokenList, error) {
			return testhelper.ResponseOf(c.AuthTokensList(t.Context(), externalapi.AuthTokensListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.ApiTokenInfo) externalapi.EntityId { return it.ID })
	})
	t.Run("Audit entries", func(t *testing.T) {
		c := env.ExternalScoped(t, apitokens.ScopeAuditRead)
		assertPagedByCursor(t, func(cursor externalapi.OptString, limit int32) (*externalapi.AuditEntryList, error) {
			return testhelper.ResponseOf(c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Cursor: cursor, Limit: externalapi.NewOptInt32(limit)}))
		}, func(it externalapi.AuditEntryResource) externalapi.EntityId { return it.ID })
	})
}

func TestExternalListsRefuseALimitOverTheMaximumAndACursorNoPageHandedOut(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeTemplatesRead, apitokens.ScopeWebhooksRead, apitokens.ScopeTokensRead)
	ctx := t.Context()
	bad := externalapi.NewOptString("not a cursor!")
	tooMany := externalapi.NewOptInt32(101)

	_, err := c.AutomationsList(ctx, externalapi.AutomationsListParams{Limit: tooMany})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.AutomationsList(ctx, externalapi.AutomationsListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.TemplatesList(ctx, externalapi.TemplatesListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.WebhooksList(ctx, externalapi.WebhooksListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	_, err = c.AuthTokensList(ctx, externalapi.AuthTokensListParams{Cursor: bad})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

// A list reads newest first: the Rules the fixtures created at one instant follow each other by id,
// highest first, and a page of one never repeats the row a page before held.
func TestExternalRulesListsNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead)

	list, err := c.RulesList(t.Context(), externalapi.RulesListParams{})
	require.NoError(t, err)

	times := lo.Map(list.Response.Items, func(it externalapi.RuleResource, _ int) int64 { return time.Time(it.CreatedAt).UnixMicro() })
	assert.IsNonIncreasing(t, times)
}

// A bounded set (an Instance catalog, an aggregate with a row per Sending domain) answers every item
// in one response: the body holds `items` and nothing else, no nextCursor and no total (ADR 0222).
func TestExternalBoundedListsAnswerEveryItemInOneResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeSendingDomainsRead)

	presets, err := c.PresetsList(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, presets.Response.Items)
	assertOnlyItems(t, &presets.Response)

	rates, err := c.SendingDomainRatesList(t.Context(), externalapi.SendingDomainRatesListParams{})
	require.NoError(t, err)
	assert.Subset(t, lo.Map(rates.Response.Items, func(r externalapi.SendingDomainRatesResource, _ int) string { return r.Domain }),
		[]string{"mail.acme.com", "news.acme.com", "codebasics.dev"}, "a row for each Sending domain, all in one response")
	assertOnlyItems(t, &rates.Response)
}

func assertOnlyItems(t *testing.T, body any) {
	t.Helper()
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(raw, &fields))
	assert.ElementsMatch(t, []string{"items"}, lo.Keys(fields))
}
