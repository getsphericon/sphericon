package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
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
	total := narrow.Int32(len(want))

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
	t.Run("Automations", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAutomationsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.AutomationPage, error) {
			return c.AutomationsList(t.Context(), externalapi.AutomationsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.AutomationSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorAutomationAID, fixtures.SxCursorAutomationBID, fixtures.SxCursorAutomationCID)
	})
	t.Run("Enrollments", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.EnrollmentPage, error) {
			return c.EnrollmentsList(t.Context(), externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.SxCursorAutomationAID), Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.EnrollmentResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorRunCID, fixtures.SxCursorRunBID, fixtures.SxCursorRunAID)
	})
	t.Run("Skipped entries", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAutomationsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.SkippedEntryPage, error) {
			return c.SkippedEntriesList(t.Context(), externalapi.SkippedEntriesListParams{AutomationID: entityIDString(fixtures.SxCursorAutomationAID), Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.SkippedEntryResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSkippedBID, fixtures.SxCursorSkippedAID)
	})
	t.Run("Broadcasts", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeBroadcastsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.BroadcastPage, error) {
			return c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.BroadcastSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorBroadcastBID, fixtures.SxCursorBroadcastAID)
	})
	t.Run("Rules", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAutomationsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.RulePage, error) {
			return c.RulesList(t.Context(), externalapi.RulesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.RuleSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorRuleAID, fixtures.SxCursorRuleBID)
	})
	t.Run("Rule firings", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeAutomationsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.RuleFiringPage, error) {
			return c.RuleFiringsList(t.Context(), externalapi.RuleFiringsListParams{RuleID: entityIDString(fixtures.SxCursorRuleAID), Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.RuleFiringResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorFiringBID, fixtures.SxCursorFiringAID)
	})
	t.Run("Contacts", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.ContactPage, error) {
			return c.ContactsList(t.Context(), externalapi.ContactsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.ContactResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorContactAID, fixtures.SxCursorContactBID, fixtures.SxCursorContactCID)
	})
	t.Run("Events, newest first", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeEventsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.EventPage, error) {
			return c.EventsList(t.Context(), externalapi.EventsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.EventSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorEventBID, fixtures.SxCursorEventAID)
	})
	t.Run("Tags of a Contact", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.ContactTagPage, error) {
			return c.TagsListForContact(t.Context(), externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.SxCursorContactAID), Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.TagResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTagAID, fixtures.SxCursorTagBID)
	})
	t.Run("Custom fields", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeCustomFieldsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.CustomFieldPage, error) {
			return c.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.CustomFieldResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorFieldAID, fixtures.SxCursorFieldBID)
	})
	t.Run("Suppressions", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.SuppressionPage, error) {
			return c.SuppressionsList(t.Context(), externalapi.SuppressionsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.SuppressionResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSuppressionCID, fixtures.SxCursorSuppressionBID, fixtures.SxCursorSuppressionAID)
	})
	t.Run("Unsubscribes", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.UnsubscribePage, error) {
			return c.UnsubscribesList(t.Context(), externalapi.UnsubscribesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.UnsubscribeResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorUnsubscribeCID, fixtures.SxCursorUnsubscribeBID, fixtures.SxCursorUnsubscribeAID)
	})
	t.Run("Confirmations", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.ConfirmationPage, error) {
			return c.ConfirmationsList(t.Context(), externalapi.ConfirmationsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.ConfirmationResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorConfirmationCID, fixtures.SxCursorConfirmationBID, fixtures.SxCursorConfirmationAID)
	})
	t.Run("Engagement tracking consents", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeContactsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.EngagementTrackingConsentPage, error) {
			return c.EngagementTrackingList(t.Context(), externalapi.EngagementTrackingListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.EngagementTrackingConsentResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTrackingCID, fixtures.SxCursorTrackingBID, fixtures.SxCursorTrackingAID)
	})
	t.Run("Segments", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeSegmentsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.SegmentPage, error) {
			return c.SegmentsList(t.Context(), externalapi.SegmentsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.SegmentSummary) externalapi.EntityID { return it.ID },
			fixtures.SxCursorSegmentAID, fixtures.SxCursorSegmentBID)
	})
	t.Run("Templates", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeTemplatesRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.TemplatePage, error) {
			return c.TemplatesList(t.Context(), externalapi.TemplatesListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.TemplateSummary) externalapi.EntityID { return it.ID },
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

// The setup lists (Connections apart) page by number with no row skipped or repeated (ADR 0342).
func TestExternalSetupListsPageByNumberWithNoRowSkippedOrRepeated(t *testing.T) {
	env := testhelper.Setup(t)
	t.Run("Integrations", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeIntegrationsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.IntegrationPage, error) {
			return c.IntegrationsList(t.Context(), externalapi.IntegrationsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.IntegrationResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorInboxID, fixtures.SxCursorSmtpID)
	})
	t.Run("Connections", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeIntegrationsRead)
		// Ascending by id: the store before the SMTP account.
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.ConnectionPage, error) {
			return c.ConnectionsList(t.Context(), externalapi.ConnectionsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.ConnectionResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorStoreID, 31000082)
	})
	t.Run("Business event deliveries of a Connection, newest first", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeIntegrationsWrite)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.BusinessEventDeliveryPage, error) {
			return c.BusinessEventDeliveriesList(t.Context(), externalapi.BusinessEventDeliveriesListParams{
				ConnectionID: entityIDString(fixtures.SxCursorStoreID), Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize),
			})
		}, func(it externalapi.BusinessEventDeliveryResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorBusinessEventDeliveryCID, fixtures.SxCursorBusinessEventDeliveryBID, fixtures.SxCursorBusinessEventDeliveryAID)
	})
	t.Run("Sending domains", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeSendingDomainsRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.SendingDomainPage, error) {
			return c.SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.SendingDomainResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorDomainAID, fixtures.SxCursorDomainBID)
	})
	t.Run("Webhook endpoints", func(t *testing.T) {
		c := sxCursor(t, env, apitokens.ScopeWebhooksRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.WebhookPage, error) {
			return c.WebhooksList(t.Context(), externalapi.WebhooksListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.WebhookResource) externalapi.EntityID { return it.ID },
			fixtures.SxCursorWebhookAID, fixtures.SxCursorWebhookBID)
	})
	t.Run("API tokens", func(t *testing.T) {
		// SxCursor's tokens are the sixteen of the scopes the lists above and the cursor lists need.
		c := sxCursor(t, env, apitokens.ScopeTokensRead)
		assertPagedByNumber(t, func(page, pageSize int32) (*externalapi.APITokenPage, error) {
			return c.TokensList(t.Context(), externalapi.TokensListParams{Page: externalapi.NewOptInt32(page), PageSize: externalapi.NewOptInt32(pageSize)})
		}, func(it externalapi.APITokenInfo) externalapi.EntityID { return it.ID },
			fixtures.SxCursorTokenAutomationsID, fixtures.SxCursorTokenEnrollmentsID, fixtures.SxCursorTokenBroadcastsID, fixtures.SxCursorTokenCapturedMessagesID,
			fixtures.SxCursorTokenContactsID, fixtures.SxCursorTokenIntegrationsID, fixtures.SxCursorTokenCustomFieldsID, fixtures.SxCursorTokenSegmentsID,
			fixtures.SxCursorTokenSendingDomainsID, fixtures.SxCursorTokenTemplatesID, fixtures.SxCursorTokenWebhooksID, fixtures.SxCursorTokenTokensID,
			fixtures.SxCursorTokenAuditID, fixtures.SxCursorTokenIntegrationsWriteID,
			fixtures.SxCursorTokenAutomationsEnrollmentsID, fixtures.SxCursorTokenContactsCustomFieldsID, fixtures.SxCursorTokenEventsID)
	})
}

