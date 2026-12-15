package external_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// optOutByAPI is the customer's server recording the box cleared for alice's address.
func optOutByAPI(t *testing.T, c *externalapi.Client, src sendingsource.Source) {
	t.Helper()
	// test writes: the server's opt-out through /api is what every caller lifts, takes over or reads back
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(src),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
}

func liftBody(src sendingsource.Source) *externalapi.CreateUnsubscribeInput {
	return &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(src)}
}

func aliceBroadcastsEligible(t *testing.T, env *testhelper.TestEnv) bool {
	t.Helper()
	return eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts())).Eligible
}

// aliceOptOutVias is the `via` of each opt-out alice's address stands for, by Sending source.
func aliceOptOutVias(t *testing.T, env *testhelper.TestEnv) map[string]string {
	t.Helper()
	rows, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactAliceEmail)).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(rows, func(r *ent.Unsubscribe) (string, string) { return string(r.SendingSource), string(lo.FromPtr(r.Via)) })
}

// returnedVias is the `via` of each email.resubscribed queued so far, in order.
func returnedVias(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.QueuedMessages(t, systemevent.EmailResubscribed), func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["via"]) })
}

// unsubscribedVias is the `via` of each email.unsubscribed queued so far, in order.
func unsubscribedVias(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.QueuedMessages(t, systemevent.EmailUnsubscribed), func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["via"]) })
}

// consentVias is the `via` of each opt-out alice's consent read shows standing on email.
func consentVias(t *testing.T, c *externalapi.Client) []externalapi.NilOptOutVia {
	t.Helper()
	read := channelOf(t, consentOf(t, c, fixtures.ContactAliceID), externalapi.ChannelStateChannelEmail)
	return lo.Map(read.OptOuts, func(o externalapi.StandingOptOut, _ int) externalapi.NilOptOutVia { return o.Via })
}

// aliceHistory is the Consent history lines of alice's email address.
func aliceHistory(t *testing.T, c *externalapi.Client) []string {
	t.Helper()
	email := channelOf(t, consentOf(t, c, fixtures.ContactAliceID), externalapi.ChannelStateChannelEmail)
	return testhelper.ConsentHistoryLines(t, &email)
}

// The box cleared and ticked again: an opt-out an API token recorded has the `via` `api`, and the
// lift returns the address to the source. The return is in the Contact's history as the server's.
func TestTheServerLiftsTheOptOutItRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	optOutByAPI(t, c, sendingsource.Broadcasts())
	mailedBefore := aliceBroadcastsEligible(t, env)
	require.False(t, mailedBefore)
	vias := consentVias(t, c)
	assert.Equal(t, []externalapi.NilOptOutVia{externalapi.NewNilOptOutVia(externalapi.OptOutViaAPI)}, vias)

	lifted, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
	require.NoError(t, err)
	assert.True(t, lifted.Lifted)

	mailable := aliceBroadcastsEligible(t, env)
	assert.True(t, mailable, "the Contact can be mailed from that source again")
	returned := returnedVias(t, env)
	assert.Equal(t, []string{events.ResubscribedViaAPI}, returned)
	history := aliceHistory(t, c)
	sayServer := lo.ContainsBy(history, func(line string) bool { return strings.HasSuffix(line, " returned source=broadcasts via=api") })
	assert.True(t, sayServer, "the return says the server made it")
}

// An opt-out of a Sending source is lifted alone: another source and a Suppression stand.
func TestALiftOfOneSourceLeavesTheOthersAndASuppression(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite, apitokens.ScopeSuppressionsWrite)
	optOutByAPI(t, c, sendingsource.Broadcasts())
	optOutByAPI(t, c, sendingsource.Everything())
	_, err := c.SuppressionsCreate(t.Context(), &externalapi.CreateSuppressionInput{Destination: fixtures.ContactAliceEmail}, externalapi.SuppressionsCreateParams{})
	require.NoError(t, err)

	lifted, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
	require.NoError(t, err)
	assert.True(t, lifted.Lifted)

	standing := aliceOptOutVias(t, env)
	assert.Equal(t, map[string]string{"everything": "api"}, standing)
	d := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, d.Eligible, "an opt-out of everything stands under the lifted source")
	_, err = c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Everything()), externalapi.UnsubscribesLiftParams{})
	require.NoError(t, err)
	afterBoth := eligible(t, env, fixtures.ContactAliceEmail, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.Suppressed, afterBoth.Reason, "a Suppression still protects the address")
}

