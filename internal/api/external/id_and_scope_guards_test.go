package external_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// guardCase is one id-addressed operation; every guard refuses it with the same status: a
// missing scope with 403, a missing credential with 401 and a malformed id with 400.
type guardCase struct {
	name string
	call func(c *externalapi.Client, id externalapi.EntityID) error
}

// idGuardCases is every id-addressed operation: the ones below and the Topics.
func idGuardCases() []guardCase {
	return slices.Concat(resourceGuardCases(), topicGuardCases(), resultGuardCases(), adSpendGuardCases())
}

func resourceGuardCases() []guardCase {
	ctx := context.Background()
	return []guardCase{
		{"AutomationsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{AutomationID: id})
			return err
		}},
		{"AutomationsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{}, externalapi.AutomationsUpdateParams{AutomationID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"AutomationsArchive", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{AutomationID: id})
			return err
		}},
		{"AutomationsPublish", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"AutomationsDeactivate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{AutomationID: id})
			return err
		}},
		{"BroadcastsEmailGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.EmailBroadcastsGetParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{}, externalapi.EmailBroadcastsUpdateParams{IfMatch: testhelper.ETag(1), BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailTestSend", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the test send over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@example.com"}, externalapi.EmailBroadcastsTestSendParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsSmsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := testhelper.GetSMSBroadcast(ctx, c, externalapi.SMSBroadcastsGetParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsSmsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateSMSBroadcast(ctx, c, &externalapi.UpdateSMSBroadcastInput{}, externalapi.SMSBroadcastsUpdateParams{IfMatch: testhelper.ETag(1), BroadcastID: id})
			return err
		}},
		{"BroadcastsSmsTestSend", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the test send over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			return testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSMSBroadcastInput{Phone: "+14155550199"}, externalapi.SMSBroadcastsTestSendParams{BroadcastID: id})
		}},
		{"BroadcastsTelegramGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := testhelper.GetTelegramBroadcast(ctx, c, externalapi.TelegramBroadcastsGetParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsTelegramUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateTelegramBroadcast(ctx, c, &externalapi.UpdateTelegramBroadcastInput{}, externalapi.TelegramBroadcastsUpdateParams{IfMatch: testhelper.ETag(1), BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailSetSegment", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.EmailBroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)}, externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(1)), BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailGetSegment", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.EmailBroadcastsGetSegment(ctx, externalapi.EmailBroadcastsGetSegmentParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailDeleteSegment", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.EmailBroadcastsDeleteSegment(ctx, externalapi.EmailBroadcastsDeleteSegmentParams{IfMatch: testhelper.ETag(int64(1)), BroadcastID: id})
		}},
		{"BroadcastsEmailSchedule", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.EmailBroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}, externalapi.EmailBroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(1)), BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailUnschedule", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailCancel", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.EmailBroadcastsCancel(ctx, externalapi.EmailBroadcastsCancelParams{BroadcastID: id})
			return err
		}},
		{"BroadcastsEmailReport", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.EmailBroadcastsReport(ctx, externalapi.EmailBroadcastsReportParams{BroadcastID: id})
			return err
		}},
		{"ContactsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.ContactsGet(ctx, externalapi.ContactsGetParams{ContactID: id})
			return err
		}},
		{"ContactsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{}, externalapi.ContactsUpdateParams{ContactID: id, IfMatch: testhelper.ETag(1)})
			return err
		}},
		{"ContactsDelete", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ContactID: id})
		}},
		{"SegmentsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{SegmentID: id})
			return err
		}},
		{"SegmentsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{}, externalapi.SegmentsUpdateParams{SegmentID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"SegmentsArchive", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{SegmentID: id})
			return err
		}},
		{"SegmentsUnarchive", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsUnarchive(ctx, externalapi.SegmentsUnarchiveParams{SegmentID: id})
			return err
		}},
		{"TagsListForContact", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactID: id})
			return err
		}},
		{"TagsApply", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "vip"}, externalapi.TagsApplyParams{ContactID: id})
			return err
		}},
		{"TagsRemove", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactID: id, TagID: testhelper.EID[externalapi.EntityID](1)})
		}},
		{"TemplatesGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{TemplateID: id})
			return err
		}},
		{"TemplatesUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{}, externalapi.TemplatesUpdateParams{TemplateID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"TemplatesDelete", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{TemplateID: id})
		}},
		{"WebhooksGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{WebhookID: id})
			return err
		}},
		{"WebhooksUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{}, externalapi.WebhooksUpdateParams{WebhookID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"WebhooksDelete", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{WebhookID: id})
		}},
	}
}

