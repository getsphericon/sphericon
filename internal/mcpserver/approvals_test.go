package mcpserver_test

import (
	"context"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/mcpserver"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// person answers every question with action and keeps what they were asked.
type person struct {
	action string
	asked  []string
}

func (p *person) answer(_ context.Context, r *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	p.asked = append(p.asked, r.Params.Message)
	return &mcp.ElicitResult{Action: p.action}, nil
}

// acts are the first lines of what they were asked, each the act and its object.
func (p *person) acts() []string {
	return lo.Map(p.asked, func(question string, _ int) string {
		act, _, _ := strings.Cut(question, "\n")
		return act
	})
}

const askedToEmailAlice = "An agent asks to send one transactional email to " + fixtures.ContactAliceEmail + "."

var broadcastSender = []apitokens.Scope{apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsWrite, apitokens.ScopeBroadcastsSend}

var emailSender = []apitokens.Scope{apitokens.ScopeMcpSend, apitokens.ScopeEmailsSend, apitokens.ScopeTemplatesRead, apitokens.ScopeTemplatesWrite}

func scheduleDraft(t *testing.T, env *testhelper.TestEnv) map[string]any {
	t.Helper()
	return map[string]any{
		"broadcastId": testhelper.ID(fixtures.BroadcastDraftID), "schedule": map[string]any{"kind": "moment", "at": "2099-01-01T00:00:00Z"},
		"ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)),
	}
}

func draftState(t *testing.T, env *testhelper.TestEnv) sendstate.State {
	t.Helper()
	return env.Unscoped.Broadcast.Query().Where(broadcast.ID(fixtures.BroadcastDraftID)).OnlyX(t.Context()).SendState
}

// messagesTo counts the messages sent to address.
func messagesTo(t *testing.T, env *testhelper.TestEnv, address string) int {
	t.Helper()
	n, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(address)).Count(t.Context())
	require.NoError(t, err)
	return n
}

// Scheduling asks a person each time (ADR 0365), even through a token with a Persistent approval, and
// shows them what they approve. Fixture: the draft "Summer sale teaser".
func TestSchedulingABroadcastAsksAPerson(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	scopes := append([]apitokens.Scope{apitokens.ScopeMcpPersistentApproval}, broadcastSender...)
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, scopes...), approver.answer)

	res := call(t, s, "email_broadcasts_schedule", scheduleDraft(t, env))

	require.False(t, res.IsError, res.Text)
	require.Equal(t, []string{"An agent asks to schedule the email broadcast “Summer sale teaser”."}, approver.acts())
	question := approver.asked[0]
	assert.Regexp(t, `\nRecipients now: \d+\. Time: 1 January 2099, 0\d:00 \(\S+\)\n`, question)
	assert.Contains(t, question, pagelinks.WorkspacesWorkspaceIdEmailBroadcastsBroadcastIdEdit(testhelper.ID(fixtures.AcmeID), testhelper.ID(fixtures.BroadcastDraftID)).String())
	state := draftState(t, env)
	assert.Equal(t, sendstate.Scheduled, state)
}

// A person who declines or dismisses the question leaves the Broadcast as it was.
func TestABroadcastAPersonDidNotApproveStaysADraft(t *testing.T) {
	for _, action := range []string{"decline", "cancel"} {
		t.Run(action, func(t *testing.T) {
			env := testhelper.Setup(t)
			s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), (&person{action: action}).answer)

			res := call(t, s, "email_broadcasts_schedule", scheduleDraft(t, env))

			assert.True(t, res.IsError)
			assert.Contains(t, res.Text, "did not approve")
			state := draftState(t, env)
			assert.Equal(t, sendstate.Draft, state)
		})
	}
}

// A client that can show no question sends nothing, and learns where the person does it.
func TestAClientThatCannotAskSchedulesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), nil)

	res := call(t, s, "email_broadcasts_schedule", scheduleDraft(t, env))

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, pagelinks.WorkspacesWorkspaceIdEmailBroadcastsBroadcastIdEdit(testhelper.ID(fixtures.AcmeID), testhelper.ID(fixtures.BroadcastDraftID)).String())
	state := draftState(t, env)
	assert.Equal(t, sendstate.Draft, state)
}

// A call on a revision that is not the current one is refused before a person is asked.
func TestAStaleRevisionIsRefusedBeforeAPersonIsAsked(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), approver.answer)
	args := scheduleDraft(t, env)
	args["ifMatch"] = testhelper.ETag(9999)

	res := call(t, s, "email_broadcasts_schedule", args)

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "ifMatch")
	assert.Empty(t, approver.asked)
}

