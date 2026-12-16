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
	call func(c *externalapi.Client, id externalapi.EntityId) error
}

// idGuardCases is every id-addressed operation: the ones below and the Topics.
func idGuardCases() []guardCase {
	return slices.Concat(resourceGuardCases(), topicGuardCases())
}

func resourceGuardCases() []guardCase {
	ctx := context.Background()
	return []guardCase{
		{"AutomationsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.AutomationsGet(ctx, externalapi.AutomationsGetParams{ID: id})
			return err
		}},
		{"AutomationsUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{}, externalapi.AutomationsUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"AutomationsArchive", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsArchive(ctx, externalapi.AutomationsArchiveParams{ID: id})
			return err
		}},
		{"AutomationsPublish", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"AutomationsDeactivate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.AutomationsDeactivate(ctx, externalapi.AutomationsDeactivateParams{ID: id})
			return err
		}},
		{"BroadcastsEmailGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := testhelper.GetEmailBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: id})
			return err
		}},
		{"BroadcastsEmailUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateEmailBroadcast(ctx, c, &externalapi.UpdateEmailBroadcastInput{}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(1), ID: id})
			return err
		}},
		{"BroadcastsEmailTestSend", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: the test send over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.TestSendEmailBroadcast(ctx, c, &externalapi.TestSendEmailBroadcastInput{Email: "qa@example.com"}, externalapi.BroadcastsTestSendParams{ID: id})
			return err
		}},
		{"BroadcastsSmsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := testhelper.GetSMSBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: id})
			return err
		}},
		{"BroadcastsSmsUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateSMSBroadcast(ctx, c, &externalapi.UpdateSmsBroadcastInput{}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(1), ID: id})
			return err
		}},
		{"BroadcastsSmsTestSend", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: the test send over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			return testhelper.TestSendSMSBroadcast(ctx, c, &externalapi.TestSendSmsBroadcastInput{Phone: "+14155550199"}, externalapi.BroadcastsTestSendParams{ID: id})
		}},
		{"BroadcastsTelegramGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := testhelper.GetTelegramBroadcast(ctx, c, externalapi.BroadcastsGetParams{ID: id})
			return err
		}},
		{"BroadcastsTelegramUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: the update over /api is the operation under test: a foreign or malformed id and a missing scope are refused
			_, err := testhelper.UpdateTelegramBroadcast(ctx, c, &externalapi.UpdateTelegramBroadcastInput{}, externalapi.BroadcastsUpdateParams{IfMatch: testhelper.ETag(1), ID: id})
			return err
		}},
		{"BroadcastsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.BroadcastsGet(ctx, externalapi.BroadcastsGetParams{ID: id})
			return err
		}},
		{"BroadcastsSetSegment", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: entityIDString(fixtures.SegmentAllContactsAcmeID)}, externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(1)), ID: id})
			return err
		}},
		{"BroadcastsSchedule", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: testhelper.ExternalMoment(time.Now().Add(time.Hour))}, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(1)), ID: id})
			return err
		}},
		{"BroadcastsUnschedule", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: id})
			return err
		}},
		{"BroadcastsCancel", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.BroadcastsCancel(ctx, externalapi.BroadcastsCancelParams{ID: id})
			return err
		}},
		{"BroadcastsReport", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.BroadcastsReport(ctx, externalapi.BroadcastsReportParams{ID: id})
			return err
		}},
		{"ContactsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.ContactsGet(ctx, externalapi.ContactsGetParams{ID: id})
			return err
		}},
		{"ContactsUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.ContactsUpdate(ctx, &externalapi.UpdateContactInput{}, externalapi.ContactsUpdateParams{ID: id, IfMatch: testhelper.ETag(1)})
			return err
		}},
		{"ContactsDelete", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.ContactsDelete(ctx, externalapi.ContactsDeleteParams{ID: id})
		}},
		{"SegmentsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.SegmentsGet(ctx, externalapi.SegmentsGetParams{ID: id})
			return err
		}},
		{"SegmentsUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{}, externalapi.SegmentsUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"SegmentsArchive", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsArchive(ctx, externalapi.SegmentsArchiveParams{ID: id})
			return err
		}},
		{"SegmentsUnarchive", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.SegmentsUnarchive(ctx, externalapi.SegmentsUnarchiveParams{ID: id})
			return err
		}},
		{"TagsListForContact", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.TagsListForContact(ctx, externalapi.TagsListForContactParams{ContactId: id})
			return err
		}},
		{"TagsApply", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TagsApply(ctx, &externalapi.ApplyTagInput{Name: "vip"}, externalapi.TagsApplyParams{ContactId: id})
			return err
		}},
		{"TagsRemove", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.TagsRemove(ctx, externalapi.TagsRemoveParams{ContactId: id, TagId: testhelper.EID[externalapi.EntityId](1)})
		}},
		{"TemplatesGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.TemplatesGet(ctx, externalapi.TemplatesGetParams{ID: id})
			return err
		}},
		{"TemplatesUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TemplatesUpdate(ctx, &externalapi.UpdateTemplateInput{}, externalapi.TemplatesUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"TemplatesDelete", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.TemplatesDelete(ctx, externalapi.TemplatesDeleteParams{ID: id})
		}},
		{"WebhooksGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.WebhooksGet(ctx, externalapi.WebhooksGetParams{ID: id})
			return err
		}},
		{"WebhooksUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.WebhooksUpdate(ctx, &externalapi.UpdateWebhookInput{}, externalapi.WebhooksUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"WebhooksDelete", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			return c.WebhooksDelete(ctx, externalapi.WebhooksDeleteParams{ID: id})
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
		c := env.ExternalVia(t, bearer, testhelper.RewriteURL(testhelper.ID(123456789), bad))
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

func topicGuardCases() []guardCase {
	ctx := context.Background()
	return []guardCase{
		{"TopicsGet", func(c *externalapi.Client, id externalapi.EntityId) error {
			_, err := c.TopicsGet(ctx, externalapi.TopicsGetParams{ID: id})
			return err
		}},
		{"TopicsUpdate", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsUpdate(ctx, &externalapi.UpdateTopicInput{}, externalapi.TopicsUpdateParams{ID: id, IfMatch: testhelper.ETag(int64(1))})
			return err
		}},
		{"TopicsArchive", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsArchive(ctx, externalapi.TopicsArchiveParams{ID: id})
			return err
		}},
		{"TopicsUnarchive", func(c *externalapi.Client, id externalapi.EntityId) error {
			// test writes: each case is the request the guard tests send without a credential, without its scope or with a malformed id: the callers assert the refusal and that nothing is changed
			_, err := c.TopicsUnarchive(ctx, externalapi.TopicsUnarchiveParams{ID: id})
			return err
		}},
	}
}
