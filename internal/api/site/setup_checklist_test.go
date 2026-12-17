package site_test

import (
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/foxcpp/go-mockdns"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	todo = siteapi.SiteSetupStepStatusTodo
	done = siteapi.SiteSetupStepStatusDone
)

func setupChecklist(t *testing.T, email string, workspaceID siteapi.EntityId) *siteapi.SiteSetupProgress {
	t.Helper()
	return readSetupChecklist(t, testhelper.Setup(t).SiteActor(t, email), workspaceID)
}

func readSetupChecklist(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityId) *siteapi.SiteSetupProgress {
	t.Helper()
	out, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	return out
}

func TestSiteSetupChecklistRequiresAuth(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteAnonymous(t).SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.Error(t, err)
}

func TestSiteSetupChecklistHidesAForeignWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteSetupChecklistStates(t *testing.T) {
	tests := []struct {
		name        string
		owner       string
		workspaceID siteapi.EntityId
		want        siteapi.SiteSetupSteps
		complete    bool
	}{
		{"empty Workspace", fixtures.OwnerSallyEmail, testhelper.EID[siteapi.EntityId](fixtures.HooliID),
			siteapi.SiteSetupSteps{Integration: todo, Contact: todo}, false},
		{"Email with a domain awaiting verification", fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityId](fixtures.GlobexID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, false},
		{"Contacts without an Integration", fixtures.InitechOwnerOlgaEmail, testhelper.EID[siteapi.EntityId](fixtures.InitechID),
			siteapi.SiteSetupSteps{Integration: todo, Contact: done}, false},
		{"an already completed Workspace", fixtures.KrustyOwnerKentEmail, testhelper.EID[siteapi.EntityId](fixtures.KrustyID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, true},
		{"a Workspace that has never completed setup", fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityId](fixtures.AcmeID),
			siteapi.SiteSetupSteps{Integration: done, Contact: done}, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := setupChecklist(t, tc.owner, tc.workspaceID)
			assert.Equal(t, tc.want, got.Steps)
			assert.Equal(t, tc.complete, !got.CompletedAt.Null, "complete is having a moment")
		})
	}
}

func TestSiteSetupChecklistStaysIncompleteWithUnverifiedEmailAndAPhoneOnlyContact(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, "maya@brightpath.example")
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.SandboxID)
	read := func() *siteapi.SiteSetupProgress {
		t.Helper()
		out, err := c.SiteSetupChecklistGet(t.Context(), siteapi.SiteSetupChecklistGetParams{WorkspaceId: workspaceID})
		require.NoError(t, err)
		return out
	}

	_, err := c.SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Config: smtpInputAt(t, c, workspaceID, "smtp", "smtp.example.com", "test-password"),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	domain, err := c.SiteSendingDomainsCreate(t.Context(), &siteapi.CreateSendingDomainInput{
		Domain: "example.com",
	}, siteapi.SiteSendingDomainsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	require.False(t, domain.Verified)
	before := read()
	assert.Equal(t, siteapi.SiteSetupSteps{Integration: done, Contact: todo}, before.Steps)
	assert.True(t, before.CompletedAt.Null)

	_, err = c.SiteContactsCreate(t.Context(), &siteapi.SiteCreateContactInput{
		Phone: siteapi.NewOptString("+14155550123"),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)

	after := read()
	assert.True(t, after.CompletedAt.Null)
	assert.Equal(t, siteapi.SiteSetupSteps{Integration: done, Contact: done}, after.Steps)
}

func TestSiteSetupChecklistCountsATelegramBot(t *testing.T) {
	got := setupChecklist(t, fixtures.SabreOwnerSueEmail, testhelper.EID[siteapi.EntityId](fixtures.SabreID))

	assert.Equal(t, done, got.Steps.Integration)
}

func TestSiteSetupChecklistIgnoresTestInboxesAndArchivedIntegrations(t *testing.T) {
	got := setupChecklist(t, fixtures.HollowOwnerEmail, testhelper.EID[siteapi.EntityId](fixtures.HollowID))

	assert.Equal(t, siteapi.SiteSetupSteps{Integration: todo, Contact: done}, got.Steps)
	assert.True(t, got.CompletedAt.Null)
}

func TestSiteSetupChecklistCompletesOnTransactionalAcceptance(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	send := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	before := readSetupChecklist(t, owner, acme())
	require.True(t, before.CompletedAt.Null)

	sendEmail := func(key string) *externalapi.MessageResource {
		t.Helper()
		// test writes: the send is the operation whose acceptance completes the checklist once
		result, err := send.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
			TemplateId:  testhelper.EID[externalapi.EntityId](fixtures.TemplateWithVariablesID),
			Destination: "first@example.com",
		}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString(key)})
		require.NoError(t, err)
		require.Equal(t, externalapi.MessageDeliveryStateSent, result.DeliveryState)
		return result
	}
	first := sendEmail("first-send")
	completed := readSetupChecklist(t, owner, acme()).CompletedAt
	require.False(t, completed.Null)
	assert.Equal(t, time.Time(first.SentAt.Value), time.Time(completed.Value))

	clock.Advance(time.Minute)
	assert.Equal(t, first.ID, sendEmail("first-send").ID)
	assert.NotEqual(t, first.ID, sendEmail("second-send").ID)
	checklist := readSetupChecklist(t, owner, acme())
	assert.Equal(t, completed, checklist.CompletedAt)

	domain, err := owner.SiteSendingDomainsVerify(t.Context(), siteapi.SiteSendingDomainsVerifyParams{
		WorkspaceId: acme(), ID: idStr(fixtures.SendingDomainCodebasicsID),
	})
	require.NoError(t, err)
	assert.False(t, domain.Verified, "the sender lost verification")
	checklist = readSetupChecklist(t, owner, acme())
	assert.Equal(t, completed, checklist.CompletedAt)
}

