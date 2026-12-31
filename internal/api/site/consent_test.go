package site_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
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
	assert.NotEqual(t, "confirmation link expired", testhelper.SiteMessage(problem), "the message is the catalogue's, not the handler's")
	assert.Equal(t, 1, count(), "an expired token records nothing more")
}

// Unsubscribe (ADR 0012): the page button performs the opt-out through the site
// API; the mailbox one-click POST keeps using /e/u/{token}.
func TestSitePublicPreferencesOptOut(t *testing.T) {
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
	page, err := anon.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMaskedDestination{Label: "a***@example.com"}, page.Destination.Value)
	assert.True(t, page.HasContact)
	assert.Equal(t, siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}, page.FirstAction.Value)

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

	res, err := anon.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	assert.False(t, res.Test, "a live link is no test")
	assert.True(t, optedOut())

	_, err = anon.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: "garbage"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestThePreferencePageShowsSuppressionWithoutAContactOrDeliveryDetails(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// The suppressed address has no contact or delivered message from which to take a link.
	address := fixtures.SuppressionTyrellNoContactDestination
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: address, WorkspaceID: fixtures.TyrellID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, link, "/e/u/")
	page, err := env.SiteAnonymous(t).SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.False(t, page.HasContact)
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: "n***@tyrell.test"}), page.Destination)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	assert.Equal(t, siteapi.NewOptSitePreferenceWideningReason(siteapi.SitePreferenceWideningReasonCannotDeliver), page.WideningReason)
	assert.Equal(t, siteapi.NewOptSendingSource(siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}), page.FirstAction)
}

func TestThePreferencePageOmitsAnAutomationMissingFromTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	link, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Automation(fixtures.AutomationHoldDemoID),
		Destination: fixtures.SuppressionTyrellNoContactDestination, WorkspaceID: fixtures.TyrellID,
	})
	require.NoError(t, err)
	token := tokenAfter(t, link, "/e/u/")
	visitor := env.SiteAnonymous(t)
	page, err := visitor.SitePublicPreferencesRead(ctx, siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	assert.False(t, page.FirstAction.Set)
	assert.Equal(t, []siteapi.SitePreferenceSource{
		{Source: siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}, State: siteapi.SitePreferenceSourceStateReceiving},
		{Source: siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything}, State: siteapi.SitePreferenceSourceStateReceiving},
	}, page.Sources)
	_, err = visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The unsubscribe link of a Test send is inert (ADR 0256): the page's call answers that it was a
// test and records no unsubscribe, no Suppression and no change to any Contact.
func TestSitePublicPreferencesOptOutOfAnInertLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	url, err := env.Tracker.InertUnsubscribeURL(fixtures.AcmeID)
	require.NoError(t, err)
	unsubscribed := env.Unscoped.Unsubscribe.Query().IDsX(ctx)
	suppressions := env.Unscoped.Suppression.Query().IDsX(ctx)
	alice := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	res, err := env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, url, "/e/u/")})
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

	_, err = env.SiteAnonymous(t).SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, url, "/e/u/")})
	require.NoError(t, err)

	read := siteChannelOf(t, env.SiteActor(t, fixtures.OwnerJohnEmail), siteapi.SiteContactConsentsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](c.ID),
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

	req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/ui/confirmations/"+token, nil)
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")
	w := env.Serve(req)
	require.Equal(t, http.StatusNoContent, w.Code)

	confirmed := env.QueuedMessages(t, systemevent.EmailConfirmed)
	confirmedEmails := queuedEmails(confirmed)
	require.Equal(t, []any{c.Email.String()}, confirmedEmails)
	ip := confirmed[0].Data["ip"]
	assert.Equal(t, "203.0.113.7", ip)
}

// A write that really fails must not look like a success: the person would be told
// they are unsubscribed or confirmed while nothing was recorded.
func TestSitePublicConsentWriteFailureIsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	anon := env.SiteAnonymous(t)
	env.DB.Use(func(entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(context.Context, entgo.Mutation) (entgo.Value, error) {
			return nil, errors.New("injected failure")
		})
	})

	unsubURL, err := env.Tracker.UnsubscribeURL(linktarget.Unsubscribe{
		Channel: channels.Email,
		Source:  sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID,
	})
	require.NoError(t, err)
	_, err = anon.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, unsubURL, "/e/u/")})
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError, "a failed opt-out write must not answer 204")

	confirmURL, err := env.Tracker.ConfirmURL(linktarget.Confirmation{Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID})
	require.NoError(t, err)
	err = anon.SitePublicConfirmationsPerform(ctx, siteapi.SitePublicConfirmationsPerformParams{Token: tokenAfter(t, confirmURL, "/e/confirm/")})
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError, "a failed confirmation write must not answer 204")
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
	_, unsubErr := anon.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, unsubURL, "/e/u/")})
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
	queued := env.QueuedMessages(t, systemevent.EmailResubscribed, systemevent.EmailConfirmed)
	assert.True(t, fromAutomation.Eligible, "the opt-out of everything is lifted")
	assert.Equal(t, skipreason.UnsubscribedSource, fromBroadcasts.Reason, "the per-source opt-out stays")
	names := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.Name })
	require.Equal(t, []string{"email.resubscribed", "email.confirmed"}, names, "the return comes before the Confirmation")
	assert.Equal(t, string(sendingsource.KindEverything), queued[0].Data["source"])
	assert.Equal(t, events.ResubscribedViaConfirmation, queued[0].Data["via"])
	assert.Equal(t, "double_opt_in", queued[1].Data["provenance"])

	err = anon.SitePublicConfirmationsPerform(ctx, params)
	require.NoError(t, err)
	again := env.QueuedMessages(t, systemevent.EmailResubscribed)
	againIDs := lo.Map(again, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.ID })
	assert.Equal(t, []string{queued[0].Envelope.ID}, againIDs, "a repeated Confirm lifts nothing again")
}

