package broadcasts_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// helloDoc is a document of one paragraph, "Hello".
var helloDoc = json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}]`)

// A create through the views returns the lint of the body it rendered from the document (ADR 0040,
// ADR 0040).
func TestViewsCreateReadReturnsTheWarningsOfTheRender(t *testing.T) {
	env := testhelper.Setup(t)
	v := testhelper.Module[*broadcasts.Views](env)
	name, subject, from := "Warned", "Hi", "a@"+fixtures.SendingDomainVerifiedDomain
	doc := json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Fr\u200bee gift","styles":{}}]}]`)

	// test writes: CreateRead is the operation under test: it returns the lint of the body it rendered.
	got, err := v.CreateRead(t.Context(), scoped.New(env.DB, fixtures.AcmeID),
		broadcasts.CreateInput{Name: &name, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: doc, FromEmail: &from}})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.Contains(t, codes, emailrender.CodeHiddenCharacters)
	assert.Contains(t, *got.Broadcast.Edges.Variants[0].Body, "Fr\u200bee gift", "the render of the document")
}

// A draft's read lints its stored body (ADR 0040); a font outside the Brand kit is not warned of
// (ADR 0218). Relay's draft is set in Georgia and holds a hidden character in its text.
func TestViewsReadLintsTheStoredBody(t *testing.T) {
	env := testhelper.Setup(t)
	v := testhelper.Module[*broadcasts.Views](env)
	ctx := t.Context()

	got, err := v.GetOn(ctx, scoped.New(env.DB, fixtures.BcRelayID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastBcRelayDraftLintID})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.Equal(t, []emailrender.Code{emailrender.CodeMissingUnsubscribeURL, emailrender.CodeMissingPostalAddress, emailrender.CodeHiddenCharacters}, codes)
}

// A save's lint reads the From the Broadcast goes out with (ADR 0188): its own, else its
// Integration's; a no-reply address is a warning and an address that only looks like one is not.
func TestViewsWarnOnANoReplySender(t *testing.T) {
	env := testhelper.Setup(t)
	v := testhelper.Module[*broadcasts.Views](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	senderFindings := func(t *testing.T, from *string) []string {
		t.Helper()
		name, subject := "Sender", "Hi"
		// test writes: CreateRead is the operation under test: its lint reads the From the Broadcast goes out with.
		got, err := v.CreateRead(t.Context(), s, broadcasts.CreateInput{
			Name: &name, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: helloDoc, FromEmail: from},
		})
		require.NoError(t, err)
		return lo.FilterMap(got.Warnings, func(f emailrender.Finding, _ int) (string, bool) {
			return f.Detail, f.Code == emailrender.CodeNoReplySender
		})
	}

	noReply := "no-reply@" + fixtures.SendingDomainVerifiedDomain
	noReplyFindings := senderFindings(t, &noReply)
	assert.Equal(t, []string{noReply}, noReplyFindings)
	replyFindings := senderFindings(t, new("reply@"+fixtures.SendingDomainVerifiedDomain))
	assert.Empty(t, replyFindings)
	noRepliesFindings := senderFindings(t, new("noreplies@"+fixtures.SendingDomainVerifiedDomain))
	assert.Empty(t, noRepliesFindings)
	defaultFindings := senderFindings(t, nil)
	assert.Empty(t, defaultFindings, "no From of its own: the default Integration's hello@ is read")
}

// A Test inbox delivers nothing outside sphericon, so its own default From (a reserved noreply@
// address) is no sender to warn about.
func TestViewsReadNoSenderFromATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	v := testhelper.Module[*broadcasts.Views](env)
	name, subject := "Inbox", "Hi"
	inbox := int64(fixtures.IntegrationGlobexInboxID)

	// test writes: CreateRead is the operation under test: its lint reads the From of a Test inbox, which is no sender to warn about.
	got, err := v.CreateRead(t.Context(), scoped.New(env.DB, fixtures.GlobexID), broadcasts.CreateInput{
		Name: &name, IntegrationID: &inbox, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: helloDoc},
	})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.NotContains(t, codes, emailrender.CodeNoReplySender)
}
