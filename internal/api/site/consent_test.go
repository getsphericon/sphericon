package site_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// tokenAfter returns the token segment of a tracker URL that follows marker.
func tokenAfter(t *testing.T, url, marker string) string {
	t.Helper()
	_, token, ok := strings.Cut(url, marker)
	require.True(t, ok, "url %q lacks %s", url, marker)
	return token
}

// Double opt-in (ADR 0013): the confirmation page's button performs the
// confirmation through the site API. It is idempotent and a bad token is a 400.
func TestSitePublicConfirmationsPerform(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	url, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/confirm/")
	count := func() int {
		n, err := env.Unscoped.Confirmation.Query().Where(
			confirmation.WorkspaceID(fixtures.AcmeID),
			confirmation.DestinationEQ(c.Email.String()),
		).Count(ctx)
		require.NoError(t, err)
		return n
	}
	require.Zero(t, count())

	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, 1, count())

	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, 1, count(), "repeating is a no-op")

	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: "garbage"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "an invalid token is a 400")

	// An expired link is told apart from an invalid one (410), so the page can offer
	// to sign up again instead of a generic failure.
	expired := env.ExpiredConfirmToken(t, linktarget.Confirmation{
		Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: expired})
	problem := testhelper.SiteRefusal(t, err, http.StatusGone, "an expired token is a 410")
	assert.Equal(t, "gone", string(problem.Code))
	assert.NotEqual(t, "confirmation link expired", problem.Detail, "the message is the catalogue's, not the handler's")
	assert.Equal(t, 1, count(), "an expired token records nothing more")
}

// Unsubscribe (ADR 0012): the page button performs the opt-out through the site
// API; the mailbox one-click POST keeps using /e/u/{token}.
func TestSitePublicUnsubscribesPerform(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	url, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/u/")
	optedOut := func() bool {
		ok, err := env.Unscoped.Unsubscribe.Query().Where(
			unsubscribe.WorkspaceID(fixtures.AcmeID),
			unsubscribe.DestinationEQ(c.Email.String()),
			unsubscribes.FromSource(sendingsource.Broadcasts()),
		).Exist(ctx)
		require.NoError(t, err)
		return ok
	}
	require.False(t, optedOut())

	res, err := anon.SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: token})
	require.NoError(t, err)
	assert.False(t, res.Test, "a live link is no test")
	assert.True(t, optedOut())

	_, err = anon.SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: "garbage"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The unsubscribe link of a Test send is inert (ADR 0256): the page's call answers that it was a
// test and records no unsubscribe, no Suppression and no change to any Contact.
func TestSitePublicUnsubscribesPerformOfAnInertLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	url, err := env.Tracker.InertUnsubscribeURL(fixtures.AcmeID)
	require.NoError(t, err)
	unsubscribed := env.Unscoped.Unsubscribe.Query().IDsX(ctx)
	suppressions := env.Unscoped.Suppression.Query().IDsX(ctx)
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	res, err := env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: tokenAfter(t, url, "/e/u/")})
	require.NoError(t, err)
	assert.True(t, res.Test)

	unsubscribedAfter := env.Unscoped.Unsubscribe.Query().IDsX(ctx)
	suppressionsAfter := env.Unscoped.Suppression.Query().IDsX(ctx)
	aliceAfter := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	assert.Equal(t, unsubscribed, unsubscribedAfter)
	assert.Equal(t, suppressions, suppressionsAfter)
	assert.Equal(t, alice.UpdatedAt, aliceAfter.UpdatedAt)
}

// An opt-out made on the unsubscribe page a message's link leads to is `link`, in the consent read
// and on email.unsubscribed.
func TestAnOptOutOnTheUnsubscribePageIsRecordedAsLink(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	url, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: c.Email.String(),
		WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	require.NoError(t, err)

	_, err = env.SiteAnonymous(t).SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: tokenAfter(t, url, "/e/u/")})
	require.NoError(t, err)

	read := siteChannelOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.SiteContactConsentsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ContactId: testhelper.EID[siteapi.EntityId](c.ID),
	}, siteapi.ChannelStateChannelEmail)
	assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaLink)},
		lo.Map(read.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via }))
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	vias := lo.Map(unsubscribed, func(m testhelper.QueuedMessage, _ int) any { return m.Data["via"] })
	assert.Equal(t, []any{events.UnsubscribedByLink}, vias)
}

// ADR 0013: the confirmation event carries the confirming client's address as
// proof. Through the site operation it reaches the handler via the request
// context, so this goes over raw HTTP (an actor has no say over the proxy header).
func TestSitePublicConfirmationsPerformRecordsClientIP(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	c := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)
	url, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: c.Email.String(), WorkspaceID: fixtures.AcmeID, ContactID: c.ID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/confirm/")

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/site/confirmations/"+token, nil)
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	w := env.Serve(req)
	require.Equal(t, http.StatusNoContent, w.Code)

	confirmed := env.QueuedMessages(t, systemevent.MarketingConfirmed)
	confirmedEmails := queuedEmails(confirmed)
	require.Equal(t, []any{c.Email.String()}, confirmedEmails)
	ip := confirmed[0].Data["ip"]
	assert.Equal(t, "203.0.113.7", ip)
}

