//go:build e2e

package e2e

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The links come from real emails. This scenario runs before the parallel tests because it
// advances the application's clock shared by the suite.
func TestAnOlderLinkCanRequestAFreshLinkAndReturnToBroadcasts(t *testing.T) {
	env.clockOffset.Store(int64(-8 * 24 * time.Hour))
	t.Cleanup(func() { env.clockOffset.Store(0) })
	w := env.NewWorkspace(t).Ready()
	preferenceSubject := "Your link " + uniq()
	w.setConfirmationEmail(preferenceSubject)
	to := w.NewRecipient()
	w.ImportContacts(to)
	hook := w.SubscribeWebhook("email.resubscribed")

	first := "Before leaving " + uniq()
	w.SendBroadcast(Broadcast{Subject: first, Doc: Paragraph("News")})
	original := w.Inbox.Wait(Match{To: to, Subject: first})
	w.UnsubscribeFromFooter(original)

	next := "After returning " + uniq()
	draft := w.createBroadcast(Broadcast{Subject: next, Doc: Paragraph("More news")})
	segment := w.SaveSegment(`{"kind":"group","combinator":"and","entries":[]}`)
	env.clockOffset.Store(0)
	token := w.linkedPageToken(original, "/e/u/", "/preferences")
	visitor := w.anonymousSite()
	older, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceWideningFreshLink, older.Widening)
	// test writes: the recipient's request sends fresh proof and takes the same budget as a confirmation email
	_, freshLinkErr := visitor.SitePublicPreferencesRequestFreshLink(t.Context(), siteapi.SitePublicPreferencesRequestFreshLinkParams{Token: token})
	require.NoError(t, freshLinkErr)

	fresh := w.Inbox.Wait(Match{To: to, Subject: preferenceSubject})
	assert.Empty(t, fresh.Header("List-Unsubscribe"))
	assert.NotContains(t, fresh.HTML, "/e/o/")
	assert.NotContains(t, fresh.HTML, "/e/c/")
	freshToken := w.linkedPageToken(fresh, "/e/u/", "/preferences")
	url := fresh.Link("/e/u/")
	post, err := http.NewRequestWithContext(t.Context(), http.MethodPost, url, http.NoBody)
	require.NoError(t, err)
	response, err := noRedirects.Do(post)
	require.NoError(t, err)
	drain(t, response)
	assert.Equal(t, http.StatusBadRequest, response.StatusCode, "a fresh link cannot be used at one-click ingress")
	read := siteapi.SitePublicPreferencesReadParams{Token: freshToken}
	page, err := visitor.SitePublicPreferencesRead(t.Context(), read)
	require.NoError(t, err)
	assert.False(t, page.FirstAction.IsSet(), "the fresh link names no originating message")
	assert.Equal(t, siteapi.SitePreferenceWideningDirect, page.Widening)
	assert.Contains(t, page.Sources, siteapi.SitePreferenceSource{
		Source: siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}, State: siteapi.SitePreferenceSourceStateOptedOut,
	}, "opening the link changes nothing")

	// test writes: presenting fresh proof returns the recipient to Broadcasts
	_, returnErr := visitor.SitePublicPreferencesReturnToSource(t.Context(), &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts},
	}, siteapi.SitePublicPreferencesReturnToSourceParams{Token: freshToken})
	require.NoError(t, returnErr)
	call := hook.Wait()
	var body struct {
		Type    string `json:"type"`
		Subject string `json:"subject"`
	}
	require.NoError(t, json.Unmarshal([]byte(call.Body), &body))
	assert.Equal(t, "email.resubscribed", body.Type)
	assert.Equal(t, to, body.Subject)

	w.activate(draft, externalapi.EntityId(segment.ID))
	w.Inbox.Wait(Match{To: to, Subject: next})

	env.clockOffset.Store(int64(8 * 24 * time.Hour))
	_, err = visitor.SitePublicPreferencesRead(t.Context(), read)
	testhelper.SiteRefusal(t, err, http.StatusGone)
	get, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, http.NoBody)
	require.NoError(t, err)
	response, err = noRedirects.Do(get)
	require.NoError(t, err)
	drain(t, response)
	assert.Equal(t, http.StatusGone, response.StatusCode)
}

