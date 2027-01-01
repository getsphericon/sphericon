package external_test

import (
	"context"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationskippedentry"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/emailtemplate"
	"github.com/getsphericon/sphericon/ent/rule"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/segment"
	"github.com/getsphericon/sphericon/ent/segmentversion"
	"github.com/getsphericon/sphericon/ent/topic"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Each list that /api pages by number is in the order of the frontend's, with the same totals (ADR
// 0342): both read the module's one list. Both surfaces are held to this one table of Acme's pages, two
// rows each; a Segment has one version and Acme one Captured message.
var acmeSharedPages = []sharedPage{
	{"Segments", 1, []int64{fixtures.SegmentActiveID, fixtures.SegmentNewsletterID}},
	{"Segments", 2, []int64{fixtures.SegmentProPlanID, fixtures.SegmentCompletedCourseID}},
	{"Segments", 3, []int64{fixtures.SegmentBlackFridayID, 103}},
	{"Segment versions", 1, []int64{1}},
	{"Segment versions", 2, []int64{}},
	{"Templates", 1, []int64{fixtures.TemplateWelcomeID, 2}},
	{"Templates", 2, []int64{fixtures.TemplateReceiptID, fixtures.TemplateAuthoredID}},
	{"Templates", 3, []int64{fixtures.TemplateWithVariablesID, fixtures.TemplateWithLinkID}},
	{"Topics", 1, []int64{fixtures.TopicPromotionsID, fixtures.TopicProductUpdatesID}},
	{"Topics", 2, []int64{fixtures.TopicScopedEmailExitID, fixtures.TopicScopedEmailExitOtherID}},
	{"Topics", 3, []int64{}},
	{"Captured messages", 1, []int64{fixtures.CapturedMessageAcmeArchivedInboxID}},
	{"Captured messages", 2, []int64{}},
	{"Automations", 1, []int64{fixtures.AutomationWelcomeSeriesID, fixtures.AutomationCourseCompletionID}},
	{"Automations", 2, []int64{fixtures.AutomationWinBackID, fixtures.AutomationHoldDemoID}},
	{"Automations", 3, []int64{fixtures.AutomationTagOnEngagementID, fixtures.AutomationNotifySlackID}},
	{"Rules", 1, []int64{fixtures.RuleTagClickedID, fixtures.RuleVipOnlyID}},
	{"Rules", 2, []int64{fixtures.RuleInactiveID, fixtures.RuleMultiTriggerID}},
	{"Rules", 3, []int64{fixtures.RuleFailThenTagID, fixtures.RuleActivatedLaterID}},
	{"Broadcasts", 1, []int64{fixtures.BroadcastReviewScheduleAgainID, fixtures.BroadcastTelegramAtLimitDraftID}},
	{"Broadcasts", 2, []int64{fixtures.BroadcastReviewCrmShopID, fixtures.BroadcastReviewSlackApiID}},
	{"Broadcasts", 3, []int64{fixtures.BroadcastReviewNewsApiID, fixtures.BroadcastReviewAgentID}},
	{"Enrollments", 1, []int64{1080100, 1008}},
	{"Enrollments", 2, []int64{1007, 1006}},
	{"Enrollments", 3, []int64{1005, 1004}},
	{"Skipped entries", 1, []int64{fixtures.SkippedEntryWelcomeLiamID, fixtures.SkippedEntryWelcomeEmmaID}},
	{"Skipped entries", 2, []int64{fixtures.SkippedEntryOldID}},
	{"Skipped entries", 3, []int64{}},
}

// sharedPage is a page of one of the lists: the ids of its rows (the numbers, for versions).
type sharedPage struct {
	list string
	page int32
	ids  []int64
}

// acmeTotals counts the rows each list holds, from the fixtures as they stand: a row that another test
// adds to Acme changes no expectation here.
var acmeTotals = map[string]func(ctx context.Context, db *scoped.Unscoped) (int, error){
	"Segments": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.Segment.Query().Where(segment.WorkspaceID(fixtures.AcmeID), segment.ArchivedAtIsNil()).Count(ctx)
	},
	"Segment versions": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.SegmentVersion.Query().Where(segmentversion.SegmentID(fixtures.SegmentProPlanID)).Count(ctx)
	},
	"Templates": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.EmailTemplate.Query().Where(emailtemplate.WorkspaceID(fixtures.AcmeID)).Count(ctx)
	},
	"Topics": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.Topic.Query().Where(topic.WorkspaceID(fixtures.AcmeID), topic.ArchivedAtIsNil()).Count(ctx)
	},
	"Captured messages": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.AcmeID)).Count(ctx)
	},
	"Automations": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.ArchivedAtIsNil()).Count(ctx)
	},
	"Rules": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.Rule.Query().Where(rule.WorkspaceID(fixtures.AcmeID), rule.DiscardedAtIsNil()).Count(ctx)
	},
	"Broadcasts": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.Broadcast.Query().Where(broadcast.WorkspaceID(fixtures.AcmeID), broadcast.ArchivedAtIsNil()).Count(ctx)
	},
	"Enrollments": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationWelcomeSeriesID)).Count(ctx)
	},
	"Skipped entries": func(ctx context.Context, db *scoped.Unscoped) (int, error) {
		return db.AutomationSkippedEntry.Query().Where(automationskippedentry.AutomationID(fixtures.AutomationWelcomeSeriesID)).Count(ctx)
	},
}

