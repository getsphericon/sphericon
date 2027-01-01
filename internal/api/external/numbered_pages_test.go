package external_test

import (
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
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

// numberedPage is one page of a list of SxCursor's rows and what it holds.
type numberedPage struct {
	name           string
	page, pageSize int32
	ids            []externalapi.EntityID
	totalPages     int32
}

// numberedPagesOf are the pages of a list that holds the rows of want, in this order: the whole list in
// one page of 100, every page of one and the page past the end. Each is read on its own, so that the
// pages of one are held to the order of the whole list, no row skipped or repeated.
func numberedPagesOf(want []int64) []numberedPage {
	ids := lo.Map(want, func(n int64, _ int) externalapi.EntityID { return entityIDString(n) })
	total := narrow.Int32(len(ids))
	ofOne := lo.Map(ids, func(id externalapi.EntityID, i int) numberedPage {
		page := narrow.Int32(i + 1)
		return numberedPage{"page " + strconv.Itoa(i+1) + " of one", page, 1, []externalapi.EntityID{id}, total}
	})
	return append(ofOne,
		numberedPage{"the whole list in one page", 1, 100, ids, 1},
		numberedPage{"past the end", total + 1, 1, []externalapi.EntityID{}, total},
	)
}

// assertPagedByNumber reads each page of a list, one to a subtest, and holds its rows in the order the
// list serves them and the totals of the list. The rows are the fixture rows of the Workspace the test
// reads (SxCursor), which no other test adds to. A resource that pages by number calls it with a fetch
// of its list and the ids of the rows it holds there.
func assertPagedByNumber[T any, L numberedList[T]](t *testing.T, fetch func(page, pageSize int32) (L, error), id func(T) externalapi.EntityID, want ...int64) {
	t.Helper()
	for _, tc := range numberedPagesOf(want) {
		t.Run(tc.name, func(t *testing.T) {
			got, err := fetch(tc.page, tc.pageSize)

			require.NoError(t, err)
			ids := lo.Map(got.GetItems(), func(it T, _ int) externalapi.EntityID { return id(it) })
			assert.Equal(t, tc.ids, ids)
			assert.Equal(t, narrow.Int32(len(want)), got.GetTotalItems(), "every page carries the totals of the list")
			assert.Equal(t, tc.totalPages, got.GetTotalPages())
		})
	}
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

	automations := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead, apitokens.ScopeBroadcastsRead)
	automationID := entityIDString(fixtures.AutomationWelcomeSeriesID)
	ruleID := entityIDString(fixtures.RuleBabelHookID)
	lists := map[string]func(page, pageSize externalapi.OptInt32) error{
		"Tags": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.TagsList(t.Context(), externalapi.TagsListParams{Page: page, PageSize: pageSize})
			return err
		},
		"Audit entries": func(page, pageSize externalapi.OptInt32) error {
			_, err := c.AuditEntriesList(t.Context(), externalapi.AuditEntriesListParams{Page: page, PageSize: pageSize})
			return err
		},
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
		"Ad spend": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeAdSpendRead).AdSpendList(t.Context(), externalapi.AdSpendListParams{Page: page, PageSize: size})
			return err
		},
		"Loads of ad spend": func(page, size externalapi.OptInt32) error {
			_, err := env.ExternalScoped(t, apitokens.ScopeAdSpendRead).AdSpendLoadsList(t.Context(), externalapi.AdSpendLoadsListParams{Page: page, PageSize: size})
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
	}
	bounds := map[string]struct {
		page, pageSize externalapi.OptInt32
		pointer        string
	}{
		"too large a page size": {pageSize: externalapi.NewOptInt32(101), pointer: "/pageSize"},
		"page zero":             {page: externalapi.NewOptInt32(0), pointer: "/page"},
	}
	for name, list := range lists {
		for bound, tc := range bounds {
			t.Run(name+", "+bound, func(t *testing.T) {
				err := list(tc.page, tc.pageSize)

				refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
				assert.Contains(t, testhelper.FieldDetails(refused.Errors), tc.pointer, "the problem names the field")
			})
		}
	}
}

// The setup lists refuse a page size over the maximum and a page below the first (ADR 0342).
func TestExternalSetupListsRefuseAPageOutOfBounds(t *testing.T) {
	env := testhelper.Setup(t)
	as := func(scope apitokens.Scope) *externalapi.Client { return env.ExternalScoped(t, scope) }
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
	bounds := map[string]struct {
		size, page externalapi.OptInt32
		pointer    string
	}{
		"too large a page size": {size: externalapi.NewOptInt32(101), pointer: "/pageSize"},
		"page zero":             {page: externalapi.NewOptInt32(0), pointer: "/page"},
	}
	for name, list := range refusals {
		for bound, tc := range bounds {
			t.Run(name+", "+bound, func(t *testing.T) {
				err := list(tc.size, tc.page)

				refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
				assert.Contains(t, testhelper.FieldDetails(refused.Errors), tc.pointer, "the problem names the field")
			})
		}
	}
}
