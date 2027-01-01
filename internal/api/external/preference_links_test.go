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

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// mintedLink is the token of a link to the Preference page of the address, as the customer's server
// would have got it, and when it lapses.
func mintedLink(t *testing.T, env *testhelper.TestEnv, workspaceID int64, email string) (token string, expiresAt time.Time) {
	t.Helper()
	made, err := testhelper.Module[*outboundmessages.Module](env).NarrowingLink(t.Context(), scoped.New(env.DB, workspaceID), email)
	require.NoError(t, err)
	u, err := url.Parse(made.URL)
	require.NoError(t, err)
	return path.Base(u.Path), made.ExpiresAt
}

func leaveBroadcasts() *siteapi.SitePreferenceOptOutInput {
	return &siteapi.SitePreferenceOptOutInput{Source: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts})}
}

func returnToBroadcasts() *siteapi.SitePreferenceReturnInput {
	return &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
}

// The customer's server gets a link to the page of an address that lapses in 24 hours. An address no
// Contact holds gets an answer of the same shape.
func TestAPreferenceLinkIsAnsweredTheSameForAnyAddress(t *testing.T) {
	for name, email := range map[string]string{"a Contact's address": fixtures.ContactAliceEmail, "nobody's address": "nobody-holds-this@example.com"} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now().Truncate(time.Second))
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			made, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: email}, externalapi.PreferenceLinksCreateParams{})

			require.NoError(t, err)
			u, err := url.Parse(made.URL)
			require.NoError(t, err)
			origin := testhelper.Module[*config.Config](env).LinkOrigin()
			assert.Equal(t, paths.UnsubscribeEndpoint.Link(path.Base(u.Path)).On(origin), made.URL)
			assert.Equal(t, clock.Now().Add(24*time.Hour).UTC(), time.Time(made.ExpiresAt).UTC())
			link, err := env.Tracker.ReadPreference(path.Base(u.Path))
			require.NoError(t, err)
			assert.Equal(t, int64(fixtures.AcmeID), link.WorkspaceID)
			assert.Equal(t, linktarget.Unsubscribe{WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: email}, link.Target())
			assert.True(t, link.Narrowing(), "the link only narrows")
		})
	}
}

// The address is in the body, never in the URL: the link carries it sealed, and a log of the path
// shows no more than the page's other links.
func TestThePreferenceLinkShowsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	made, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: fixtures.ContactAliceEmail}, externalapi.PreferenceLinksCreateParams{})

	require.NoError(t, err)
	u, err := url.Parse(made.URL)
	require.NoError(t, err)
	assert.NotContains(t, strings.ToLower(made.URL), "alice")
	assert.NotContains(t, made.URL, base64.RawURLEncoding.EncodeToString([]byte(fixtures.ContactAliceEmail)))
	raw, err := base64.RawURLEncoding.DecodeString(path.Base(u.Path))
	require.NoError(t, err)
	assert.NotContains(t, string(raw), fixtures.ContactAliceEmail, "the claims are sealed")
}

// Only a token that may write Contacts asks for the link.
func TestThePreferenceLinkNeedsContactsWrite(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: fixtures.ContactAliceEmail}, externalapi.PreferenceLinksCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// An address that is none, such as a number or a chat, is refused.
func TestThePreferenceLinkNeedsAnEmailAddress(t *testing.T) {
	for name, notAnEmail := range map[string]string{"a number": "+14155550921", "a chat": "77409", "free text": "not an address", "blank": "   "} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

			_, err := c.PreferenceLinksCreate(t.Context(), &externalapi.CreatePreferenceLinkInput{Email: notAnEmail}, externalapi.PreferenceLinksCreateParams{})

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
		})
	}
}

// The link opens the page with nothing first; an address no Contact holds is offered narrowing only.
func TestThePreferenceLinkOpensThePage(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	assert.True(t, page.HasContact)
	assert.False(t, page.Test)
	assert.False(t, page.FirstAction.IsSet(), "the page opens with nothing first")
	assert.NotEqual(t, siteapi.SitePreferenceGrantDirect, page.Widening, "a return is never direct from here")
}

func TestThePreferenceLinkOfAnUnknownAddressOffersNarrowingOnly(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.AcmeID, "nobody-holds-this@example.com")

	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
	assert.False(t, page.HasContact)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
}

// Leaving a source there takes effect at once, with the `via` `link` and no message credited.
func TestThePreferenceLinkNarrowsAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)

	// test writes: the request from the link's page is the operation under test
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(t.Context(), leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})

	require.NoError(t, err)
	standing := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"broadcasts link"}, standing)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	vias := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) any { return m.Data["via"] })
	assert.Equal(t, []any{"link"}, vias)
	credited := env.QueuedMessages(t, contactevents.NameMessageUnsubscribed)
	assert.Empty(t, credited, "no message is credited")
}