// A return from everything is itself an email confirmation, even without a sender configured.
func TestARecentPreferenceLinkConfirmsTheReturnFromEverything(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	hook := w.SubscribeWebhook("email.resubscribed")
	welcome := "Welcome " + uniq()
	w.PublishAutomation(Automation{TriggerEvent: "marketing.confirmed", Subject: welcome, Text: "Welcome back"})

	visitor, token, _ := w.leaveEverythingFromBroadcast(to)
	w.requireEverythingWidening(visitor, token, siteapi.SitePreferenceWideningDirect)
	// test writes: returning from everything requires fresh proof
	_, err := visitor.SitePublicPreferencesReturnToSource(t.Context(), &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindEverything},
	}, siteapi.SitePublicPreferencesReturnToSourceParams{Token: token})
	require.NoError(t, err)

	w.requireEverythingReturn(hook, to, "page")
	doc, found, err := w.contactExport(to)
	require.NoError(t, err)
	require.True(t, found)
	confirmed, found := lo.Find(doc.Confirmations, func(c externalapi.ContactExportConfirmation) bool {
		return c.Channel == "email" && c.Destination == to
	})
	require.True(t, found, "the Contact's email is confirmed")
	assert.Equal(t, "double_opt_in", confirmed.Provenance)
	w.Inbox.Wait(Match{To: to, Subject: welcome})
	next := "After leaving everything " + uniq()
	w.SendBroadcast(Broadcast{Subject: next, Doc: Paragraph("More news")})
	w.Inbox.Wait(Match{To: to, Subject: next})
}

func TestAnOlderPreferenceLinkRequestsConfirmationToReturnFromEverything(t *testing.T) {
	env.clockOffset.Store(int64(-8 * 24 * time.Hour))
	t.Cleanup(func() { env.clockOffset.Store(0) })
	w := env.NewWorkspace(t).Ready()
	confirmSubject := "Confirm return " + uniq()
	w.setConfirmationEmail(confirmSubject)
	to := w.NewRecipient()
	w.ImportContacts(to)
	hook := w.SubscribeWebhook("email.resubscribed")
	visitor, token, _ := w.leaveEverythingFromBroadcast(to)
	next := "After confirming the return " + uniq()
	draft := w.createBroadcast(Broadcast{Subject: next, Doc: Paragraph("More news")})
	segment := w.SaveSegment(`{"kind":"group","combinator":"and","entries":[]}`)

	env.clockOffset.Store(0)
	w.requireEverythingWidening(visitor, token, siteapi.SitePreferenceWideningConfirmationRequest)
	// test writes: returning from everything requires fresh proof
	_, err := visitor.SitePublicPreferencesReturnToSource(t.Context(), &siteapi.SitePreferenceReturnInput{
		Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindEverything},
	}, siteapi.SitePublicPreferencesReturnToSourceParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: the recipient's request sends fresh proof and takes the same budget as a confirmation email
	_, freshLinkErr2 := visitor.SitePublicPreferencesRequestFreshLink(t.Context(), siteapi.SitePublicPreferencesRequestFreshLinkParams{Token: token})
	require.NoError(t, freshLinkErr2)
	fresh := w.Inbox.Wait(Match{To: to, Subject: confirmSubject})
	require.NotEmpty(t, fresh.Link("/e/u/"))

	requestConfirmation := func() {
		t.Helper()
		// test writes: the recipient's request sends a confirmation email while the shared budget allows
		_, confirmationErr := visitor.SitePublicPreferencesRequestConfirmation(t.Context(), siteapi.SitePublicPreferencesRequestConfirmationParams{Token: token})
		require.NoError(t, confirmationErr)
	}
	confirmationMatch := Match{To: to, Subject: confirmSubject, ExceptIDs: []string{fresh.ID}}
	requestConfirmation()
	confirmation := w.Inbox.Wait(confirmationMatch)
	confirmationMatch.ExceptIDs = append(confirmationMatch.ExceptIDs, confirmation.ID)
	requestConfirmation()
	second := w.Inbox.Wait(confirmationMatch)
	confirmationMatch.ExceptIDs = append(confirmationMatch.ExceptIDs, second.ID)
	requestConfirmation()
	w.Inbox.RequireNone(confirmationMatch)

	w.ConfirmFromEmail(confirmation)
	w.requireEverythingReturn(hook, to, "confirmation")
	w.activate(draft, externalapi.EntityId(segment.ID))
	w.Inbox.Wait(Match{To: to, Subject: next})
}

func TestAnOlderPreferenceLinkCannotRequestConfirmationWithoutASender(t *testing.T) {
	env.clockOffset.Store(int64(-8 * 24 * time.Hour))
	t.Cleanup(func() { env.clockOffset.Store(0) })
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	visitor, token, original := w.leaveEverythingFromBroadcast(to)

	env.clockOffset.Store(0)
	page := w.requireEverythingWidening(visitor, token, siteapi.SitePreferenceWideningUnavailable)
	reason, ok := page.WideningReason.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.SitePreferenceWideningReasonNoSender, reason)
	// test writes: the recipient's request without a sender acknowledges the request and sends nothing
	_, confirmationErr2 := visitor.SitePublicPreferencesRequestConfirmation(t.Context(), siteapi.SitePublicPreferencesRequestConfirmationParams{Token: token})
	require.NoError(t, confirmationErr2)
	w.Inbox.RequireNone(Match{To: to, ExceptIDs: []string{original.ID}})
}