// aliceOptsOutBy records the opt-out of alice's address from broadcasts the way via says, as the
// person or a Member does, never through an API token.
func aliceOptsOutBy(t *testing.T, env *testhelper.TestEnv, via string) {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID)
	target := linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactAliceEmail,
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID,
	}
	u := testhelper.Module[*unsubscriberecording.UseCase](env)
	switch via {
	case events.UnsubscribedByLink:
		// test writes: the opt-out by the person's link is the fact the lift is refused over
		require.NoError(t, u.RecordLink(t.Context(), s, target))
	case events.UnsubscribedByOneClick:
		// test writes: the opt-out by a mailbox provider's one-click request is the fact the lift is refused over
		require.NoError(t, u.RecordOneClick(t.Context(), s, target))
	case events.UnsubscribedByManual:
		// test writes: the opt-out a Member records by hand is the fact the lift is refused over
		_, err := u.OptOut(t.Context(), s, unsubscriberecording.OptOutInput{Channel: channels.Email, Destination: fixtures.ContactAliceEmail})
		require.NoError(t, err)
	case events.UnsubscribedByImported:
		// test writes: the opt-out an import brings is the fact the lift is refused over
		_, err := testhelper.Module[*channelstop.Module](env).EmailUnsubscribe(t.Context(), s, channelstop.HandStop{
			Destination: fixtures.ContactAliceEmail, Source: sendingsource.Broadcasts(), Via: events.UnsubscribedByImported,
		})
		require.NoError(t, err)
	default:
		require.Failf(t, "no such way", "%s", via)
	}
}

// Only an opt-out of `api` is lifted: each other way the person stopped is refused with its `via`,
// and the opt-out stands.
func TestALiftOfAnOptOutMadeAnotherWayIsRefusedWithItsVia(t *testing.T) {
	for _, via := range []string{events.UnsubscribedByLink, events.UnsubscribedByOneClick, events.UnsubscribedByManual, events.UnsubscribedByImported} {
		t.Run(via, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			aliceOptsOutBy(t, env, via)

			_, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
			refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
			assert.Equal(t, externalapi.ProblemCode(validation.CodeUnsubscribeNotLiftable), refused.Code)
			assert.Equal(t, via, refused.Via.Value, "the answer says how the person stopped")
			mailable := aliceBroadcastsEligible(t, env)
			assert.False(t, mailable, "the opt-out stands")
			returned := returnedVias(t, env)
			assert.Equal(t, []string{}, returned)
		})
	}
}

// A later opt-out by another route takes over an `api` one, which the server then cannot lift; an
// `api` one never takes over another. A takeover is no second unsubscribe.
func TestALaterOptOutTakesOverAnAPIOneAndNeverTheOtherWay(t *testing.T) {
	t.Run("the person's link after the server's opt-out", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
		optOutByAPI(t, c, sendingsource.Broadcasts())
		aliceOptsOutBy(t, env, events.UnsubscribedByLink)

		standing := aliceOptOutVias(t, env)
		assert.Equal(t, map[string]string{"broadcasts": "link"}, standing)
		unsubscribed := unsubscribedVias(t, env)
		assert.Equal(t, []string{events.UnsubscribedByAPI}, unsubscribed, "a takeover counts no second unsubscribe")
		_, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
		assert.Equal(t, events.UnsubscribedByLink, refused.Via.Value)
	})
	t.Run("the server's opt-out after a Member's", func(t *testing.T) {
		env := testhelper.Setup(t)
		c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
		aliceOptsOutBy(t, env, events.UnsubscribedByManual)
		optOutByAPI(t, c, sendingsource.Broadcasts())

		standing := aliceOptOutVias(t, env)
		assert.Equal(t, map[string]string{"broadcasts": "manual"}, standing)
		_, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
		refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
		assert.Equal(t, events.UnsubscribedByManual, refused.Via.Value)
	})
}

