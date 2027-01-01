package site_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	entgo "entgo.io/ent"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/confirmation"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/sending/preferencerequests"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// tokenAfter returns the token segment of a tracker URL that follows marker.
func tokenAfter(t *testing.T, url, marker string) string {
	t.Helper()
	_, token, ok := strings.Cut(url, marker)
	require.True(t, ok, "url %q lacks %s", url, marker)
	return token
}

// confirmToken is the token of target's confirmation link.
func confirmToken(t *testing.T, env *testhelper.TestEnv, target linktarget.Confirmation) string {
	t.Helper()
	link, err := env.Tracker.ConfirmURL(target)
	require.NoError(t, err)
	return tokenAfter(t, link, "/e/confirm/")
}

// aliceConfirms is the confirmation link sent to Alice, whose address has no Confirmation.
var aliceConfirms = linktarget.Confirmation{
	Destination: fixtures.ContactAliceEmail, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
}

// aliceLeaves is the unsubscribe link of a Broadcast sent to Alice, who has not opted out.
var aliceLeaves = linktarget.Unsubscribe{
	Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
	WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
}

// confirmationsOf are the Confirmations of the address in the Workspace.
func confirmationsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string) []*ent.Confirmation {
	t.Helper()
	rows, err := env.DB.Scoped(workspaceID).Confirmation().Query().Where(confirmation.DestinationEQ(address)).All(t.Context())
	require.NoError(t, err)
	return rows
}

// leftSources are the Sending sources the address opted out of in the Workspace.
func leftSources(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string) []sendingsource.Kind {
	t.Helper()
	rows, err := env.DB.Scoped(workspaceID).Unsubscribe().Query().Where(unsubscribe.DestinationEQ(address)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(row *ent.Unsubscribe, _ int) sendingsource.Kind { return row.SendingSource })
}

// Double opt-in (ADR 0013): the confirmation page's button performs the
// confirmation through the site API.
func TestSitePublicConfirmationsPerformRecordsTheConfirmation(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: confirmToken(t, env, aliceConfirms)}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	recorded := confirmationsOf(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	provenances := lo.Map(recorded, func(c *ent.Confirmation, _ int) string { return string(c.Provenance) })
	assert.Equal(t, []string{"double_opt_in"}, provenances)
}

// Liam's address is confirmed already: pressing the button again is a no-op.
func TestSitePublicConfirmationsPerformAgainRecordsNothingMore(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: confirmToken(t, env, linktarget.Confirmation{
		Destination: fixtures.ConfirmationLiamDestination, WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactLiamID,
	})}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	recorded := confirmationsOf(t, env, fixtures.AcmeID, fixtures.ConfirmationLiamDestination)
	ids := lo.Map(recorded, func(c *ent.Confirmation, _ int) int64 { return c.ID })
	assert.Equal(t, []int64{fixtures.ConfirmationLiamID}, ids)
	announced := env.QueuedMessages(t, systemevent.EmailConfirmed, systemevent.EmailResubscribed)
	assert.Empty(t, announced)
}

func TestSitePublicConfirmationsPerformRefusesAnInvalidToken(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)

	err := visitor.SitePublicConfirmationsPerform(t.Context(), siteapi.SitePublicConfirmationsPerformParams{Token: "garbage"})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// An expired link is told apart from an invalid one (410), so the page can offer
// to sign up again instead of a generic failure.
func TestSitePublicConfirmationsPerformTellsAnExpiredLink(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: env.ExpiredConfirmToken(t, aliceConfirms)}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusGone)
	assert.Equal(t, "this confirmation link has expired, request a new one", testhelper.SiteMessage(refused))
}

// The Preference page names the address masked and the Sending source its link opts out of.
func TestSitePublicPreferencesReadMasksTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: env.UnsubscribeToken(t, aliceLeaves)}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMaskedDestination{Label: "a***@example.com"}, page.Destination.Value)
	assert.True(t, page.HasContact)
	assert.Equal(t, siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}, page.FirstAction.Value)
}

// Unsubscribe (ADR 0012): the page button performs the opt-out through the site
// API; the mailbox one-click POST keeps using /e/u/{token}. It is recorded as `link`, on the opt-out
// and on email.unsubscribed.
func TestSitePublicPreferencesCreateOptOutRecordsAnOptOutByLink(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: env.UnsubscribeToken(t, aliceLeaves)}

	left, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	require.NoError(t, err)
	assert.False(t, left.Test, "a live link is no test")
	recorded, err := env.DB.Scoped(fixtures.AcmeID).Unsubscribe().Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, sendingsource.KindBroadcasts, recorded.SendingSource)
	assert.Equal(t, unsubscribevia.Link, *recorded.Via)
	announced := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	vias := lo.Map(announced, func(m testhelper.QueuedMessage, _ int) any { return m.Data["via"] })
	assert.Equal(t, []any{events.UnsubscribedByLink}, vias)
}

