package site_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/throttle"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Globex has no verified Sending domain and Jane owns it: the Test send falls back to the
// System sender (ADR 0041).
func testSendAsJane(_ *testhelper.TestEnv, c *siteapi.Client, to string) (*siteapi.TestSendEmailBroadcastResult, error) {
	// test writes: the test send is the operation under test: every caller asserts its result, its refusal, its cap or the message it sends
	return c.SiteEmailBroadcastsTestSend(context.Background(), &siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(to)},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: idStr(fixtures.BroadcastGlobexID)})
}

// testSendOverHTTP is testSendAsJane's request sent by the User of email, answered whole: the
// generated client keeps no header of a refusal, and a rate limit is told in its headers.
func testSendOverHTTP(t *testing.T, env *testhelper.TestEnv, email, to string) *httptest.ResponseRecorder {
	t.Helper()
	path := fmt.Sprintf("/site/workspaces/%d/broadcasts/email/%s/test-send", fixtures.GlobexID, testhelper.ID(fixtures.BroadcastGlobexID))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, path, strings.NewReader(`{"email":"`+to+`"}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(testhelper.RequestCookie("JWT", env.SiteToken(t, email, nil)))
	rec := env.Serve(req)
	return rec
}

func TestSiteTestSendWithoutVerifiedDomainGoesFromTheSystemSenderToTheAskingUser(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)
	messagesBefore := env.Unscoped.OutboundMessage.Query().IDsX(t.Context())
	sentEventsBefore := env.Unscoped.Event.Query().Where(event.Action(systemevent.MessageSent)).IDsX(t.Context())

	res, err := testSendAsJane(env, c, fixtures.OwnerJaneEmail)
	require.NoError(t, err)

	got := res
	assert.Equal(t, siteapi.EmailAddress(testhelper.SystemFrom), got.From, "the response names the From it used")
	assert.Equal(t, siteapi.TestSendSenderSystem, got.Sender, "the System sender made it")

	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{fixtures.OwnerJaneEmail}, recipients)
	assert.Equal(t, testhelper.SystemFrom, sent[0].From.String())
	assert.Empty(t, env.CustomerMail.Messages(), "no Integration is involved")
	messagesAfter := env.Unscoped.OutboundMessage.Query().IDsX(t.Context())
	assert.ElementsMatch(t, messagesBefore, messagesAfter, "a Test send leaves no Outbound message")
	sentEventsAfter := env.Unscoped.Event.Query().Where(event.Action(systemevent.MessageSent)).IDsX(t.Context())
	assert.ElementsMatch(t, sentEventsBefore, sentEventsAfter, "and no message.sent Event")
	checklist := readSetupChecklist(t, c, idStr(fixtures.GlobexID))
	assert.True(t, checklist.CompletedAt.Null)
}

func TestSiteTestSendWithoutVerifiedDomainRefusesAnyOtherRecipient(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := testSendAsJane(env, c, "stranger@example.com")

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "your own address")
	assert.Empty(t, env.SystemMail.Messages())
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestSiteTestSendWithoutVerifiedDomainMatchesTheAskersAddressCaseInsensitively(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := testSendAsJane(env, c, "JANE@Globex.test")
	require.NoError(t, err)

	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, []string{fixtures.OwnerJaneEmail}, recipients)
}

func TestSiteTestSendFromTheSystemSenderIsCappedPerUserPerHour(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	for i := range throttle.TestSendPerUserHour {
		_, err := testSendAsJane(env, c, fixtures.OwnerJaneEmail)
		require.NoError(t, err, "send %d", i+1)
	}

	limited := testSendOverHTTP(t, env, fixtures.OwnerJaneEmail, fixtures.OwnerJaneEmail)
	require.Equal(t, http.StatusTooManyRequests, limited.Code, "the sixth Test send in an hour is refused")
	var problem siteapi.ProblemDetails
	require.NoError(t, problem.UnmarshalJSON(limited.Body.Bytes()))
	retryAfter, err := strconv.Atoi(limited.Header().Get("Retry-After"))
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(http.StatusTooManyRequests), problem.Status)
	policies := testhelper.RateLimitItems(t, limited.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"test-send": {"q": throttle.TestSendPerUserHour}}, policies)
	assert.Positive(t, retryAfter)
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, slices.Repeat([]string{fixtures.OwnerJaneEmail}, throttle.TestSendPerUserHour), recipients, "the refused one sent nothing")
}

func TestSiteTestSendFromTheSystemSenderIsCappedPerWorkspacePerDay(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	// Jane spends her hourly budget four times over, an hour apart: the Workspace's twenty.
	for round := range throttle.TestSendPerWorkspaceDay / throttle.TestSendPerUserHour {
		for i := range throttle.TestSendPerUserHour {
			_, err := testSendAsJane(env, jane, fixtures.OwnerJaneEmail)
			require.NoError(t, err, "round %d send %d", round, i+1)
		}
		clock.Advance(61 * time.Minute)
	}

	// Another User, with a budget of her own, is the Workspace's twenty-first.
	limited := testSendOverHTTP(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryEmail)
	require.Equal(t, http.StatusTooManyRequests, limited.Code)
	var problem siteapi.ProblemDetails
	require.NoError(t, problem.UnmarshalJSON(limited.Body.Bytes()))
	assert.Equal(t, siteapi.NewOptInt32(http.StatusTooManyRequests), problem.Status)
	policies := testhelper.RateLimitItems(t, limited.Header(), "RateLimit-Policy")
	assert.Equal(t, map[string]map[string]int{"test-send": {"q": throttle.TestSendPerWorkspaceDay}}, policies)
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	assert.Equal(t, slices.Repeat([]string{fixtures.OwnerJaneEmail}, throttle.TestSendPerWorkspaceDay), recipients, "the refused one sent nothing")
}

func TestSiteTestSendFromASuspendedWorkspaceIsRefusedWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.TestSendFrozenOwnerFranEmail)

	_, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: siteapi.EmailAddress(fixtures.TestSendFrozenOwnerFranEmail)},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.TestSendFrozenID), BroadcastId: idStr(fixtures.BroadcastTestSendFrozenDraftID)})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "suspended")
	tests := lo.Filter(env.SystemMail.Messages(), func(m messaging.EmailMessage, _ int) bool { return !strings.Contains(m.Subject, "suspended") })
	assert.Empty(t, tests, "no test send went out")
}

func TestSiteTestSendOnAnInstanceWithNoSystemSenderIsRefusedWithItsReason(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutSystemSender())
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := testSendAsJane(env, c, fixtures.OwnerJaneEmail)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "outbound mail is not configured")
}

func TestSiteTestSendFromASystemSenderWithNoFromIsRefusedNotSentWithAnEmptyOne(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithSystemSenderWithoutFrom())
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	_, err := testSendAsJane(env, c, fixtures.OwnerJaneEmail)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "outbound mail is not configured")
	assert.Empty(t, env.SystemMail.Messages())
}

func TestSiteTestSendWithAVerifiedDomainKeepsTheOrdinaryPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "anyone@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), BroadcastId: idStr(fixtures.BroadcastDraftID)})
	require.NoError(t, err)

	got := res
	assert.Equal(t, siteapi.EmailAddress("hello@codebasics.dev"), got.From, "the Workspace's own domain")
	assert.Equal(t, siteapi.TestSendSenderIntegration, got.Sender, "the Workspace's Integration made it")
	sent := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{"anyone@example.com"}, recipients, "through the Workspace's Integration, to an address the author names")
	assert.Empty(t, env.SystemMail.Messages())
	checklist := readSetupChecklist(t, c, acme())
	assert.True(t, checklist.CompletedAt.Null)
}

func TestSiteTestSendOfABroadcastOnATestInboxIsCapturedEvenToAnotherAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJaneEmail)

	res, err := c.SiteEmailBroadcastsTestSend(t.Context(), &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"},
		siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), BroadcastId: idStr(fixtures.BroadcastGlobexOnInboxID)})
	require.NoError(t, err)

	got := res
	assert.True(t, got.Captured, "the Broadcast's own Test inbox keeps it")
	assert.Equal(t, siteapi.TestSendSenderIntegration, got.Sender, "the Test inbox's Integration took it, not the System sender")
	assert.NotEmpty(t, got.From, "a captured preview still names the From it went out from")
	assert.Empty(t, env.SystemMail.Messages(), "not the System sender")
}
