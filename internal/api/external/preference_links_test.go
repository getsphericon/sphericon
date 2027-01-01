package external_test

import (
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// preferenceLinkOf asks for the link to the Preference page of email and answers it with its token.
func preferenceLinkOf(t *testing.T, c *externalapi.Client, email string) (made *externalapi.PreferenceLinkResource, token string) {
	t.Helper()
	// test writes: the customer's server asks for a link, as its settings button does
	made, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: email}, externalapi.PreferenceLinksCreateParams{})
	require.NoError(t, err)
	u, err := url.Parse(made.URL)
	require.NoError(t, err)
	return made, path.Base(u.Path)
}

func leaveBroadcasts() *siteapi.SitePreferenceOptOutInput {
	return &siteapi.SitePreferenceOptOutInput{Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts})}
}

// The link opens alice's page with nothing first, and leaving a source there takes effect at once,
// with the `via` `link` and no message credited.
func TestThePreferenceLinkOpensThePageAndNarrowsAtOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, token := preferenceLinkOf(t, c, fixtures.ContactAliceEmail)
	visitor := env.SiteAnonymous(t)

	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.True(t, page.HasContact)
	assert.False(t, page.Test)
	assert.False(t, page.FirstAction.IsSet(), "the page opens with nothing first")
	assert.NotEqual(t, siteapi.SitePreferenceGrantDirect, page.Widening, "a return is never direct from here")

	// test writes: the person leaves a source from the page of the link
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateOptOut(t.Context(), leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)

	mailable := aliceBroadcastsEligible(t, env)
	assert.False(t, mailable, "narrowing takes effect at once")
	standing := aliceOptOutVias(t, env)
	assert.Equal(t, map[string]string{"broadcasts": "link"}, standing)
	unsubscribed := unsubscribedVias(t, env)
	assert.Equal(t, []string{"link"}, unsubscribed)
	credited := env.QueuedMessages(t, contactevents.NameMessageUnsubscribed)
	assert.Empty(t, credited, "no message is credited")
}

// Alice has left a source; a return from the link lifts nothing: it is refused, and the opt-out stands.
func TestAReturnFromThePreferenceLinkLiftsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, token := preferenceLinkOf(t, c, fixtures.ContactAliceEmail)
	visitor := env.SiteAnonymous(t)
	// test writes: the person leaves a source, then tries to come back on the same link
	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)

	input := &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateReturn(t.Context(), input, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateConfirmationRequest(t.Context(), siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: token})
	require.NoError(t, err, "a request for the confirmation email widens nothing")

	mailable := aliceBroadcastsEligible(t, env)
	assert.False(t, mailable, "the opt-out stands")
	returned := returnedVias(t, env)
	assert.Empty(t, returned)
}

// A return from the link sends the fresh link to the address, and acting on that link lifts it.
func TestAReturnFromThePreferenceLinkSendsTheFreshLink(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.SqConfirmerID)
	made, err := testhelper.Module[*outboundmessages.Module](env).NarrowingLink(ctx, scope, fixtures.ContactSqConfirmerAliceEmail)
	require.NoError(t, err)
	u, err := url.Parse(made.URL)
	require.NoError(t, err)
	token := path.Base(u.Path)
	visitor := env.SiteAnonymous(t)

	// test writes: the person leaves a source and asks to return to it from the link
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateFreshLink(ctx, siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})

	mail := env.CustomerMail.Messages()
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, testhelper.MailRecipients(mail))
	_, rest, found := strings.Cut(mail[0].HTML, "/e/u/")
	require.True(t, found, "the mail carries the fresh link")
	fresh, _, _ := strings.Cut(rest, `"`)
	assert.NotEqual(t, token, fresh)

	input := &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateReturn(ctx, input, siteapi.SitePublicPreferencesCreateReturnParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	// test writes: the person acts on the fresh link they were mailed
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateReturn(ctx, input, siteapi.SitePublicPreferencesCreateReturnParams{Token: fresh})
	require.NoError(t, err)
	returned := returnedVias(t, env)
	assert.Equal(t, []string{"page"}, returned)
}

// After 24 hours the link is the invalid-link page and changes nothing.
func TestThePreferenceLinkLapsesAfterTwentyFourHours(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	made, token := preferenceLinkOf(t, c, fixtures.ContactAliceEmail)
	assert.WithinDuration(t, clock.Now().Add(24*time.Hour), time.Time(made.ExpiresAt), time.Second)
	visitor := env.SiteAnonymous(t)

	clock.Set(time.Time(made.ExpiresAt).Add(-time.Second))
	_, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)

	clock.Set(time.Time(made.ExpiresAt))
	_, err = visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	// test writes: the page action under test is refused or applied on the link of the external API
	_, err = visitor.SitePublicPreferencesCreateOptOut(t.Context(), leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	mailable := aliceBroadcastsEligible(t, env)
	assert.True(t, mailable, "an expired link changes nothing")
}

// An address no Contact holds gets an answer of the same shape, and its page offers narrowing only.
func TestThePreferenceLinkAnswersTheSameForAnAddressNoContactHolds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	held, heldToken := preferenceLinkOf(t, c, fixtures.ContactAliceEmail)
	const stranger = "nobody-holds-this@example.com"
	unheld, unheldToken := preferenceLinkOf(t, c, stranger)

	assert.Equal(t, strings.Replace(held.URL, heldToken, "", 1), strings.Replace(unheld.URL, unheldToken, "", 1))
	assert.WithinDuration(t, time.Time(held.ExpiresAt), time.Time(unheld.ExpiresAt), time.Minute)

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: unheldToken})
	require.NoError(t, err)
	assert.False(t, page.HasContact)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening, "narrowing only")
}

// The address is in the body, never in the URL: the link carries it sealed, and a log of the path
// shows no more than the page's other links.
func TestThePreferenceLinkShowsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	made, token := preferenceLinkOf(t, c, fixtures.ContactAliceEmail)

	assert.NotContains(t, strings.ToLower(made.URL), "alice")
	assert.NotContains(t, made.URL, base64.RawURLEncoding.EncodeToString([]byte(fixtures.ContactAliceEmail)))
	raw, err := base64.RawURLEncoding.DecodeString(token)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), fixtures.ContactAliceEmail, "the claims are sealed")
}

// Only a token that may write Contacts asks for the link, and an address that is none, such as a
// number or a chat, is refused.
func TestThePreferenceLinkNeedsContactsWriteAndAnEmailAddress(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).PreferenceLinksCreate(t.Context(),
		&externalapi.CreatePreferenceLinkInput{Email: fixtures.ContactAliceEmail}, externalapi.PreferenceLinksCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	for _, notAnEmail := range []string{"+14155550921", "77409", "not an address", "   "} {
		_, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: notAnEmail}, externalapi.PreferenceLinksCreateParams{})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest, notAnEmail)
	}
}

// The one-click POST of the same URL refuses the token: it names no message and no source.
func TestTheOneClickPostRefusesThePreferenceLink(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, token := preferenceLinkOf(t, acme, fixtures.ContactAliceEmail)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.UnsubscribeEndpoint.Link(token).String(), nil)
	resp := env.Serve(req)
	assert.Equal(t, http.StatusBadRequest, resp.Code)
	mailable := aliceBroadcastsEligible(t, env)
	assert.True(t, mailable, "a refused POST opts nobody out")
	standing := aliceOptOutVias(t, env)
	assert.Equal(t, map[string]string{}, standing)
}