func TestSitePublicPreferencesCreateOptOutRefusesAnInvalidToken(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: "garbage"}

	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestThePreferencePageShowsSuppressionWithoutAContactOrDeliveryDetails(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	// The suppressed address has no contact or delivered message from which to take a link.
	params := siteapi.SitePublicPreferencesReadParams{Token: env.UnsubscribeToken(t, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(),
		Destination: fixtures.SuppressionTyrellNoContactDestination, WorkspaceID: fixtures.TyrellID,
	})}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, page.HasContact)
	assert.Equal(t, siteapi.NewOptSiteMaskedDestination(siteapi.SiteMaskedDestination{Label: "n***@tyrell.test"}), page.Destination)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	assert.Equal(t, siteapi.NewOptSitePreferenceWideningReason(siteapi.SitePreferenceWideningReasonCannotDeliver), page.WideningReason)
	assert.Equal(t, siteapi.NewOptSendingSource(siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}), page.FirstAction)
}

// missingAutomation is a link of an Automation that Tyrell does not have.
var missingAutomation = linktarget.Unsubscribe{
	Channel: channels.Email, Source: sendingsource.Automation(fixtures.AutomationHoldDemoID),
	Destination: fixtures.SuppressionTyrellNoContactDestination, WorkspaceID: fixtures.TyrellID,
}

func TestThePreferencePageOmitsAnAutomationMissingFromTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: env.UnsubscribeToken(t, missingAutomation)}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, page.FirstAction.Set)
	assert.Equal(t, []siteapi.SitePreferenceSource{
		{Source: siteapi.SendingSource{Kind: siteapi.SendingSourceKindBroadcasts}, State: siteapi.SitePreferenceSourceStateReceiving},
		{Source: siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything}, State: siteapi.SitePreferenceSourceStateReceiving},
	}, page.Sources)
}

func TestSitePublicPreferencesCreateOptOutRefusesAnAutomationMissingFromTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: env.UnsubscribeToken(t, missingAutomation)}

	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

// The unsubscribe link of a Test send is inert (ADR 0256): the page's call answers that it was a
// test and records no unsubscribe, no Suppression and no change to any Contact.
func TestSitePublicPreferencesOptOutOfAnInertLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	link, err := env.Tracker.InertUnsubscribeURL(fixtures.AcmeID)
	require.NoError(t, err)
	unsubscribed := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
	suppressions := env.Unscoped.Suppression.Query().IDsX(t.Context())
	alice := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: tokenAfter(t, link, "/e/u/")}

	left, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	require.NoError(t, err)
	assert.True(t, left.Test)
	unsubscribedAfter := env.Unscoped.Unsubscribe.Query().IDsX(t.Context())
	suppressionsAfter := env.Unscoped.Suppression.Query().IDsX(t.Context())
	aliceAfter := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	assert.Equal(t, unsubscribed, unsubscribedAfter)
	assert.Equal(t, suppressions, suppressionsAfter)
	assert.Equal(t, alice.UpdatedAt, aliceAfter.UpdatedAt)
}

// ADR 0013: the confirmation event carries the confirming client's address as
// proof. Through the site operation it reaches the handler via the request
// context, so this goes over raw HTTP (an actor has no say over the proxy header).
func TestSitePublicConfirmationsPerformRecordsClientIP(t *testing.T) {
	env := testhelper.Setup(t)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, sitelinks.PublicConfirmationsRead(confirmToken(t, env, aliceConfirms)).String(), nil)
	req.Header.Set("X-Forwarded-For", "6.6.6.6, 203.0.113.7")

	answer := env.Serve(req)

	require.Equal(t, http.StatusNoContent, answer.Code)
	env.QueuedOne(t, systemevent.EmailConfirmed, map[string]any{"email": fixtures.ContactAliceEmail, "ip": "203.0.113.7"})
}

// failWrites makes every write of the Instance fail.
func failWrites(env *testhelper.TestEnv) {
	env.DB.Use(func(entgo.Mutator) entgo.Mutator {
		return entgo.MutateFunc(func(context.Context, entgo.Mutation) (entgo.Value, error) {
			return nil, errors.New("injected failure")
		})
	})
}

// A write that really fails must not look like a success: the person would be told
// they are unsubscribed while nothing was recorded.
func TestSitePublicPreferencesCreateOptOutWhoseWriteFailsIsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	failWrites(env)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: env.UnsubscribeToken(t, aliceLeaves)}

	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
}