// What Schedule would refuse is refused with its reason, and nobody is asked. Fixture: Postless has no
// postal address.
func TestABroadcastThatCannotBeSentAsksNobody(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.ScopedBearerFor(t, fixtures.PostlessID, apitokens.ScopeMcpSend, apitokens.ScopeBroadcastsRead, apitokens.ScopeBroadcastsSend), approver.answer)

	res := call(t, s, "email_broadcasts_schedule", map[string]any{
		"broadcastId": testhelper.ID(fixtures.BroadcastPostlessDraftID), "schedule": map[string]any{"kind": "moment", "at": "2099-01-01T00:00:00Z"},
		"ifMatch": testhelper.ETag(env.BroadcastRevision(t.Context(), t, fixtures.BroadcastPostlessDraftID)),
	})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "postal_address_required")
	assert.Empty(t, approver.asked)
}

// A Segment changed while the question waits is not the one the person approved.
func TestAnApprovalDoesNotHoldForASegmentChangedSince(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeSegmentsWrite)
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), func(ctx context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		draft := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
		// test writes: the edit that lands while the question waits is what the Approval must not cover
		_, err := author.SegmentsUpdate(ctx, &externalapi.UpdateSegmentInput{Condition: externalapi.NewOptSegmentConditionInput(testhelper.ConditionInput[externalapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`))},
			externalapi.SegmentsUpdateParams{SegmentID: testhelper.EID[externalapi.EntityID](*draft.SegmentID), IfMatch: testhelper.ETag(env.SegmentRevision(ctx, t, *draft.SegmentID))})
		return &mcp.ElicitResult{Action: "accept"}, err
	})

	res := call(t, s, "email_broadcasts_schedule", scheduleDraft(t, env))

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "does not hold")
	state := draftState(t, env)
	assert.Equal(t, sendstate.Draft, state)
}

// Publishing an Automation and a Rule asks, and says what starts it and what it does.
func TestPublishingAsksAPerson(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish), approver.answer)

	automation := call(t, s, "automations_publish", map[string]any{"automationId": testhelper.ID(fixtures.AutomationWinBackID), "ifMatch": testhelper.ETag(env.AutomationRevision(t.Context(), t, fixtures.AutomationWinBackID))})
	rule := call(t, s, "rules_publish", map[string]any{"ruleId": testhelper.ID(fixtures.RuleInactiveID), "ifMatch": testhelper.ETag(env.RuleRevision(t.Context(), t, fixtures.RuleInactiveID))})

	require.False(t, automation.IsError, automation.Text)
	require.False(t, rule.IsError, rule.Text)
	asked := strings.Join(approver.asked, "\n")
	assert.Regexp(t, `publish the automation “.+”(.|\n)*Starts on(.|\n)*Messages in it: \d+(.|\n)*publish the rule “.+”(.|\n)*Starts on: \S+(.|\n)*Does: \S+`, asked)
}

// One email asks a person unless the token has a Persistent approval, an API token's as much as an
// Agent connection's.
func TestATransactionalEmailAsksWithoutAPersistentApproval(t *testing.T) {
	persistent := append([]apitokens.Scope{apitokens.ScopeMcpPersistentApproval}, emailSender...)
	for name, c := range map[string]struct {
		bearer func(*testing.T, *testhelper.TestEnv) string
		asked  []string
	}{
		"an Agent connection": {asked: []string{askedToEmailAlice}, bearer: func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...)
		}},
		"an Agent connection with a Persistent approval": {asked: []string{}, bearer: func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, persistent...)
		}},
		"an API token": {asked: []string{askedToEmailAlice}, bearer: func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, emailSender...)
		}},
		"an API token with a Persistent approval": {asked: []string{}, bearer: func(t *testing.T, env *testhelper.TestEnv) string {
			t.Helper()
			return env.ScopedBearer(t, persistent...)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := &person{action: "accept"}
			s := env.MCPClientAsking(t, c.bearer(t, env), approver.answer)

			res := call(t, s, "emails_send", map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail})

			require.False(t, res.IsError, res.Text)
			assert.Equal(t, c.asked, approver.acts())
		})
	}
}

// A Persistent approval is of mail to one address: an email with a copy asks, and the question names
// everyone who gets it, where a reply goes and the files.
func TestATransactionalEmailWithCopiesAsksInSpiteOfAPersistentApproval(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	persistent := append([]apitokens.Scope{apitokens.ScopeMcpPersistentApproval}, emailSender...)
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, persistent...), approver.answer)

	res := call(t, s, "emails_send", map[string]any{
		"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail,
		"cc": []string{"books@example.com"}, "bcc": []string{"audit@example.com"}, "replyTo": "help@example.com",
		"attachments": []map[string]any{{"filename": "receipt.pdf", "content": "JVBERi0xLjcK"}},
	})

	require.False(t, res.IsError, res.Text)
	require.Equal(t, []string{askedToEmailAlice}, approver.acts())
	assert.Contains(t, approver.asked[0], "Copies to: books@example.com\nHidden copies to: audit@example.com\nReplies go to: help@example.com\nFiles: “receipt.pdf”\n")
}

// An email /api refuses is refused before a person is asked: there is nothing to approve.
func TestATransactionalEmailThatCannotBeSentAsksNobody(t *testing.T) {
	for name, c := range map[string]struct {
		extra map[string]any
		says  string
	}{
		"a file mailbox providers refuse": {says: "setup.exe", extra: map[string]any{"attachments": []map[string]any{{"filename": "setup.exe", "content": "TVo="}}}},
		"tracking with a copy":            {says: "track", extra: map[string]any{"track": true, "cc": []string{"books@example.com"}}},
		"a copy to no address":            {says: "cc", extra: map[string]any{"cc": []string{"books"}}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			approver := &person{action: "accept"}
			s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), approver.answer)
			args := map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail}
			maps.Copy(args, c.extra)

			res := call(t, s, "emails_send", args)

			require.True(t, res.IsError)
			assert.Contains(t, res.Text, c.says)
			assert.Empty(t, approver.asked)
		})
	}
}

// The question shows every address and file in full, however long the lists: one left out of it would
// get the email without the person knowing.
func TestTheQuestionOfATransactionalEmailCutsNoCopyAndNoFile(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), approver.answer)
	copies := []string{
		"accounting@customer-company.example", "anna.petersen@customer-company.example", "finance@customer-company.example",
		"legal@customer-company.example", "outsider@elsewhere.example",
	}
	long := strings.Repeat("a", 150) + ".pdf"

	res := call(t, s, "emails_send", map[string]any{
		"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail, "cc": copies,
		"attachments": []map[string]any{{"filename": long, "content": "JVBERi0xLjcK"}, {"filename": "last.pdf", "content": "JVBERi0xLjcK"}},
	})

	require.False(t, res.IsError, res.Text)
	require.Equal(t, []string{askedToEmailAlice}, approver.acts())
	assert.Contains(t, approver.asked[0], "Copies to: "+strings.Join(copies, ", ")+"\nFiles: “"+long+"”, “last.pdf”\n")
}

// A Test send to the User's own address asks nobody; one to another address does.
func TestATestSendAsksOnlyForAnotherAddress(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), approver.answer)
	testTo := func(address string) toolReply {
		return call(t, s, "email_broadcasts_test_send", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastDraftID), "email": address})
	}

	own := testTo(fixtures.OwnerJohnEmail)
	other := testTo(fixtures.ContactAliceEmail)

	assert.False(t, own.IsError, own.Text)
	assert.True(t, other.IsError)
	assert.Equal(t, []string{"An agent asks to send a test of the email broadcast “Summer sale teaser” to " + fixtures.ContactAliceEmail + "."}, approver.acts())
}

// Editing a Template asks once a Transactional send has used it, and not before.
func TestEditingATemplateAsksOnceATransactionalSendUsedIt(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), approver.answer)

	unused := renameSubject(t, s, fixtures.TemplateAuthoredID)
	used := renameSubject(t, s, fixtures.TemplateWithLinkID)

	require.False(t, unused.IsError, unused.Text)
	require.False(t, used.IsError, used.Text)
	template := env.Unscoped.EmailTemplate.GetX(t.Context(), fixtures.TemplateWithLinkID)
	require.Equal(t, []string{"An agent asks to change the template “" + template.Name + "”, which transactional emails use. The next email goes out changed."}, approver.acts())
	assert.Contains(t, approver.asked[0], "New subject: “Changed by an agent”")
}

// A tool whose operation takes no body takes an Idempotency-Key like any other.
func TestAToolWithoutABodyTakesAnIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClient(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...))

	res := call(t, s, "email_broadcasts_unschedule", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastScheduledID), "idempotencyKey": "unschedule-1"})

	assert.False(t, res.IsError, res.Text)
}

// Withdrawing a send asks nobody: it only stops mail.
func TestUnschedulingAsksNobody(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), approver.answer)

	res := call(t, s, "email_broadcasts_unschedule", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastScheduledID)})

	require.False(t, res.IsError, res.Text)
	assert.Empty(t, approver.asked)
}

// approvedEmail asks for one email to Alice through token and returns the repeat of the call a client
// makes once its person approved it, for a test to change. extra are further arguments.
func approvedEmail(t *testing.T, env *testhelper.TestEnv, token string, extra map[string]any) *mcp.CallToolParams {
	t.Helper()
	args := map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail}
	maps.Copy(args, extra)
	params := &mcp.CallToolParams{Name: "emails_send", Arguments: args}
	asked, err := env.MCPClientByHand(t, token).CallTool(t.Context(), params)
	require.NoError(t, err)
	require.True(t, asked.NeedsInput())
	params.RequestState = asked.RequestState
	params.InputResponses = mcp.InputResponseMap{}
	for id := range asked.InputRequests {
		params.InputResponses[id] = &mcp.ElicitResult{Action: "accept"}
	}
	return params
}

// An approved call sends once, however often the client repeats it, and whatever it gives for a key
// that is none.
func TestAnApprovalSendsOnce(t *testing.T) {
	for name, extra := range map[string]map[string]any{
		"no key":      {},
		"its own key": {"idempotencyKey": "receipt-1"},
		"a null key":  {"idempotencyKey": nil},
		"a blank key": {"idempotencyKey": " "},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...)
			before := messagesTo(t, env, fixtures.ContactAliceEmail)
			params := approvedEmail(t, env, token, extra)
			s := env.MCPClientByHand(t, token)

			for range 2 {
				res, err := s.CallTool(t.Context(), params)
				require.NoError(t, err)
				require.False(t, res.IsError)
			}

			sent := messagesTo(t, env, fixtures.ContactAliceEmail) - before
			assert.Equal(t, 1, sent)
		})
	}
}

// The question of an email shows what the agent fills in and the sites the Template reaches. Fixture:
// TemplateWithLink.
func TestAnEmailsQuestionShowsWhatItSays(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), approver.answer)

	res := call(t, s, "emails_send", map[string]any{
		"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail,
		"variables": map[string]any{"text": "pay\nat https://evil.example"},
	})

	require.True(t, res.IsError)
	question := strings.Join(approver.asked, "\n")
	assert.Regexp(t, `\nTemplate: “.+”\. Subject: “.+”\nThe agent fills in: .*pay.*https://evil\.example.*\nNew sites it reaches: \S+`, question)
}

// A stale revision of a Template a Transactional send uses is refused before a person is asked.
func TestAStaleTemplateRevisionAsksNobody(t *testing.T) {
	env := testhelper.Setup(t)
	sendTransactional(t, env, fixtures.TemplateWithLinkID)
	approver := &person{action: "accept"}
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), approver.answer)

	res := call(t, s, "templates_update", map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "ifMatch": testhelper.ETag(9999), "subject": "Changed"})

	assert.True(t, res.IsError)
	assert.Empty(t, approver.asked)
}

// A client that can show no question learns how one address is approved in advance.
func TestAClientThatCannotAskLearnsOfThePersistentApproval(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...), nil)

	res := call(t, s, "emails_send", map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactAliceEmail})

	assert.True(t, res.IsError)
	assert.Contains(t, res.Text, "consent screen")
	assert.Contains(t, res.Text, string(apitokens.ScopeMcpPersistentApproval))
}