// A return from the link lifts nothing: it is refused, and the opt-out stands.
func TestAReturnFromThePreferenceLinkLiftsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.OptlineID, fixtures.ContactOptlineLinkLeftEmail)

	// test writes: the request from the link's page is the operation under test
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateReturn(t.Context(), returnToBroadcasts(), siteapi.SitePublicPreferencesCreateReturnParams{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineLinkLeftEmail)
	assert.Equal(t, []string{"broadcasts link"}, standing)
	returned := resubscribedVias(t, env)
	assert.Empty(t, returned)
}

// Engagement tracking is not granted from the link either.
func TestThePreferenceLinkGrantsNoEngagementTracking(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	consents := scoped.New(env.DB, fixtures.AcmeID).EngagementTrackingConsent().Query()
	before, err := consents.Clone().IDs(t.Context())
	require.NoError(t, err)

	// test writes: the request from the link's page is the operation under test
	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateEngagementTrackingGrant(t.Context(), siteapi.SitePublicPreferencesCreateEngagementTrackingGrantParams{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	after, err := consents.Clone().IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after)
}

// A request for the confirmation email widens nothing, so the link of an address that left everything
// takes it: the mail is sent, and until Confirm is pressed the opt-out stands.
func TestThePreferenceLinkTakesARequestForTheConfirmationEmail(t *testing.T) {
	env := testhelper.Setup(t)
	const address = fixtures.ContactSqConfirmerLeftEmail
	token, _ := mintedLink(t, env, fixtures.SqConfirmerID, address)

	// test writes: the request from the link's page is the operation under test
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateConfirmationRequest(t.Context(), siteapi.SitePublicPreferencesCreateConfirmationRequestParams{Token: token})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, confirmationrequests.SendArgs{})
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{address}, recipients)
	standing := standingOptOuts(t, env, fixtures.SqConfirmerID, address)
	assert.Equal(t, []string{"everything "}, standing)
	confirmations, err := scoped.New(env.DB, fixtures.SqConfirmerID).Confirmation().Query().Where(confirmation.DestinationEQ(address)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, confirmations)
	returned := resubscribedVias(t, env)
	assert.Empty(t, returned)
}

// To return, the page mails the fresh link to the address, which is another link.
func TestThePreferenceLinkMailsAFreshLink(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.SqConfirmerID, fixtures.ContactSqConfirmerAliceEmail)

	// test writes: the request from the link's page is the operation under test
	_, err := env.SiteAnonymous(t).SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	mail := env.CustomerMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.ContactSqConfirmerAliceEmail}, recipients)
	_, rest, found := strings.Cut(mail[0].HTML, "/e/u/")
	require.True(t, found, "the mail carries the fresh link")
	fresh, _, _ := strings.Cut(rest, `"`)
	assert.NotEqual(t, token, fresh)
	link, err := env.Tracker.ReadPreference(fresh)
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactSqConfirmerAliceEmail, link.Target().Destination, "the fresh link is the address's own")
	assert.False(t, link.Narrowing(), "a fresh link is no narrowing one")
}

// A second before 24 hours the link still opens the page.
func TestThePreferenceLinkHoldsForTwentyFourHours(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	token, expiresAt := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	clock.Set(expiresAt.Add(-time.Second))

	_, err := env.SiteAnonymous(t).SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})

	require.NoError(t, err)
}

// After 24 hours the link is the invalid-link page and changes nothing.
func TestThePreferenceLinkLapsesAfterTwentyFourHours(t *testing.T) {
	for name, call := range map[string]func(c *siteapi.Client, token string) error{
		"the page": func(c *siteapi.Client, token string) error {
			_, err := c.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
			return err
		},
		"an opt-out": func(c *siteapi.Client, token string) error {
			// test writes: the request from the link's page is the operation under test
			_, err := c.SitePublicPreferencesCreateOptOut(t.Context(), leaveBroadcasts(), siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now().Truncate(time.Second))
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			token, expiresAt := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
			clock.Set(expiresAt)

			err := call(env.SiteAnonymous(t), token)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			standing := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
			assert.Empty(t, standing)
		})
	}
}

// The one-click POST of the same URL refuses the token: it names no message and no source.
func TestTheOneClickPostRefusesThePreferenceLink(t *testing.T) {
	env := testhelper.Setup(t)
	token, _ := mintedLink(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, paths.UnsubscribeEndpoint.Link(token).String(), nil)

	resp := env.Serve(req)

	assert.Equal(t, http.StatusBadRequest, resp.Code)
	standing := standingOptOuts(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Empty(t, standing, "a refused POST opts nobody out")
}
