package site_test

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/unsubscribe"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedheader"
)

var (
	testSendPixel = regexp.MustCompile(`/e/o/[A-Za-z0-9_.-]+`)
	testSendClick = regexp.MustCompile(`/e/c/[A-Za-z0-9_.-]+`)
)

// readerLinkTestSend is the Test send of Globex's draft with a link, through its Test inbox.
var readerLinkTestSend = siteapi.SiteEmailBroadcastsTestSendParams{WorkspaceID: eid(fixtures.GlobexID), BroadcastID: eid(fixtures.BroadcastGlobexReaderLinkID)}

// A Test send is the real mail (ADR 0256): the footer, the List-Unsubscribe headers, the wrapped
// links and the pixel of a send of the Broadcast. The author's footer has no unsubscribe line, so the
// system's is there, in the text part too, and no Link identity token is.
func TestSiteTestSendOnATestInboxCapturesTheMarketingMail(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"}

	result, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, readerLinkTestSend)

	require.NoError(t, err)
	assert.True(t, result.Captured)
	mail := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("stranger@example.com")).OnlyX(t.Context())
	assert.Equal(t, "[Test] Globex reader link", mail.Subject)
	assert.Contains(t, mail.HTML, "If you no longer wish to receive these emails, ")
	assert.Contains(t, mail.Text, "If you no longer wish to receive these emails, ")
	assert.Contains(t, mail.HTML, "unsubscribe or change your preferences")
	assert.Contains(t, mail.Text, "unsubscribe or change your preferences")
	assert.Regexp(t, testSendPixel, mail.HTML)
	assert.Regexp(t, testSendClick, mail.HTML)
	assert.NotContains(t, mail.HTML, "link_identity")
	headers := lo.SliceToMap(mail.Headers, func(h capturedheader.Header) (string, string) { return h.Name, h.Value })
	assert.Contains(t, headers["List-Unsubscribe"], "/e/u/")
	assert.Equal(t, "List-Unsubscribe=One-Click", headers["List-Unsubscribe-Post"])
}

// Every token of the mail is inert (ADR 0256): what following one answers, and that it records nothing,
// is TestInertTokensRecordNothing of internal/api/tracking.
func TestSiteTestSendCarriesInertTokensOnly(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, readerLinkTestSend)

	require.NoError(t, err)
	mail := env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("stranger@example.com")).OnlyX(t.Context())
	headers := lo.SliceToMap(mail.Headers, func(h capturedheader.Header) (string, string) { return h.Name, h.Value })
	open, err := env.Tracker.ReadOpen(tokenAfter(t, testSendPixel.FindString(mail.HTML), "/e/o/"))
	require.NoError(t, err)
	assert.True(t, open.Inert)
	click, err := env.Tracker.ReadClick(tokenAfter(t, testSendClick.FindString(mail.HTML), "/e/c/"))
	require.NoError(t, err)
	assert.True(t, click.Inert)
	left, err := env.Tracker.ReadUnsub(tokenAfter(t, testSendUnsubPath(t, headers["List-Unsubscribe"]), "/e/u/"))
	require.NoError(t, err)
	assert.True(t, left.Inert)
}

// A Test send records no Outbound message and no Event, and leaves the Broadcast and its recipients as
// they were.
func TestSiteTestSendRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	recorded := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	draft := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexReaderLinkID)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: "stranger@example.com"}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, readerLinkTestSend)

	require.NoError(t, err)
	messagesAfter := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	assert.ElementsMatch(t, messages, messagesAfter)
	recordedAfter := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
	assert.ElementsMatch(t, recorded, recordedAfter)
	recipients := env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(fixtures.BroadcastGlobexReaderLinkID)).IDsX(t.Context())
	assert.Empty(t, recipients)
	after := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastGlobexReaderLinkID)
	assert.Equal(t, draft.Revision, after.Revision)
	assert.Equal(t, draft.UpdatedAt, after.UpdatedAt)
}

// inertPreferenceToken is the token of the unsubscribe link a Test send of Globex carries.
func inertPreferenceToken(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	link, err := env.Tracker.InertUnsubscribeURL(fixtures.GlobexID)
	require.NoError(t, err)
	return tokenAfter(t, link, "/e/u/")
}

// The Preference page of a Test send's link says that it is a test, and names no one.
func TestSitePublicPreferencesReadOfATestSendSaysItIsATest(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: inertPreferenceToken(t, env)}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, page.Test)
	assert.False(t, page.Destination.Set)
	assert.Empty(t, page.Sources)
}