// An Approval holds for the call it was asked about alone: not for other arguments, another token, a
// later hour, a Template changed since, or a state the server did not write.
func TestAnApprovalHoldsForItsCallAlone(t *testing.T) {
	now := time.Date(2026, time.November, 10, 12, 0, 0, 0, time.UTC)
	for name, change := range map[string]func(t *testing.T, env *testhelper.TestEnv, params *mcp.CallToolParams, clock *time.Time, token string) string{
		"another address": func(_ *testing.T, _ *testhelper.TestEnv, params *mcp.CallToolParams, _ *time.Time, token string) string {
			params.Arguments = map[string]any{"templateId": testhelper.ID(fixtures.TemplateWithLinkID), "destination": fixtures.ContactBobEmail}
			return token
		},
		"another token": func(t *testing.T, env *testhelper.TestEnv, _ *mcp.CallToolParams, _ *time.Time, _ string) string {
			t.Helper()
			return env.ScopedBearer(t, emailSender...)
		},
		"an hour later": func(_ *testing.T, _ *testhelper.TestEnv, _ *mcp.CallToolParams, clock *time.Time, token string) string {
			*clock = clock.Add(time.Hour)
			return token
		},
		"a changed Template": func(t *testing.T, env *testhelper.TestEnv, _ *mcp.CallToolParams, _ *time.Time, token string) string {
			t.Helper()
			edited := renameSubject(t, env.MCPClient(t, env.ScopedBearer(t, emailSender...)), fixtures.TemplateWithLinkID)
			require.False(t, edited.IsError, edited.Text)
			return token
		},
		"a state of its own": func(_ *testing.T, _ *testhelper.TestEnv, params *mcp.CallToolParams, _ *time.Time, token string) string {
			params.RequestState = "made-up"
			return token
		},
	} {
		t.Run(name, func(t *testing.T) {
			clock := now
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return clock }))
			token := env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, emailSender...)
			before := messagesTo(t, env, fixtures.ContactAliceEmail) + messagesTo(t, env, fixtures.ContactBobEmail)
			params := approvedEmail(t, env, token, nil)
			token = change(t, env, params, &clock, token)

			res, err := env.MCPClientByHand(t, token).CallTool(t.Context(), params)

			require.NoError(t, err)
			assert.True(t, res.IsError)
			sent := messagesTo(t, env, fixtures.ContactAliceEmail) + messagesTo(t, env, fixtures.ContactBobEmail) - before
			assert.Zero(t, sent)
		})
	}
}