// Nor may a confirmation whose write fails.
func TestSitePublicConfirmationsPerformWhoseWriteFailsIsAnError(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	failWrites(env)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: confirmToken(t, env, aliceConfirms)}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
}

// A link of an erased Workspace has nothing left to record into: the button succeeds and writes
// nothing, so a late click never puts an address back into a Workspace whose rows are gone.
func TestSitePublicPreferencesCreateOptOutOfAnErasedWorkspaceRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: env.UnsubscribeToken(t, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: "late-click@example.com", WorkspaceID: fixtures.InErasedID,
	})}

	_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

	require.NoError(t, err)
	recorded := leftSources(t, env, fixtures.InErasedID, "late-click@example.com")
	assert.Empty(t, recorded)
}

// The confirmation link of an erased Workspace records nothing either.
func TestSitePublicConfirmationsPerformOfAnErasedWorkspaceRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: confirmToken(t, env, linktarget.Confirmation{
		Destination: "late-click@example.com", WorkspaceID: fixtures.InErasedID,
	})}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	recorded := confirmationsOf(t, env, fixtures.InErasedID, "late-click@example.com")
	assert.Empty(t, recorded)
}

// reachNextSend is the decision on the next marketing message of the source to Reach's Contact Left.
func reachNextSend(t *testing.T, env *testhelper.TestEnv, source sendingsource.Source) eligibility.Decision {
	t.Helper()
	decision, err := eligibility.New().Check(t.Context(), env.DB.Scoped(fixtures.ReachID), eligibility.CheckInput{
		Channel: channels.Email, Destination: fixtures.ContactReachLeftEmail, Mode: eligibility.Marketing(source),
	})
	require.NoError(t, err)
	return decision
}

// Pressing Confirm on an unexpired link is the person's own act on fresh proof (ADR 0013): it lifts
// the address's opt-out of everything, recorded as email.resubscribed, before the Confirmation, in
// one transaction. A per-source opt-out stays.
func TestSitePublicConfirmationLiftsAnOptOutOfEverything(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicConfirmationsPerformParams{Token: confirmToken(t, env, linktarget.Confirmation{
		Destination: fixtures.ContactReachLeftEmail, WorkspaceID: fixtures.ReachID, ContactID: fixtures.ContactReachLeftID,
	})}

	err := visitor.SitePublicConfirmationsPerform(t.Context(), params)

	require.NoError(t, err)
	fromAutomation := reachNextSend(t, env, sendingsource.Automation(fixtures.AutomationReachActiveID))
	assert.True(t, fromAutomation.Eligible, "the opt-out of everything is lifted")
	fromBroadcasts := reachNextSend(t, env, sendingsource.Broadcasts())
	assert.Equal(t, skipreason.UnsubscribedSource, fromBroadcasts.Reason, "the per-source opt-out stays")
	queued := env.QueuedMessages(t, systemevent.EmailResubscribed, systemevent.EmailConfirmed)
	names := lo.Map(queued, func(m testhelper.QueuedMessage, _ int) string { return m.Envelope.Name })
	require.Equal(t, []string{"email.resubscribed", "email.confirmed"}, names, "the return comes before the Confirmation")
	assert.Equal(t, string(sendingsource.KindEverything), queued[0].Data["source"])
	assert.Equal(t, events.ResubscribedViaConfirmation, queued[0].Data["via"])
	assert.Equal(t, "double_opt_in", queued[1].Data["provenance"])
}

// recentLink is the unsubscribe link of a message sent two days ago, which allows a return until its
// deadline: seven days after the send.
type recentLink struct {
	env      *testhelper.TestEnv
	clock    *testhelper.Clock
	target   linktarget.Unsubscribe
	deadline time.Time
}

// linkOf is the link of the Broadcasts message sent to a Contact of ContactRecords, which has no sender.
func linkOf(t *testing.T, messageID int64) recentLink {
	t.Helper()
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), messageID)
	return recentLink{env: env, clock: clock, deadline: msg.SentAt.Add(7 * 24 * time.Hour), target: linktarget.Unsubscribe{
		WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination,
		Source: sendingsource.Broadcasts(), OutboundMessageID: msg.ID,
	}}
}

// leftByARecentLink is the link Lee left Broadcasts by, a day after the send.
func leftByARecentLink(t *testing.T) recentLink {
	t.Helper()
	return linkOf(t, fixtures.OutboundMessageContactRecordsLeeID)
}