// An id that is no public id of this Instance is refused (a 400 problem) before any handler runs,
// for every id-addressed operation: of the wrong form, or of the right form and not sealed under
// the Instance's id key. The typed client cannot spell one, so each call carries a sentinel id
// whose public form is swapped on the wire.
func TestExternalMalformedIDIsABadRequest(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.Scopes...)
	for _, bad := range []string{"abc", "99999999999999999999", "1.5", "-", "AAAAAAAAAAAAAAAAAAAAAA"} {
		c := env.ExternalVia(t, bearer, externalapi.WithRequestEditor(testhelper.RewriteURL(testhelper.ID(123456789), bad)))
		for _, tc := range idGuardCases() {
			t.Run(tc.name+"/"+bad, func(t *testing.T) {
				err := tc.call(c, entityIDString(123456789))
				testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			})
		}
	}
}

// A token holding only an unrelated scope is refused by every id-addressed
// operation before the id is even looked at.
func TestExternalIDOperationsRequireTheirScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTokensRead)
	for _, tc := range idGuardCases() {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call(c, entityIDString(1))
			testhelper.ExternalRefusal(t, err, http.StatusForbidden)
		})
	}
}

// An anonymous caller never reaches a handler.
func TestExternalIDOperationsRequireACredential(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalAnonymous(t)
	for _, tc := range idGuardCases() {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.call(c, entityIDString(1))
			testhelper.ExternalRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

func resultGuardCases() []guardCase {
	ctx := context.Background()
	return []guardCase{
		{"WorkspaceResultsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.WorkspaceResultsGet(ctx, externalapi.WorkspaceResultsGetParams{ResultID: id})
			return err
		}},
		{"WorkspaceResultsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.WorkspaceResultsUpdate(ctx, &externalapi.UpdateWorkspaceResultInput{}, externalapi.WorkspaceResultsUpdateParams{ResultID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"WorkspaceResultsDelete", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.WorkspaceResultsDelete(ctx, externalapi.WorkspaceResultsDeleteParams{ResultID: id})
		}},
	}
}

func adSpendGuardCases() []guardCase {
	return []guardCase{
		{"AdSpendDelete", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.AdSpendDelete(context.Background(), externalapi.AdSpendDeleteParams{AdSpendID: id})
		}},
		{"AdSpendLoadsUndo", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: the case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.AdSpendLoadsUndo(context.Background(), &externalapi.UndoAdSpendLoadInput{ConfirmedRows: 1}, externalapi.AdSpendLoadsUndoParams{AdSpendLoadID: id})
		}},
	}
}

func topicGuardCases() []guardCase {
	ctx := context.Background()
	return []guardCase{
		{"TopicsGet", func(c *externalapi.Client, id externalapi.EntityID) error {
			_, err := c.TopicsGet(ctx, externalapi.TopicsGetParams{TopicID: id})
			return err
		}},
		{"TopicsUpdate", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{}, externalapi.TopicsUpdateParams{TopicID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"TopicsArchive", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{TopicID: id})
			return err
		}},
		{"TopicsUnarchive", func(c *externalapi.Client, id externalapi.EntityID) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{TopicID: id})
			return err
		}},
	}
}
