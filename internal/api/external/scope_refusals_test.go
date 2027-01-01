package external_test

import (
	"context"
	"net/http"
	"slices"
	"testing"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// scopeRefusal is an operation and a token's scopes that do not reach it.
type scopeRefusal struct {
	operation string
	scopes    []apitokens.Scope
	call      func(context.Context, *externalapi.Client) error
}

func audienceScopeRefusals(t *testing.T) []scopeRefusal {
	t.Helper()
	return []scopeRefusal{
		{"AttentionGet", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.AttentionGet(ctx)
			return err
		}},
		{"ContactsList", []apitokens.Scope{apitokens.ScopeContactsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.ContactsList(ctx, externalapi.ContactsListParams{})
			return err
		}},
		{"ConfirmationRequestsCreate", []apitokens.Scope{apitokens.ScopeContactsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.ConfirmationRequestsCreate(ctx, externalapi.ConfirmationRequestsCreateParams{ContactID: entityIDString(1)})
			return err
		}},
		{"TagsApply", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "x"}, externalapi.TagsApplyParams{ContactID: entityIDString(1)})
			return err
		}},
		{"TagsRemove", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: entityIDString(1), TagID: entityIDString(1)})
		}},
		{"TagsList", []apitokens.Scope{apitokens.ScopeContactsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TagsList(ctx, externalapi.TagsListParams{})
			return err
		}},
		{"EventsCreate", []apitokens.Scope{apitokens.ScopeEventsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return testhelper.RecordEvents(ctx, c, &externalapi.RecordEventsInput{Events: []externalapi.EventInput{{SubjectID: externalapi.NewOptNilString("s"), Action: "a"}}})
		}},
		{"EventActionsList", []apitokens.Scope{apitokens.ScopeEventsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EventActionsList(ctx)
			return err
		}},
		{"EventsList", []apitokens.Scope{apitokens.ScopeEventsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EventsList(ctx, externalapi.EventsListParams{})
			return err
		}},
		{"EventsGet", []apitokens.Scope{apitokens.ScopeEventsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EventsGet(ctx, externalapi.EventsGetParams{EventID: entityIDString(1)})
			return err
		}},
		{"EventPropertiesList", []apitokens.Scope{apitokens.ScopeEventsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EventPropertiesList(ctx, externalapi.EventPropertiesListParams{Action: "a"})
			return err
		}},
	}
}

func enrollmentScopeRefusals(t *testing.T) []scopeRefusal {
	t.Helper()
	return []scopeRefusal{
		{"EnrollmentsList", []apitokens.Scope{apitokens.ScopeEnrollmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EnrollmentsList(ctx, externalapi.EnrollmentsListParams{AutomationID: entityIDString(1)})
			return err
		}},
		{"EnrollmentsGet", []apitokens.Scope{apitokens.ScopeEnrollmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EnrollmentsGet(ctx, externalapi.EnrollmentsGetParams{EnrollmentID: entityIDString(1)})
			return err
		}},
		{"EnrollmentsTimeline", []apitokens.Scope{apitokens.ScopeEnrollmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EnrollmentsTimeline(ctx, externalapi.EnrollmentsTimelineParams{EnrollmentID: entityIDString(1)})
			return err
		}},
		{"EnrollmentsTimeline by a reader of Automations", []apitokens.Scope{apitokens.ScopeAutomationsRead, apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EnrollmentsTimeline(ctx, externalapi.EnrollmentsTimelineParams{EnrollmentID: entityIDString(1)})
			return err
		}},
	}
}