// A write that really fails must not look like a success: the person would be told
// they are unsubscribed or confirmed while nothing was recorded. A NUL byte in the
// signed destination is a deterministic database failure (Postgres text rejects it)
// that is not a constraint violation.
func TestSitePublicConsentWriteFailureIsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)
	const poisoned = "a\x00b@example.com"

	unsubURL, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: poisoned, WorkspaceID: fixtures.AcmeID,
	})
	require.NoError(t, err)
	_, err = anon.SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: tokenAfter(t, unsubURL, "/e/u/")})
	require.Error(t, err, "a failed opt-out write must not answer 204")

	confirmURL, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: poisoned, WorkspaceID: fixtures.AcmeID})
	require.NoError(t, err)
	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, confirmURL, "/e/confirm/")})
	require.Error(t, err, "a failed confirmation write must not answer 204")
}

// A link of an erased Workspace has nothing left to record into: both buttons answer 204 and write
// nothing, so a late click never puts an address back into a Workspace whose rows are gone.
func TestSitePublicConsentOfAnErasedWorkspaceRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)
	const address = "late-click@example.com"
	unsubURL, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: address, WorkspaceID: fixtures.InErasedID,
	})
	require.NoError(t, err)
	_, unsubErr := anon.SitePublicUnsubscribesPerform(ctx, siteapi.SitePublicUnsubscribesPerformParams{Token: tokenAfter(t, unsubURL, "/e/u/")})
	confirmURL, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: address, WorkspaceID: fixtures.InErasedID})
	require.NoError(t, err)
	confirmErr := anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, confirmURL, "/e/confirm/")})

	erased := env.DB.Scoped(fixtures.InErasedID)
	optOuts, err := erased.Unsubscribe().Query().Where(unsubscribe.DestinationEQ(address)).IDs(ctx)
	require.NoError(t, err)
	confirmed, err := erased.Confirmation().Query().Where(confirmation.DestinationEQ(address)).IDs(ctx)
	require.NoError(t, err)

	require.NoError(t, unsubErr)
	require.NoError(t, confirmErr)
	assert.Empty(t, optOuts)
	assert.Empty(t, confirmed)
}

// Pressing Confirm on an unexpired link is the person's own act on fresh proof (ADR 0013): it lifts
// the address's opt-out of everything, recorded as email.resubscribed, before the Confirmation, in
// one transaction. A per-source opt-out stays.
func TestSitePublicConfirmationLiftsAnOptOutOfEverything(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	url, err := env.Tracker.ConfirmURL(linktarget.Confirmation{
		Destination: fixtures.ContactReachLeftEmail, WorkspaceID: fixtures.ReachID, ContactID: fixtures.ContactReachLeftID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, url, "/e/confirm/")
	check := func(source sendingsource.Source) eligibility.Decision {
		d, err := eligibility.New().Check(ctx, env.DB.Scoped(fixtures.ReachID), eligibility.CheckInput{
			Channel: channels.Email, Destination: fixtures.ContactReachLeftEmail, Mode: eligibility.Marketing(source),
		})
		require.NoError(t, err)
		return d
	}

	anon := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: token}

	err = anon.SitePublicConfirmationsPerform(ctx, params)
	require.NoError(t, err)

	fromAutomation := check(sendingsource.Automation(fixtures.AutomationReachActiveID))
	fromBroadcasts := check(sendingsource.Broadcasts())
	queued := env.QueuedMessages(t, systemevent.EmailResubscribed, systemevent.MarketingConfirmed)
	assert.True(t, fromAutomation.Eligible, "the opt-out of everything is lifted")
	assert.Equal(t, skipreason.UnsubscribedSource, fromBroadcasts.Reason, "the per-source opt-out stays")
	names := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.Name })
	require.Equal(t, []string{systemevent.EmailResubscribed, systemevent.MarketingConfirmed}, names, "the return comes before the Confirmation")
	assert.Equal(t, string(sendingsource.KindEverything), queued[0].Data["source"])
	assert.Equal(t, events.ResubscribedViaConfirmation, queued[0].Data["via"])

	err = anon.SitePublicConfirmationsPerform(ctx, params)
	require.NoError(t, err)
	again := env.QueuedMessages(t, systemevent.EmailResubscribed)
	againIDs := lo.Map(again, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.ID })
	assert.Equal(t, []string{queued[0].Envelope.ID}, againIDs, "a repeated Confirm lifts nothing again")
}