func TestSiteSetupChecklistCompletesOnTelegramBroadcastAcceptance(t *testing.T) {
	env := testhelper.Setup(t)
	env.LacunaTelegram(t)
	owner := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	workspace := idStr(fixtures.LacunaID)
	draft := idStr(fixtures.BroadcastLacunaTelegramHelloID)
	before, err := owner.SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{
		WorkspaceId: workspace, ID: draft,
	})
	require.NoError(t, err)

	_, err = owner.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{
		Revision: before.Revision,
	}, siteapi.SiteBroadcastsSendParams{WorkspaceId: workspace, ID: draft})
	require.NoError(t, err)
	queued := readSetupChecklist(t, owner, workspace)
	assert.True(t, queued.CompletedAt.Null, "queued Broadcasts do not complete setup")

	env.DeliverQueuedBroadcasts(t)

	sent, err := owner.SiteTelegramBroadcastsGet(t.Context(), siteapi.SiteTelegramBroadcastsGetParams{
		WorkspaceId: workspace, ID: draft,
	})
	require.NoError(t, err)
	require.EqualValues(t, 4, sent.Stats.SentCount)
	checklist := readSetupChecklist(t, owner, workspace)
	assert.False(t, checklist.CompletedAt.Null, "Telegram acceptance needs no delivery receipt")
}

func TestSiteSetupChecklistCompletesOnAutomationAcceptanceForAnEventSuppliedRecipient(t *testing.T) {
	resolver := dnstest.Resolver(t, map[string]mockdns.Zone{
		"example.com.": {MX: []net.MX{{Host: "mail.example.com.", Pref: 10}}},
	})
	// A send step holds its Enrollment fence while the provider send uses a separate transaction.
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithMailResolver(resolver))
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the generated key is used to prove the Event source accepts the first recipient
	key := issueKey(t, owner, "segment")
	const recipient = "new-recipient@example.com"
	const event = `{
		"type":"track", "channel":"server", "userId":"new-recipient", "messageId":"first-payment-failed",
		"event":"payment_failed", "context":{"traits":{"email":"` + recipient + `"}}
	}`
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/sources/segment", strings.NewReader(event))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key.Key)
	result := env.Serve(req)
	require.Equal(t, http.StatusOK, result.Code, result.Body.String())
	before := readSetupChecklist(t, owner, acme())
	assert.True(t, before.CompletedAt.Null, "recording a new recipient does not complete setup")

	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})

	require.Contains(t, testhelper.MailRecipients(env.CustomerMail.Messages()), recipient)
	checklist := readSetupChecklist(t, owner, acme())
	assert.False(t, checklist.CompletedAt.Null)
}

func TestSiteSetupChecklistIgnoresARefusedTransactionalSend(t *testing.T) {
	env := testhelper.Setup(t)
	env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	send := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	// test writes: a send the provider refuses leaves the checklist incomplete
	_, err := send.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId:  testhelper.EID[externalapi.EntityId](fixtures.TemplateWithVariablesID),
		Destination: "first@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	checklist := readSetupChecklist(t, owner, acme())
	assert.True(t, checklist.CompletedAt.Null)
}