func workspaceResultScopeRefusals() []scopeRefusal {
	return []scopeRefusal{
		{"WorkspaceResultsList", []apitokens.Scope{apitokens.ScopeResultsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WorkspaceResultsList(ctx)
			return err
		}},
		{"WorkspaceResultsGet", []apitokens.Scope{apitokens.ScopeResultsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WorkspaceResultsGet(ctx, externalapi.WorkspaceResultsGetParams{ResultID: entityIDString(1)})
			return err
		}},
		{"WorkspaceResultsSuggestions", []apitokens.Scope{apitokens.ScopeResultsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WorkspaceResultsSuggestions(ctx)
			return err
		}},
		{"WorkspaceResultsCreate", []apitokens.Scope{apitokens.ScopeResultsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			_, err := c.WorkspaceResultsCreate(ctx, resultInput("x", "x"), externalapi.WorkspaceResultsCreateParams{})
			return err
		}},
		{"WorkspaceResultsUpdate", []apitokens.Scope{apitokens.ScopeResultsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			_, err := c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{}, externalapi.WorkspaceResultsUpdateParams{ResultID: entityIDString(1), IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"WorkspaceResultsDelete", []apitokens.Scope{apitokens.ScopeResultsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			return c.WorkspaceResultsDelete(ctx, externalapi.WorkspaceResultsDeleteParams{ResultID: entityIDString(1)})
		}},
		{"WorkspaceResultsReorder", []apitokens.Scope{apitokens.ScopeResultsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			return c.WorkspaceResultsReorder(ctx, &externalapi.ReorderWorkspaceResultsInput{}, externalapi.WorkspaceResultsReorderParams{})
		}},
	}
}

func adSpendScopeRefusals() []scopeRefusal {
	return []scopeRefusal{
		{"AdSpendList", []apitokens.Scope{apitokens.ScopeAdSpendWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.AdSpendList(ctx, externalapi.AdSpendListParams{})
			return err
		}},
		{"AdSpendBatchUpsert", []apitokens.Scope{apitokens.ScopeAdSpendRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			_, err := c.AdSpendBatchUpsert(ctx, &externalapi.UpsertAdSpendInput{Rows: []externalapi.AdSpendInput{{Currency: "USD", Spend: "1"}}}, externalapi.AdSpendBatchUpsertParams{})
			return err
		}},
		{"AdSpendLoadsList", []apitokens.Scope{apitokens.ScopeAdSpendWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.AdSpendLoadsList(ctx, externalapi.AdSpendLoadsListParams{})
			return err
		}},
		{"AdSpendLoadsUndo", []apitokens.Scope{apitokens.ScopeAdSpendRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			return c.AdSpendLoadsUndo(ctx, &externalapi.UndoAdSpendLoadInput{ConfirmedRows: 1}, externalapi.AdSpendLoadsUndoParams{AdSpendLoadID: entityIDString(fixtures.AdSpendLoadAcmeID)})
		}},
		{"AdSpendDelete", []apitokens.Scope{apitokens.ScopeAdSpendRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: the callers assert the refusal of a token without the scope
			return c.AdSpendDelete(ctx, externalapi.AdSpendDeleteParams{AdSpendID: entityIDString(1)})
		}},
	}
}

func deliveryScopeRefusals(t *testing.T) []scopeRefusal {
	t.Helper()
	return []scopeRefusal{
		{"EmailsSend", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{TemplateID: entityIDString(1), Destination: "x@example.com"}, externalapi.EmailsSendParams{})
			return err
		}},
		{"SegmentsList", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.SegmentsList(ctx, externalapi.SegmentsListParams{})
			return err
		}},
		{"SegmentsPreview", []apitokens.Scope{apitokens.ScopeContactsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{})
			return err
		}},
		{"SegmentsPreview without contacts:read", []apitokens.Scope{apitokens.ScopeSegmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SegmentsPreview(ctx, &externalapi.PreviewSegmentInput{})
			return err
		}},
		{"AutomationPathPreviewsPreview without contacts:read", []apitokens.Scope{apitokens.ScopeAutomationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.AutomationPathPreviewsPreview(ctx, &externalapi.PathPreviewInput{ContactID: entityIDString(1), Version: externalapi.PathPreviewVersionLive},
				externalapi.AutomationPathPreviewsPreviewParams{AutomationID: entityIDString(1)})
			return err
		}},
		{"SegmentsGet", []apitokens.Scope{apitokens.ScopeSegmentsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentID: entityIDString(1)})
			return err
		}},
		{"SegmentsCreate", []apitokens.Scope{apitokens.ScopeSegmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SegmentsCreate(ctx, &externalapi.CreateSegmentInput{Name: "x", Condition: testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[]}`)}, externalapi.SegmentsCreateParams{})
			return err
		}},
		{"SegmentsUpdate", []apitokens.Scope{apitokens.ScopeSegmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{}, externalapi.SegmentsUpdateParams{SegmentID: entityIDString(1), IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"SegmentsArchive", []apitokens.Scope{apitokens.ScopeSegmentsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentID: entityIDString(1)})
			return err
		}},
		{"TopicsList", []apitokens.Scope{apitokens.ScopeTopicsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TopicsList(ctx, externalapi.TopicsListParams{})
			return err
		}},
		{"TopicsGet", []apitokens.Scope{apitokens.ScopeTopicsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TopicsGet(ctx, externalapi.TopicsGetParams{TopicID: entityIDString(1)})
			return err
		}},
		{"TopicsCreate", []apitokens.Scope{apitokens.ScopeTopicsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TopicsCreate(ctx, &externalapi.CreateTopicInput{Name: "x"}, externalapi.TopicsCreateParams{})
			return err
		}},
		{"TopicsUpdate", []apitokens.Scope{apitokens.ScopeTopicsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{}, externalapi.TopicsUpdateParams{TopicID: entityIDString(1), IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"TopicsArchive", []apitokens.Scope{apitokens.ScopeTopicsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: entityIDString(1)})
			return err
		}},
		{"TopicsUnarchive", []apitokens.Scope{apitokens.ScopeTopicsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: entityIDString(1)})
			return err
		}},
		{"EmailBroadcastsArchive", []apitokens.Scope{apitokens.ScopeBroadcastsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: entityIDString(1)})
			return err
		}},
		{"EmailBroadcastsUnarchive", []apitokens.Scope{apitokens.ScopeBroadcastsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.EmailBroadcastsUnarchive(ctx, externalapi.EmailBroadcastsUnarchiveParams{BroadcastID: entityIDString(1)})
			return err
		}},
		{"ConnectionsCreateCheck", []apitokens.Scope{apitokens.ScopeIntegrationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.ConnectionsCreateCheck(ctx, externalapi.ConnectionsCreateCheckParams{ConnectionID: entityIDString(1)})
			return err
		}},
		{"IntegrationsGet", []apitokens.Scope{apitokens.ScopeIntegrationsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.IntegrationsGet(ctx, externalapi.IntegrationsGetParams{IntegrationID: entityIDString(1)})
			return err
		}},
		{"IntegrationsCreate", []apitokens.Scope{apitokens.ScopeIntegrationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.IntegrationsCreate(ctx, &externalapi.CreateIntegrationInput{Name: "x", Config: smtpInput(entityIDString(1))}, externalapi.IntegrationsCreateParams{})
			return err
		}},
		{"IntegrationsUpdate", []apitokens.Scope{apitokens.ScopeIntegrationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.IntegrationsUpdate(ctx, &externalapi.UpdateIntegrationInput{Name: externalapi.NewOptName("x")}, externalapi.IntegrationsUpdateParams{IntegrationID: entityIDString(1)})
			return err
		}},
		{"IntegrationsDelete", []apitokens.Scope{apitokens.ScopeIntegrationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(1)})
		}},
		{"RulesDelete", []apitokens.Scope{apitokens.ScopeAutomationsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.RulesDelete(ctx, externalapi.RulesDeleteParams{RuleID: entityIDString(1)})
		}},
		{"CapturedMessagesList", []apitokens.Scope{apitokens.ScopeCapturedMessagesWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.CapturedMessagesList(ctx, externalapi.CapturedMessagesListParams{})
			return err
		}},
		{"CapturedMessagesGet", []apitokens.Scope{apitokens.ScopeCapturedMessagesWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.CapturedMessagesGet(ctx, externalapi.CapturedMessagesGetParams{CapturedMessageID: entityIDString(1)})
			return err
		}},
		{"CapturedMessagesDelete", []apitokens.Scope{apitokens.ScopeCapturedMessagesRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.CapturedMessagesDelete(ctx, externalapi.CapturedMessagesDeleteParams{CapturedMessageID: entityIDString(1)})
		}},
		{"CapturedMessagesDeleteAll", []apitokens.Scope{apitokens.ScopeCapturedMessagesRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.CapturedMessagesDeleteAll(ctx)
		}},
		{"TrackingDomainsCreate", []apitokens.Scope{apitokens.ScopeTrackingDomainsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.TrackingDomainsCreate(ctx, &externalapi.SetTrackingDomainInput{Host: "links.acme.com"}, externalapi.TrackingDomainsCreateParams{})
			return err
		}},
		{"TrackingDomainsList", []apitokens.Scope{apitokens.ScopeTrackingDomainsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TrackingDomainsList(ctx)
			return err
		}},
		{"SendingDomainsGet", []apitokens.Scope{apitokens.ScopeSendingDomainsWrite}, func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(1)})
			return err
		}},
		{"SendingDomainsCreate", []apitokens.Scope{apitokens.ScopeSendingDomainsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: "x.example.com"}, externalapi.SendingDomainsCreateParams{})
			return err
		}},
		{"SendingDomainsUpdate", []apitokens.Scope{apitokens.ScopeSendingDomainsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{}, externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(1)})
			return err
		}},
		{"SendingDomainsVerify", []apitokens.Scope{apitokens.ScopeSendingDomainsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			_, err := c.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: entityIDString(1)})
			return err
		}},
		{"SendingDomainsDelete", []apitokens.Scope{apitokens.ScopeSendingDomainsRead}, func(ctx context.Context, c *externalapi.Client) error {
			// test writes: a token without the scope is refused before anything is written
			return c.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: entityIDString(1)})
		}},
	}
}

// Each operation declares the scope it needs in the contract: a token that holds another one, the
// other half of the same resource included, is refused.
func TestExternalOperationsRefuseATokenWithoutTheirScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, tc := range slices.Concat(audienceScopeRefusals(t), enrollmentScopeRefusals(t), deliveryScopeRefusals(t), workspaceResultScopeRefusals(), adSpendScopeRefusals()) {
		t.Run(tc.operation, func(t *testing.T) {
			err := tc.call(t.Context(), env.ExternalScoped(t, tc.scopes...))

			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		})
	}
}