// returnAtTheDeadline returns Lee to Broadcasts through the link at its deadline.
func (l recentLink) returnAtTheDeadline(t *testing.T) {
	t.Helper()
	l.clock.Set(l.deadline)
	link, err := l.env.Tracker.ReadPreference(l.env.UnsubscribeToken(t, l.target))
	require.NoError(t, err)
	// test writes: a sequence under test: the order of this return and the later request is what decides the outcome
	_, err = testhelper.Module[*unsubscriberecording.PreferencePage](l.env).ApplyPreference(t.Context(), l.env.DB.Scoped(l.target.WorkspaceID), link,
		unsubscriberecording.PreferenceChange{Action: unsubscriberecording.PreferenceReturn, Source: l.target.Source})
	require.NoError(t, err)
}

func broadcastsReturn() *siteapi.SitePreferenceReturnInput {
	return &siteapi.SitePreferenceReturnInput{Source: siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindBroadcasts}}
}

func TestThePreferencePageOffersADirectReturnUntilSevenDaysAfterTheSend(t *testing.T) {
	link := leftByARecentLink(t)
	visitor := link.env.SiteAnonymous(t)
	link.clock.Set(link.deadline)
	params := siteapi.SitePublicPreferencesReadParams{Token: link.env.UnsubscribeToken(t, link.target)}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceGrantDirect, page.Widening)
}

// Acme has its confirmation email set up, so a link too old for the return offers a fresh one.
func TestThePreferencePageOffersAFreshLinkOnAnOldOne(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesReadParams{Token: env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: fixtures.AcmeID, Channel: channels.Email, Destination: fixtures.ContactOptedOutOfBroadcastsEmail, Source: sendingsource.Broadcasts(),
	})}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceGrantFreshLink, page.Widening)
}

// Past the deadline a return needs a fresh link, which a Workspace with no sender cannot mail.
func TestThePreferencePageOffersNoReturnAfterTheDeadlineWithoutASender(t *testing.T) {
	link := leftByARecentLink(t)
	visitor := link.env.SiteAnonymous(t)
	link.clock.Set(link.deadline.Add(time.Second))
	params := siteapi.SitePublicPreferencesReadParams{Token: link.env.UnsubscribeToken(t, link.target)}

	page, err := visitor.SitePublicPreferencesRead(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePreferenceGrantUnavailable, page.Widening)
	assert.Equal(t, siteapi.NewOptSitePreferenceWideningReason(siteapi.SitePreferenceWideningReasonNoSender), page.WideningReason)
}

func TestSitePublicPreferencesCreateReturnLiftsTheOptOutUntilTheDeadline(t *testing.T) {
	link := leftByARecentLink(t)
	visitor := link.env.SiteAnonymous(t)
	link.clock.Set(link.deadline)
	params := siteapi.SitePublicPreferencesCreateReturnParams{Token: link.env.UnsubscribeToken(t, link.target)}

	_, err := visitor.SitePublicPreferencesCreateReturn(t.Context(), broadcastsReturn(), params)

	require.NoError(t, err)
	left := leftSources(t, link.env, link.target.WorkspaceID, link.target.Destination)
	assert.Empty(t, left)
	link.env.QueuedOne(t, systemevent.EmailResubscribed, map[string]any{
		"via": events.ResubscribedViaPage, "source": string(sendingsource.KindBroadcasts),
	})
}

// Nora receives Broadcasts already: a return, pressed again or never needed, records nothing.
func TestSitePublicPreferencesCreateReturnOfAPersonWhoReceivesRecordsNothing(t *testing.T) {
	link := linkOf(t, fixtures.OutboundMessageContactRecordsNoraID)
	visitor := link.env.SiteAnonymous(t)
	params := siteapi.SitePublicPreferencesCreateReturnParams{Token: link.env.UnsubscribeToken(t, link.target)}

	_, err := visitor.SitePublicPreferencesCreateReturn(t.Context(), broadcastsReturn(), params)

	require.NoError(t, err)
	announced := link.env.QueuedMessages(t, systemevent.EmailResubscribed)
	assert.Empty(t, announced)
}

// A return needs a link that proves a message was sent there in the last seven days.
func TestSitePublicPreferencesCreateReturnWithoutProofIsRefused(t *testing.T) {
	for name, tc := range map[string]struct {
		messageID int64
		after     time.Duration
	}{
		"a link of no message":              {},
		"a link of a message never sent":    {messageID: fixtures.OutboundMessageContactRecordsLeeSkippedID},
		"a link of a message sent too long": {messageID: fixtures.OutboundMessageContactRecordsLeeID, after: time.Second},
	} {
		t.Run(name, func(t *testing.T) {
			link := leftByARecentLink(t)
			visitor := link.env.SiteAnonymous(t)
			link.clock.Set(link.deadline.Add(tc.after))
			target := link.target
			target.OutboundMessageID = tc.messageID
			params := siteapi.SitePublicPreferencesCreateReturnParams{Token: link.env.UnsubscribeToken(t, target)}

			_, err := visitor.SitePublicPreferencesCreateReturn(t.Context(), broadcastsReturn(), params)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, "A fresh link is needed to make this change.", testhelper.SiteMessage(refused))
		})
	}
}