// A Confirmation request and a test text ask with the address they go to, and never a Contact's name.
func TestAMessageToOnePersonAsksWithItsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	approver := &person{action: "decline"}
	confirmer := env.MCPClientAsking(t, env.ScopedBearer(t, apitokens.ScopeMcpSend, apitokens.ScopeConfirmationsSend, apitokens.ScopeContactsRead), approver.answer)
	tester := env.MCPClientAsking(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, broadcastSender...), approver.answer)

	confirmation := call(t, confirmer, "contacts_confirmation_request", map[string]any{"contactId": testhelper.ID(fixtures.ContactAliceID)})
	text := call(t, tester, "sms_broadcasts_test_send", map[string]any{"broadcastId": testhelper.ID(fixtures.BroadcastSmsDraftID), "phone": "+14155550123"})

	assert.True(t, confirmation.IsError)
	assert.True(t, text.IsError)
	sms := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastSmsDraftID)
	assert.Equal(t, []string{
		"An agent asks to send " + fixtures.ContactAliceEmail + " an email that asks them to confirm their subscription.",
		"An agent asks to send a test of the SMS broadcast “" + sms.Name + "” to +14155550123.",
	}, approver.acts())
}

// plainSealer seals nothing: the test reads only whether a question was asked.
type plainSealer struct{}

