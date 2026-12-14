package broadcasts_test

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// helloDoc is a document of one paragraph, "Hello".
var helloDoc = json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}]`)

// The views answer with what the row alone does not hold: the figures of every Broadcast of a
// page, and of the one read.
func TestViewsCarryTheFigures(t *testing.T) {
	env := testhelper.Setup(t)
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	page, err := v.List(ctx, s, pagination.Params{Page: 1, PageSize: 100}, broadcasts.ListFilter{})
	require.NoError(t, err)
	sent, ok := lo.Find(page.Items, func(b broadcasts.View) bool { return b.Broadcast.ID == fixtures.BroadcastSentID })
	require.True(t, ok)
	assert.Equal(t, 11, sent.Stats.Sent)
	assert.Nil(t, sent.Progress, "a list leaves the Progress out")

	got, err := v.Get(ctx, s, fixtures.BroadcastSentID)
	require.NoError(t, err)
	assert.Equal(t, 11, got.Stats.Sent)
	assert.Nil(t, got.Progress, "a sent Broadcast has no Progress")
}

// A create through the views returns the lint of the body it rendered from the document (ADR 0040,
// ADR 0216).
func TestViewsCreateReadReturnsTheWarningsOfTheRender(t *testing.T) {
	env := testhelper.Setup(t)
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	name, subject, from := "Warned", "Hi", "a@"+fixtures.SendingDomainVerifiedDomain
	doc := json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Fr\u200bee gift","styles":{}}]}]`)

	// test writes: CreateRead is the operation under test: it returns the lint of the body it rendered.
	got, err := v.CreateRead(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		broadcasts.CreateInput{Name: &name, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: doc, FromEmail: &from}})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.Contains(t, codes, emailrender.CodeHiddenCharacters)
	assert.Contains(t, *got.Broadcast.Body, "Fr\u200bee gift", "the render of the document")
}

// A draft's read lints its stored body (ADR 0040); a font outside the Brand kit is not warned of
// (ADR 0218). Relay's draft is set in Georgia and holds a hidden character in its text.
func TestViewsReadLintsTheStoredBody(t *testing.T) {
	env := testhelper.Setup(t)
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	ctx := t.Context()

	got, err := v.GetOn(ctx, env.DB.Scoped(fixtures.BcRelayID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastBcRelayDraftLintID})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.Equal(t, []emailrender.Code{emailrender.CodeMissingUnsubscribeURL, emailrender.CodeMissingPostalAddress, emailrender.CodeHiddenCharacters}, codes)
}

// A save's lint reads the From the Broadcast goes out with (ADR 0188): its own, else its
// Integration's; a no-reply address is a warning and an address that only looks like one is not.
func TestViewsWarnOnANoReplySender(t *testing.T) {
	env := testhelper.Setup(t)
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	s := env.DB.Scoped(fixtures.AcmeID)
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
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	name, subject := "Inbox", "Hi"
	inbox := int64(fixtures.IntegrationGlobexInboxID)

	// test writes: CreateRead is the operation under test: its lint reads the From of a Test inbox, which is no sender to warn about.
	got, err := v.CreateRead(t.Context(), env.DB.Scoped(fixtures.GlobexID), broadcasts.CreateInput{
		Name: &name, IntegrationID: &inbox, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: helloDoc},
	})
	require.NoError(t, err)
	codes := lo.Map(got.Warnings, func(f emailrender.Finding, _ int) emailrender.Code { return f.Code })
	assert.NotContains(t, codes, emailrender.CodeNoReplySender)
}

// A draft has no recipients, no messages and no credited Orders, so creating or saving one reads no
// figures: no stats, revenue or Mailbox provider split.
func TestViewsReadOfADraftReadsNoFigures(t *testing.T) {
	env := testhelper.Setup(t)
	v := broadcasts.NewViews(testhelper.Module[*broadcasts.Module](env))
	s := env.DB.Scoped(fixtures.BcRelayID)
	var mu sync.Mutex
	var read []string
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			mu.Lock()
			read = append(read, fmt.Sprintf("%T", q))
			mu.Unlock()
			return next.Query(ctx, q)
		})
	}))
	name, subject, from := "Draft", "Hi", "a@"+fixtures.SendingDomainBcRelayDomain

	// test writes: CreateRead is the operation under test: it reads no figures of the draft it creates.
	created, err := v.CreateRead(t.Context(), s,
		broadcasts.CreateInput{Name: &name, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: helloDoc, FromEmail: &from}})
	require.NoError(t, err)
	// The figures are empty, in the Workspace's Reporting currency as before.
	require.NotNil(t, created.Earned.Revenue.Currency)
	assert.Equal(t, "EUR", *created.Earned.Revenue.Currency)
	require.NotNil(t, created.Earned.RevenuePerRecipient.Currency)
	assert.Equal(t, "EUR", *created.Earned.RevenuePerRecipient.Currency)
	// test writes: UpdateOn is the operation under test: it reads no figures of the draft it saves.
	_, err = v.UpdateOn(t.Context(), s, broadcasts.OnChannel{ID: created.Broadcast.ID, Channel: channels.Email},
		broadcasts.UpdateInput{Revision: new(created.Broadcast.Revision), Content: broadcasts.EmailContentPatch{Subject: patch.Set("Hello again")}})
	require.NoError(t, err)

	mu.Lock()
	defer mu.Unlock()
	for _, q := range []string{"*ent.BroadcastRecipientQuery", "*ent.OrderMovementQuery", "*ent.OrderQuery", "*ent.OutboundMessageQuery"} {
		assert.NotContains(t, read, q)
	}
}