// A lift with nothing to lift succeeds and says so, and publishes nothing; a repeat under the same
// idempotency key answers as the first did.
func TestALiftWithNothingToLiftSucceedsAndPublishesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	for range 2 {
		answer, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
		require.NoError(t, err)
		assert.False(t, answer.Lifted)
	}
	nothingReturned := returnedVias(t, env)
	assert.Equal(t, []string{}, nothingReturned)

	optOutByAPI(t, c, sendingsource.Broadcasts())
	params := externalapi.UnsubscribesLiftParams{IdempotencyKey: externalapi.NewOptString("lift-1")}
	first, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), params)
	require.NoError(t, err)
	again, err := c.UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), params)
	require.NoError(t, err)
	assert.True(t, first.Lifted)
	assert.Equal(t, first, again, "a repeat answers what the first answered")
	returned := returnedVias(t, env)
	assert.Equal(t, []string{events.ResubscribedViaAPI}, returned, "a repeat publishes nothing more")
}

// Another Channel is refused, and its opt-out stands.
func TestALiftOnAnotherChannelIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	_, err := c.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS), Destination: fixtures.ContactTexterPhone,
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)

	_, err = c.UnsubscribesLift(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS), Destination: fixtures.ContactTexterPhone,
	}, externalapi.UnsubscribesLiftParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	standing, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.ChannelEQ(channels.SMS)).Select(unsubscribe.FieldDestination).Strings(t.Context())
	require.NoError(t, err)
	assert.Contains(t, standing, fixtures.ContactTexterPhone, "the SMS opt-out stands")
}

// The lift needs the scope create needs, and an Agent connection's opt-out is `manual`, which
// nothing lifts.
func TestTheLiftNeedsTheWriteScopeAndAnAgentsOptOutIsManual(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).UnsubscribesLift(t.Context(), liftBody(sendingsource.Broadcasts()), externalapi.UnsubscribesLiftParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	// Mel's Agent connection in Vehement, which holds contacts:write.
	agent := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.VehementMemberAgentConnectionPrefix, fixtures.VehementMemberAgentConnectionSecret))
	_, err = agent.UnsubscribesCreate(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactVehementVicEmail}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	vias, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactVehementVicEmail)).Select(unsubscribe.FieldVia).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{events.UnsubscribedByManual}, vias)

	_, err = agent.UnsubscribesLift(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactVehementVicEmail}, externalapi.UnsubscribesLiftParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, events.UnsubscribedByManual, refused.Via.Value)
}

// moveAlice changes alice's address through the API and returns the new one.
func moveAlice(t *testing.T, c *externalapi.Client) string {
	t.Helper()
	id := entityIDString(fixtures.ContactAliceID)
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ID: id})
	require.NoError(t, err)
	const moved = "alice.moved@example.com"
	// test writes: the change of address is what carries the opt-out to the new one
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{Email: externalapi.NewOptNilEmailAddress(moved)},
		externalapi.ContactsUpdateParams{ID: id, IfMatch: read.ETag})
	require.NoError(t, err)
	return moved
}

// An opt-out carried to a new address keeps its `via` (ADR 0265, ADR 0270): the server lifts it there
// when it was an `api` one.
func TestAnAPIOptOutCarriedToANewAddressIsLiftedThere(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	optOutByAPI(t, c, sendingsource.Broadcasts())
	moved := moveAlice(t, c)

	answer, err := c.UnsubscribesLift(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: moved}, externalapi.UnsubscribesLiftParams{})
	require.NoError(t, err)
	assert.True(t, answer.Lifted)
}

// A Member's opt-out carried to a new address is not lifted there: it is still `manual`.
func TestAManualOptOutCarriedToANewAddressIsNotLiftedThere(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite)
	aliceOptsOutBy(t, env, events.UnsubscribedByManual)
	moved := moveAlice(t, c)

	_, err := c.UnsubscribesLift(t.Context(), &externalapi.CreateUnsubscribeInput{Destination: moved}, externalapi.UnsubscribesLiftParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
	assert.Equal(t, events.UnsubscribedByManual, refused.Via.Value)
}