// A Workspace that lacks a sender mails no fresh link, and the page does not tell.
func TestSitePublicPreferencesCreateFreshLinkMailsNothingWithoutASender(t *testing.T) {
	link := leftByARecentLink(t)
	visitor := link.env.SiteAnonymous(t)
	link.clock.Set(link.deadline.Add(time.Second))
	params := siteapi.SitePublicPreferencesCreateFreshLinkParams{Token: link.env.UnsubscribeToken(t, link.target)}

	_, err := visitor.SitePublicPreferencesCreateFreshLink(t.Context(), params)

	require.NoError(t, err)
	link.env.PerformEnqueuedJobs(t, preferencerequests.SendArgs{})
	recipients := testhelper.MailRecipients(link.env.CustomerMail.Messages())
	assert.Empty(t, recipients)
}

// Stops and the return apply in the order they occurred, even when observed out of order.
func TestSitePublicPreferencesCreateOptOutAppliesInTheOrderOfTheReturn(t *testing.T) {
	for name, tc := range map[string]struct {
		at   time.Duration
		left []sendingsource.Kind
	}{
		"a late stop that occurred before the return changes nothing": {at: -time.Second, left: []sendingsource.Kind{}},
		"a stop that occurred after the return stands":                {at: time.Second, left: []sendingsource.Kind{sendingsource.KindBroadcasts}},
	} {
		t.Run(name, func(t *testing.T) {
			link := leftByARecentLink(t)
			visitor := link.env.SiteAnonymous(t)
			link.returnAtTheDeadline(t)
			link.clock.Set(link.deadline.Add(tc.at))
			params := siteapi.SitePublicPreferencesCreateOptOutParams{Token: link.env.UnsubscribeToken(t, link.target)}

			_, err := visitor.SitePublicPreferencesCreateOptOut(t.Context(), &siteapi.SitePreferenceOptOutInput{}, params)

			require.NoError(t, err)
			sources := leftSources(t, link.env, link.target.WorkspaceID, link.target.Destination)
			assert.Equal(t, tc.left, sources)
		})
	}
}

// The opt-out of everything returns on the spot from a link whose message is recent, and through a
// Confirmation request from an older one.
func TestHowTheEverythingChoiceReturnsDependsOnTheAgeOfTheLink(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageSqConfirmerLeftID)
	deadline := msg.SentAt.Add(7 * 24 * time.Hour)
	clock.Set(deadline)
	token := env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: msg.WorkspaceID, Channel: msg.Channel, Destination: msg.Destination,
		Source: sendingsource.Broadcasts(), OutboundMessageID: msg.ID,
	})
	visitor := env.SiteAnonymous(t)

	recent := everythingWidening(t, visitor, token)
	clock.Advance(time.Second)
	older := everythingWidening(t, visitor, token)

	assert.Equal(t, siteapi.SitePreferenceWideningDirect, recent)
	assert.Equal(t, siteapi.SitePreferenceWideningConfirmationRequest, older)
}

// everythingWidening is how the page offers to return the opt-out of everything.
func everythingWidening(t *testing.T, visitor *siteapi.Client, token string) siteapi.SitePreferenceWidening {
	t.Helper()
	page, err := visitor.SitePublicPreferencesRead(t.Context(), siteapi.SitePublicPreferencesReadParams{Token: token})
	require.NoError(t, err)
	everything, found := lo.Find(page.Sources, func(s siteapi.SitePreferenceSource) bool {
		return s.Source.Kind == siteapi.SendingSourceKindEverything
	})
	require.True(t, found)
	return everything.Widening.Value
}

// A Workspace with no confirmation email set up, FormsHeldBack, has no sender for the request an older link needs.
func TestTheEverythingChoiceDoesNotReturnWithoutASender(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.UnsubscribeToken(t, linktarget.Unsubscribe{
		WorkspaceID: fixtures.FormsHeldBackID, Channel: channels.Email, Destination: fixtures.ContactFormsHeldBackLeftEmail, Source: sendingsource.Broadcasts(),
	})

	everything := everythingWidening(t, env.SiteAnonymous(t), token)

	assert.Equal(t, siteapi.SitePreferenceWideningUnavailable, everything)
}