// A page or a page size the contract bounds is refused with a problem that names it, never answered with
// another page (ADR 0342).
func TestExternalListsRefuseAPageOutOfBounds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeCustomFieldsRead, apitokens.ScopeAuditRead)

	_, err := c.TagsList(t.Context(), externalapi.TagsListParams{PageSize: externalapi.NewOptInt32(101)})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
	_, err = c.TagsList(t.Context(), externalapi.TagsListParams{Page: externalapi.NewOptInt32(0)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")

	_, err = c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{PageSize: externalapi.NewOptInt32(101)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
	_, err = c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Page: externalapi.NewOptInt32(0)})
	refused = testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")

	automations := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead, apitokens.ScopeBroadcastsRead)
	automationID := entityIDString(fixtures.AutomationWelcomeSeriesID)
	ruleID := entityIDString(fixtures.RuleBabelHookID)
	tooBig, zero := externalapi.NewOptInt32(101), externalapi.NewOptInt32(0)
	for name, list := range map[string]func(page, pageSize externalapi.OptInt32) error{
		"Automations": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.AutomationsList(t.Context(), externalapi.AutomationsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Enrollments": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.EnrollmentsList(t.Context(), externalapi.EnrollmentsListParams{AutomationID: automationID, Page: page, PageSize: pageSize})
			return err
		},
		"Skipped entries": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.SkippedEntriesList(t.Context(), externalapi.SkippedEntriesListParams{AutomationID: automationID, Page: page, PageSize: pageSize})
			return err
		},
		"Rules": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.RulesList(t.Context(), externalapi.RulesListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Rule firings": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.RuleFiringsList(t.Context(), externalapi.RuleFiringsListParams{RuleID: ruleID, Page: page, PageSize: pageSize})
			return err
		},
		"Broadcasts": func(page, pageSize externalapi.OptInt32) error {
			_, err := automations.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Page: page, PageSize: pageSize})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			refused := testhelper.ExternalRefusal(t, list(externalapi.OptInt32{}, tooBig), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
			refused = testhelper.ExternalRefusal(t, list(zero, externalapi.OptInt32{}), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")
		})
	}

	for name, list := range map[string]func(page, pageSize externalapi.OptInt32) error{
		"Contacts": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.ContactsList(t.Context(), externalapi.ContactsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Tags of a Contact": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.TagsListForContact(t.Context(), externalapi.TagsListForContactParams{ContactID: entityIDString(fixtures.ContactAliceID), Page: page, PageSize: pageSize})
			return err
		},
		"Custom fields": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.CustomFieldsList(t.Context(), externalapi.CustomFieldsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Suppressions": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.SuppressionsList(t.Context(), externalapi.SuppressionsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Unsubscribes": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.UnsubscribesList(t.Context(), externalapi.UnsubscribesListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Confirmations": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.ConfirmationsList(t.Context(), externalapi.ConfirmationsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Engagement tracking consents": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.EngagementTrackingList(t.Context(), externalapi.EngagementTrackingListParams{Page: page, PageSize: pageSize})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			refused := testhelper.ExternalRefusal(t, list(externalapi.OptInt32{}, externalapi.NewOptInt32(101)), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
			refused = testhelper.ExternalRefusal(t, list(externalapi.NewOptInt32(0), externalapi.OptInt32{}), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")
		})
	}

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
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
			refused = testhelper.ExternalRefusal(t, list(externalapi.NewOptInt32(0), externalapi.OptInt32{}), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")
		})
	}
}