func (p sharedPage) name() string { return p.list + ", page " + strconv.Itoa(int(p.page)) }

// pageSize is the size of the pages of the table: a Segment has one version.
func (p sharedPage) pageSize() int32 { return lo.Ternary[int32](p.list == "Segment versions", 1, 2) }

// servedPage is what a surface answered for a page.
type servedPage struct {
	ids               []string
	total, totalPages int32
}

// assertSharedPage holds that the page served is the one of the table.
func assertSharedPage(t *testing.T, env *testhelper.TestEnv, want sharedPage, got servedPage) {
	t.Helper()
	total, err := acmeTotals[want.list](t.Context(), env.Unscoped)
	require.NoError(t, err)
	size := int(want.pageSize())
	ids := lo.Map(want.ids, func(id int64, _ int) string { return strconv.FormatInt(id, 10) })
	assert.Equal(t, ids, got.ids)
	assert.Equal(t, total, int(got.total))
	assert.Equal(t, (total+size-1)/size, int(got.totalPages))
}

// apiPages reads a page of each list on /api.
var apiPages = map[string]func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage{
	"Segments": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeSegmentsRead).SegmentsList(ctx, externalapi.SegmentsListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.SegmentSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Segment versions": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeSegmentsRead).SegmentVersionsList(ctx, externalapi.SegmentVersionsListParams{SegmentID: entityIDString(fixtures.SegmentProPlanID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.SegmentVersionResource, _ int) string {
			return strconv.FormatInt(int64(it.Number), 10)
		})
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Templates": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeTemplatesRead).TemplatesList(ctx, externalapi.TemplatesListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.TemplateSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Topics": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeTopicsRead).TopicsList(ctx, externalapi.TopicsListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.TopicResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Captured messages": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeCapturedMessagesRead).CapturedMessagesList(ctx, externalapi.CapturedMessagesListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.CapturedMessageSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Automations": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).AutomationsList(ctx, externalapi.AutomationsListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.AutomationSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Rules": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).RulesList(ctx, externalapi.RulesListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.RuleSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Broadcasts": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsRead).BroadcastsList(ctx, externalapi.BroadcastsListParams{Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.BroadcastSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Enrollments": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead).EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.EnrollmentResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Skipped entries": func(ctx context.Context, t *testing.T, env *testhelper.TestEnv, page, size externalapi.OptInt32) servedPage {
		t.Helper()
		got, err := env.ExternalScoped(t, apitokens.ScopeAutomationsRead).SkippedEntriesList(ctx, externalapi.SkippedEntriesListParams{AutomationID: entityIDString(fixtures.AutomationWelcomeSeriesID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it externalapi.SkippedEntryResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
}

func TestExternalListsServeTheSharedPages(t *testing.T) {
	for _, tc := range acmeSharedPages {
		t.Run(tc.name(), func(t *testing.T) {
			env := testhelper.Setup(t)

			got := apiPages[tc.list](t.Context(), t, env, externalapi.NewOptInt32(tc.page), externalapi.NewOptInt32(tc.pageSize()))

			assertSharedPage(t, env, tc, got)
		})
	}
}

// frontendPages reads a page of each list on /ui, as John, Acme's Owner.
var frontendPages = map[string]func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage{
	"Segments": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteSegmentListItem, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Segment versions": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteSegmentVersionsList(ctx, siteapi.SiteSegmentVersionsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: testhelper.EID[siteapi.EntityID](fixtures.SegmentProPlanID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SegmentVersionResource, _ int) string { return strconv.FormatInt(int64(it.Number), 10) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Templates": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteTemplatesList(ctx, siteapi.SiteTemplatesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteEmailTemplateResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Topics": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteTopicsList(ctx, siteapi.SiteTopicsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteTopicResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Captured messages": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteCapturedMessagesList(ctx, siteapi.SiteCapturedMessagesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteCapturedMessageSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Automations": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteAutomationsList(ctx, siteapi.SiteAutomationsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteAutomationResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Rules": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteRulesList(ctx, siteapi.SiteRulesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteRuleResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Broadcasts": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteBroadcastsList(ctx, siteapi.SiteBroadcastsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SiteBroadcastSummary, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Enrollments": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteEnrollmentsList(ctx, siteapi.SiteEnrollmentsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationWelcomeSeriesID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.EnrollmentResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
	"Skipped entries": func(ctx context.Context, t *testing.T, c *siteapi.Client, page, size siteapi.OptInt32) servedPage {
		t.Helper()
		got, err := c.SiteSkippedEntriesList(ctx, siteapi.SiteSkippedEntriesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationWelcomeSeriesID), Page: page, PageSize: size})
		require.NoError(t, err)
		ids := lo.Map(got.Items, func(it siteapi.SkippedEntryResource, _ int) string { return string(it.ID) })
		return servedPage{ids, got.TotalItems, got.TotalPages}
	},
}

func TestExternalListsPagesOfTheFrontend(t *testing.T) {
	for _, tc := range acmeSharedPages {
		t.Run(tc.name(), func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			got := frontendPages[tc.list](t.Context(), t, john, siteapi.NewOptInt32(tc.page), siteapi.NewOptInt32(tc.pageSize()))

			assertSharedPage(t, env, tc, got)
		})
	}
}