func TestARecentLinkAllowsReturnUntilSevenDaysAfterTheSend(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	msg := env.Unscoped.OutboundMessage.GetX(ctx, fixtures.OutboundMessageWelcomeID)
	deadline := msg.SentAt.Add(7 * 24 * time.Hour)
	clock.Set(deadline.Add(-time.Minute))
	target := linktarget.Unsubscribe{
		WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination,
		Source: sendingsource.Broadcasts(), OutboundMessageID: msg.ID,
	}
	token := preferenceToken(t, env, target)
	visitor := env.SiteAnonymous(t)
	read := siteapi.SitePublicPreferencesReadParams{Token: token}
	input := &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
	optedOut := func() bool {
		return env.Unscoped.Unsubscribe.Query().Where(
			unsubscribe.WorkspaceID(msg.WorkspaceID), unsubscribe.DestinationEQ(msg.Destination),
			unsubscribes.FromSource(sendingsource.Broadcasts()),
		).ExistX(ctx)
	}

	// test writes: stops and the return apply in occurrence order even when observed out of order.
	_, err := visitor.SitePublicPreferencesCreateOptOut(ctx, &siteapi.SitePreferenceOptOutInput{}, siteapi.SitePublicPreferencesCreateOptOutParams{Token: token})
	require.NoError(t, err)
	require.True(t, optedOut())

	clock.Set(deadline)
	page, err := visitor.SitePublicPreferencesRead(ctx, read)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceGrantDirect, page.Widening)

	for _, withoutProof := range []linktarget.Unsubscribe{
		{WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination, Source: target.Source},
		{WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination, Source: target.Source, OutboundMessageID: fixtures.OutboundMessageSkippedID},
	} {
		_, err = visitor.SitePublicPreferencesCreateReturn(ctx, input, siteapi.SitePublicPreferencesCreateReturnParams{Token: preferenceToken(t, env, withoutProof)})
		refusal := testhelper.SiteRefusal(t, err, http.StatusForbidden)
		assert.Equal(t, "A fresh link is needed to make this change.", testhelper.SiteMessage(refusal))
	}
	assert.True(t, optedOut())

	params := siteapi.SitePublicPreferencesCreateReturnParams{Token: token}
	clock.Advance(time.Second)
	_, err = visitor.SitePublicPreferencesCreateReturn(ctx, input, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	page, err = visitor.SitePublicPreferencesRead(ctx, read)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceGrantFreshLink, page.Widening)
	require.True(t, optedOut())

	clock.Set(deadline)
	_, returnErr := visitor.SitePublicPreferencesCreateReturn(ctx, input, params)
	require.NoError(t, returnErr)
	assert.False(t, optedOut())
	_, returnErr2 := visitor.SitePublicPreferencesCreateReturn(ctx, input, params)
	require.NoError(t, returnErr2)
	recorded := env.QueuedMessages(t, systemevent.EmailResubscribed)
	changes := lo.Map(recorded, func(m testhelper.QueuedMessage, _ int) map[string]any {
		return map[string]any{"via": m.Data["via"], "source": m.Data["source"]}
	})
	assert.Equal(t, []map[string]any{{"via": events.ResubscribedViaPage, "source": string(sendingsource.KindBroadcasts)}}, changes)

	clock.Set(deadline.Add(-time.Second))
	// test writes: apply the stop whose ordering relative to the return is under test.
	env.OptOutByLink(t, target)
	assert.False(t, optedOut(), "a late stop that occurred before the return changes nothing")
	clock.Set(deadline.Add(time.Second))
	// test writes: apply the stop whose ordering relative to the return is under test.
	env.OptOutByLink(t, target)
	assert.True(t, optedOut(), "a stop that occurred after the return stands")
}

// A Workspace with no confirmation email set up, FormsHeldBack, has no sender for the fresh link: the page
// says so and a request sends nothing.
func TestAnOldLinkOffersNoFreshLinkWithoutASender(t *testing.T) {
	env := testhelper.Setup(t)
	token := preferenceToken(t, env, linktarget.Unsubscribe{
		WorkspaceID: fixtures.FormsHeldBackID, Channel: channels.Email, Destination: fixtures.ContactFormsHeldBackLeftEmail, Source: sendingsource.Broadcasts(),
	})
	visitor := env.SiteAnonymous(t)

	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	// test writes: request a fresh link when the Workspace lacks a sender.
	_, requested := visitor.SitePublicPreferencesCreateFreshLink(t.Context(), siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: token})
	require.NoError(t, requested)
	env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})

	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	assert.Equal(t, siteapi.NewOptSitePreferenceWideningReason(siteapi.SitePreferenceWideningReasonNoSender), page.WideningReason)
	assert.Empty(t, recipients)
}

func preferenceToken(t *testing.T, env *testhelper.TestEnv, target linktarget.Unsubscribe) string {
	t.Helper()
	link, err := env.Tracker.UnsubscribeURL(target)
	require.NoError(t, err)
	return tokenAfter(t, link, "/e/u/")
}