// The setup lists refuse a page size over the maximum and a page below the first (ADR 0342).
func TestExternalSetupListsRefuseAPageOutOfBounds(t *testing.T) {
	env := testhelper.Setup(t)
	as := func(scope apitokens.Scope) *externalapi.Client { return env.ExternalScoped(t, scope) }
	tooMany, zero := externalapi.NewOptInt32(101), externalapi.NewOptInt32(0)
	refusals := map[string]func(size, page externalapi.OptInt32) error{
		"Connections": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeIntegrationsRead).ConnectionsList(t.Context(), externalapi.ConnectionsListParams{PageSize: size, Page: page})
			return err
		},
		"Business event deliveries": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeIntegrationsWrite).BusinessEventDeliveriesList(t.Context(), externalapi.BusinessEventDeliveriesListParams{ConnectionID: entityIDString(fixtures.ConnectionAcmeShopifyID), PageSize: size, Page: page})
			return err
		},
		"Integrations": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeIntegrationsRead).IntegrationsList(t.Context(), externalapi.IntegrationsListParams{PageSize: size, Page: page})
			return err
		},
		"Sending domains": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeSendingDomainsRead).SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{PageSize: size, Page: page})
			return err
		},
		"Webhook endpoints": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeWebhooksRead).WebhooksList(t.Context(), externalapi.WebhooksListParams{PageSize: size, Page: page})
			return err
		},
		"API tokens": func(size, page externalapi.OptInt32) error {
			_, err := as(apitokens.ScopeTokensRead).TokensList(t.Context(), externalapi.TokensListParams{PageSize: size, Page: page})
			return err
		},
	}
	for name, list := range refusals {
		t.Run(name, func(t *testing.T) {
			refused := testhelper.ExternalRefusal(t, list(tooMany, externalapi.OptInt32{}), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/pageSize", "the problem names the page size")
			refused = testhelper.ExternalRefusal(t, list(externalapi.OptInt32{}, zero), http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/page", "the problem names the page")
		})
	}
}

// /api and /site answer the same Automations, Rules, Broadcasts, Enrollments and Skipped entries in
// the same order for the same page, with the same totals (ADR 0342): both read the module's one list.
func TestExternalOrchestrationListsAreInTheOrderOfTheConsole(t *testing.T) {
	env := testhelper.Setup(t)
	api := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead, apitokens.ScopeBroadcastsRead)
	console := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	automationID := entityIDString(fixtures.AutomationWelcomeSeriesID)
	ctx := t.Context()

	for _, page := range []int32{1, 2, 3} {
		apiPage, sitePage := externalapi.NewOptInt32(page), siteapi.NewOptInt32(page)
		apiSize, siteSize := externalapi.NewOptInt32(2), siteapi.NewOptInt32(2)

		automations, err := api.AutomationsList(ctx, externalapi.AutomationsListParams{Page: apiPage, PageSize: apiSize})
		require.NoError(t, err)
		siteAutomations, err := console.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: workspaceID, Page: sitePage, PageSize: siteSize})
		require.NoError(t, err)
		assert.Equal(t, lo.Map(siteAutomations.Items, func(it siteapi.SiteAutomationResource, _ int) string { return string(it.ID) }),
			lo.Map(automations.Items, func(it externalapi.AutomationSummary, _ int) string { return string(it.ID) }), "automations, page %d", page)
		assert.Equal(t, siteAutomations.TotalItems, automations.TotalItems)
		assert.Equal(t, siteAutomations.TotalPages, automations.TotalPages)

		rules, err := api.RulesList(ctx, externalapi.RulesListParams{Page: apiPage, PageSize: apiSize})
		require.NoError(t, err)
		siteRules, err := console.SiteRulesList(ctx, siteapi.SiteRulesListParams{WorkspaceID: workspaceID, Page: sitePage, PageSize: siteSize})
		require.NoError(t, err)
		assert.Equal(t, lo.Map(siteRules.Items, func(it siteapi.SiteRuleResource, _ int) string { return string(it.ID) }),
			lo.Map(rules.Items, func(it externalapi.RuleSummary, _ int) string { return string(it.ID) }), "rules, page %d", page)
		assert.Equal(t, siteRules.TotalItems, rules.TotalItems)
		assert.Equal(t, siteRules.TotalPages, rules.TotalPages)

		broadcasts, err := api.BroadcastsList(ctx, externalapi.BroadcastsListParams{Page: apiPage, PageSize: apiSize})
		require.NoError(t, err)
		siteBroadcasts, err := console.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: workspaceID, Page: sitePage, PageSize: siteSize})
		require.NoError(t, err)
		assert.Equal(t, lo.Map(siteBroadcasts.Items, func(it siteapi.SiteBroadcastSummary, _ int) string { return string(it.ID) }),
			lo.Map(broadcasts.Items, func(it externalapi.BroadcastSummary, _ int) string { return string(it.ID) }), "broadcasts, page %d", page)
		assert.Equal(t, siteBroadcasts.TotalItems, broadcasts.TotalItems)
		assert.Equal(t, siteBroadcasts.TotalPages, broadcasts.TotalPages)

		enrollments, err := api.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: automationID, Page: apiPage, PageSize: apiSize})
		require.NoError(t, err)
		siteEnrollments, err := console.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceID: workspaceID, AutomationID: siteapi.EntityID(automationID), Page: sitePage, PageSize: siteSize})
		require.NoError(t, err)
		assert.Equal(t, lo.Map(siteEnrollments.Items, func(it siteapi.EnrollmentResource, _ int) string { return string(it.ID) }),
			lo.Map(enrollments.Items, func(it externalapi.EnrollmentResource, _ int) string { return string(it.ID) }), "enrollments, page %d", page)
		assert.Equal(t, siteEnrollments.TotalItems, enrollments.TotalItems, "the totals count the Automation's Enrollments")
		assert.Equal(t, siteEnrollments.TotalPages, enrollments.TotalPages)

		skipped, err := api.SkippedEntriesList(ctx, externalapi.SkippedEntriesListParams{AutomationID: automationID, Page: apiPage, PageSize: apiSize})
		require.NoError(t, err)
		siteSkipped, err := console.SiteSkippedEntriesList(ctx, siteapi.SiteSkippedEntriesListParams{WorkspaceID: workspaceID, AutomationID: siteapi.EntityID(automationID), Page: sitePage, PageSize: siteSize})
		require.NoError(t, err)
		assert.Equal(t, lo.Map(siteSkipped.Items, func(it siteapi.SkippedEntryResource, _ int) string { return string(it.ID) }),
			lo.Map(skipped.Items, func(it externalapi.SkippedEntryResource, _ int) string { return string(it.ID) }), "skipped entries, page %d", page)
		assert.Equal(t, siteSkipped.TotalItems, skipped.TotalItems, "the totals count the Automation's skipped entries")
		assert.Equal(t, siteSkipped.TotalPages, skipped.TotalPages)
	}
}