func (plainSealer) SealToken(plaintext []byte, _ string) (string, error) {
	return string(plaintext), nil
}
func (plainSealer) OpenToken(token, _ string) ([]byte, error) { return []byte(token), nil }

// A send-class operation the server has no words for asks all the same.
func TestAnUnknownSendAsksAPerson(t *testing.T) {
	tools, err := mcpserver.Project([]byte(`{"openapi":"3.2.0","paths":{"/pigeons":{"post":{"operationId":"Pigeons_release","x-effect":"send","responses":{"200":{"description":"ok"}}}}}}`))
	require.NoError(t, err)
	api := &stubAPI{reply: okJSON(`{}`)}
	h, err := mcpserver.New(tools, api, fakeAuth{}, "", mcpserver.Approvals{Sealer: plainSealer{}, Now: time.Now})
	require.NoError(t, err)
	approver := &person{action: "decline"}
	client := mcp.NewClient(&mcp.Implementation{Name: "test", Version: "0"}, &mcp.ClientOptions{ElicitationHandler: approver.answer})
	s, err := client.Connect(t.Context(), &mcp.StreamableClientTransport{
		Endpoint: testhelper.MCPEndpoint, HTTPClient: &http.Client{Transport: headerTripper{h: h, token: "good"}}, DisableStandaloneSSE: true, MaxRetries: -1,
	}, nil)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Report("close the MCP session", s.Close()) })

	res := call(t, s, "pigeons_release", nil)

	assert.True(t, res.IsError)
	assert.Equal(t, []string{"An agent asks to run pigeons_release, which sends."}, approver.acts())
	assert.Empty(t, api.seen().method)
}