// Every button of that page answers that it was a test and records nothing.
func TestSitePublicPreferencesOfATestSendRecordNothing(t *testing.T) {
	for name, press := range map[string]func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error){
		"opt out": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			return visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
		},
		"return": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			form := &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
			return visitor.SitePublicPreferencesCreateReturn(ctx, form, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
		},
		"fresh link": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			return visitor.SitePublicPreferencesCreateFreshLink(ctx, siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
		},
		"confirmation request": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			return visitor.SitePublicPreferencesCreateConfirmationRequest(ctx, siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: token})
		},
		"tracking grant": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			return visitor.SitePublicPreferencesCreateEngagementTrackingGrant(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})
		},
		"tracking refusal": func(ctx context.Context, visitor *siteapi.Client, token string) (*siteapi.SitePreferenceResult, error) {
			return visitor.SitePublicPreferencesCreateEngagementTrackingRefusal(ctx, siteapi.SitePublicPreferencesCreateEngagementTrackingRefusalParams{Token: token})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			messages := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			recorded := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			unsubscribes := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			visitor := env.SiteAnonymous(t)

			result, err := press(t.Context(), visitor, inertPreferenceToken(t, env))

			require.NoError(t, err)
			assert.True(t, result.Test)
			messagesAfter := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			assert.ElementsMatch(t, messages, messagesAfter)
			recordedAfter := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			assert.ElementsMatch(t, recorded, recordedAfter)
			unsubscribesAfter := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.WorkspaceID(fixtures.GlobexID)).IDsX(t.Context())
			assert.ElementsMatch(t, unsubscribes, unsubscribesAfter)
		})
	}
}

var inertToken = regexp.MustCompile(`/e/([ocu])/[A-Za-z0-9_.-]+`)

// comparedDoc is a document with a merge tag and a button.
const comparedDoc = `[{"type":"paragraph","content":[{"type":"text","text":"Hello ","styles":{}},{"type":"variable","props":{"name":"first_name"}}]},` +
	`{"type":"button","props":{"text":"Shop the sale","url":"https://shop.example/sale"}}]`

// capturedTestSend is the HTML of a Test send of a Globex Broadcast with the document, as its Test inbox
// captured it.
func capturedTestSend(t *testing.T, env *testhelper.TestEnv, doc string) string {
	t.Helper()
	module := testhelper.Module[*broadcasts.Module](env)
	// test writes: the save that renders the body is part of the rule: a Preview is what a Test send of the saved content captured
	draft, err := module.Create(t.Context(), asJane(env), broadcasts.CreateInput{
		Name: new("Compared"), IntegrationID: new(int64(fixtures.IntegrationGlobexInboxID)),
		Content: broadcasts.EmailContentInput{Subject: new("Hi"), Doc: json.RawMessage(doc)},
	})
	require.NoError(t, err)
	// test writes: the Test send of the saved draft is the other side of the rule
	_, err = module.SendEmailTest(t.Context(), asJane(env), draft.ID, outboundmessages.EmailTestAddress{Email: "alex@example.com"})
	require.NoError(t, err)
	return env.Unscoped.CapturedMessage.Query().Where(capturedmessage.WorkspaceID(fixtures.GlobexID), capturedmessage.Recipient("alex@example.com")).OnlyX(t.Context()).HTML
}

// The Preview of content is the mail a Test send of the same content captured (ADR 0256): the
// same HTML, tokens apart (each is signed afresh), as the author sees it before sending.
func TestSiteEmailPreviewIsWhatATestSendOfTheSameContentCaptured(t *testing.T) {
	env := testhelper.Setup(t)
	captured := capturedTestSend(t, env, comparedDoc)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteEmailPreviewCreateParams{WorkspaceID: eid(fixtures.GlobexID)}
	form := &siteapi.SitePreviewEmailInput{Doc: testhelper.Blocks[[]siteapi.EmailBlock](t, comparedDoc)}

	preview, err := jane.SiteEmailPreviewCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, inertToken.ReplaceAllString(captured, "/e/$1/TOKEN"), inertToken.ReplaceAllString(preview.Body, "/e/$1/TOKEN"))
}

func testSendUnsubPath(t *testing.T, header string) string {
	t.Helper()
	start := strings.Index(header, "/e/u/")
	require.GreaterOrEqual(t, start, 0, header)
	return strings.TrimRight(header[start:], ">")
}

// The System sender's Test send carries the same footer and header.
func TestSiteTestSendFromTheSystemSenderCarriesTheSameFooterAndHeader(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	form := &siteapi.SiteTestSendEmailBroadcastInput{Email: fixtures.OwnerJaneEmail}

	_, err := jane.SiteEmailBroadcastsTestSend(t.Context(), form, globexTestSend)

	require.NoError(t, err)
	mails := env.SystemMail.Messages()
	require.Equal(t, []string{fixtures.OwnerJaneEmail}, testhelper.MailRecipients(mails))
	assert.Contains(t, mails[0].ListUnsubscribeURL, "/e/u/")
	assert.Contains(t, mails[0].HTML, "nsubscribe")
	assert.Regexp(t, testSendPixel, mails[0].HTML)
}
