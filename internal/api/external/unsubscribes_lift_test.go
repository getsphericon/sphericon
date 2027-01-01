package external_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/unsubscribe"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/linktarget"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unsubscriberecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// liftOf is the request that lifts the opt-out of the address from the Sending source.
func liftOf(destination string, src sendingsource.Source) *externalapi.CreateUnsubscribeInput {
	return &externalapi.CreateUnsubscribeInput{Destination: destination, SendingSource: testhelper.SendingSourceIn(src)}
}

// resubscribedVias is the `via` of each email.resubscribed queued so far, in order.
func resubscribedVias(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return lo.Map(env.QueuedMessages(t, systemevent.EmailResubscribed), func(m testhelper.QueuedMessage, _ int) string { return fmt.Sprint(m.Data["via"]) })
}

// The box cleared and ticked again: an opt-out an API token recorded is lifted by the server, and the
// address returns to the source.
func TestTheServerLiftsTheOptOutItRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const address = fixtures.ContactOptlineServerLeftEmail

	lifted, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(address, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	assert.True(t, lifted.Lifted)
	standing := standingOptOuts(t, env, fixtures.OptlineID, address)
	assert.Empty(t, standing)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.Email, address, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.True(t, decision.Eligible, "the Contact can be mailed from that source again")
	returned := resubscribedVias(t, env)
	assert.Equal(t, []string{events.ResubscribedViaAPI}, returned)
}

func TestTheServerLiftRecordsTheTopicReturnedTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	lifted, err := c.UnsubscribeLiftsCreate(t.Context(),
		liftOf(fixtures.ContactOptlineTopicLeftEmail, sendingsource.Topic(fixtures.TopicOptlineOffersID)), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	assert.True(t, lifted.Lifted)
	type returnedTo struct {
		source  sendingsource.Kind
		topicID int64
		via     string
	}
	returned := testhelper.Queued[*contactevents.EmailResubscribed](t, env, systemevent.EmailResubscribed)
	assert.Equal(t, []returnedTo{{sendingsource.KindTopic, fixtures.TopicOptlineOffersID, events.ResubscribedViaAPI}},
		lo.Map(returned, func(event *contactevents.EmailResubscribed, _ int) returnedTo {
			return returnedTo{event.Source, event.TopicID, event.Via}
		}))
	left, err := scoped.New(env.DB, fixtures.OptlineID).Unsubscribe().Query().
		Where(unsubscribe.DestinationEQ(fixtures.ContactOptlineTopicLeftEmail)).All(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.TopicOptlineArchivedID}, lo.Map(left, func(r *ent.Unsubscribe, _ int) int64 { return lo.FromPtr(r.TopicID) }))
}

// The lift is in the Audit log under the token that asked, naming what it lifted and never the address.
func TestALiftIsAuditedWithoutTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(fixtures.ContactOptlineServerLeftEmail, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	type audited struct {
		Actor      string
		Action     auditaction.Action
		TargetType string
		TargetID   string
		Diff       map[string]any
	}
	all := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Map(all, func(e *events.AuditEntry, _ int) audited {
		return audited{Actor: e.Actor.Kind, Action: e.Action, TargetType: e.TargetType, TargetID: e.TargetID, Diff: e.Diff}
	})
	assert.Equal(t, []audited{{
		Actor: events.ActorAPIToken, Action: auditaction.UnsubscribeLift, TargetType: unsubscribe.Label,
		TargetID: strconv.Itoa(fixtures.UnsubscribeOptlineServerID),
		Diff:     map[string]any{"channel": "email", "sendingSource": "broadcasts"},
	}}, entries)
	raw, err := json.Marshal(all)
	require.NoError(t, err)
	assert.NotContains(t, string(raw), fixtures.ContactOptlineServerLeftEmail)
}

// An opt-out of a Sending source is lifted alone: another source stands, and under an opt-out of
// everything the Contact is still not sent to.
func TestALiftOfOneSourceLeavesTheOthers(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const address = fixtures.ContactOptlineEverythingStandsEmail

	lifted, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(address, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	assert.True(t, lifted.Lifted)
	standing := standingOptOuts(t, env, fixtures.OptlineID, address)
	assert.Equal(t, []string{"everything api"}, standing)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.Email, address, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.False(t, decision.Eligible)
	assert.Equal(t, skipreason.UnsubscribedEverything, decision.Reason)
}

// A lift removes no Suppression, which still protects the address.
func TestALiftLeavesASuppression(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const address = fixtures.ContactOptlineSuppressedLeftEmail

	lifted, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(address, sendingsource.Everything()), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	assert.True(t, lifted.Lifted)
	decision := eligibleIn(t, env, fixtures.OptlineID, channels.Email, address, eligibility.Marketing(sendingsource.Broadcasts()))
	assert.Equal(t, skipreason.Suppressed, decision.Reason)
}

// Only an opt-out of `api` is lifted: each other way the person stopped is refused with its `via`,
// and the opt-out stands.
func TestALiftOfAnOptOutMadeAnotherWayIsRefusedWithItsVia(t *testing.T) {
	for name, tc := range map[string]struct{ address, via string }{
		"by the person's link":        {fixtures.ContactOptlineLinkLeftEmail, events.UnsubscribedByLink},
		"by a one-click request":      {fixtures.ContactOptlineOneClickLeftEmail, events.UnsubscribedByOneClick},
		"by a Member's hand":          {fixtures.ContactOptlineHandLeftEmail, events.UnsubscribedByManual},
		"by an import from elsewhere": {fixtures.ContactOptlineImportLeftEmail, events.UnsubscribedByImported},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsWrite)

			_, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(tc.address, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
			assert.Equal(t, externalapi.ProblemCode(validation.CodeUnsubscribeNotLiftable), refused.Code)
			assert.Equal(t, tc.via, refused.Via.Value, "the answer says how the person stopped")
			standing := standingOptOuts(t, env, fixtures.OptlineID, tc.address)
			assert.Equal(t, []string{"broadcasts " + tc.via}, standing)
			returned := resubscribedVias(t, env)
			assert.Empty(t, returned)
		})
	}
}

// The person's link takes over an `api` opt-out, which the server then cannot lift. A takeover is no
// second unsubscribe.
func TestThePersonsLinkTakesOverAnAPIOptOut(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the stop by the link or the one click is the way of opting out that the lift under test must refuse or keep
	env.OptOutByLink(t, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactOptlineServerLeftEmail,
		WorkspaceID: fixtures.OptlineID, ContactID: fixtures.ContactOptlineServerLeftID,
	})

	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineServerLeftEmail)
	assert.Equal(t, []string{"broadcasts link"}, standing)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	assert.Empty(t, unsubscribed)
}

// A mailbox provider's one-click request takes over an `api` one as the person's link does.
func TestAOneClickRequestTakesOverAnAPIOptOut(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the stop by the link or the one click is the way of opting out that the lift under test must refuse or keep
	env.OptOutByOneClick(t, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactOptlineServerLeftEmail,
		WorkspaceID: fixtures.OptlineID, ContactID: fixtures.ContactOptlineServerLeftID,
	})

	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineServerLeftEmail)
	assert.Equal(t, []string{"broadcasts one_click"}, standing)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	assert.Empty(t, unsubscribed)
}

// A Member's opt-out takes over an `api` one too.
func TestAMembersOptOutTakesOverAnAPIOne(t *testing.T) {
	env := testhelper.Setup(t)
	hand := testhelper.Module[*unsubscriberecording.Hand](env)

	// test writes: the opt-out a Member records by hand is the operation under test
	_, err := hand.OptOut(t.Context(), scoped.New(env.DB, fixtures.OptlineID), unsubscriberecording.OptOutInput{
		Channel: channels.Email, Destination: fixtures.ContactOptlineServerLeftEmail, Source: sendingsource.Broadcasts(),
	})

	require.NoError(t, err)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineServerLeftEmail)
	assert.Equal(t, []string{"broadcasts manual"}, standing)
	unsubscribed := env.QueuedMessages(t, systemevent.EmailUnsubscribed)
	assert.Empty(t, unsubscribed)
}

// An `api` opt-out never takes over another.
func TestTheServersOptOutNeverTakesOverAMembers(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribesCreate(t.Context(), liftOf(fixtures.ContactOptlineHandLeftEmail, sendingsource.Broadcasts()), externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineHandLeftEmail)
	assert.Equal(t, []string{"broadcasts manual"}, standing)
}

// A lift with nothing to lift succeeds and says so, and publishes and audits nothing.
func TestALiftWithNothingToLiftSucceedsAndPublishesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	answer, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(fixtures.ContactAliceEmail, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

	require.NoError(t, err)
	assert.False(t, answer.Lifted)
	returned := resubscribedVias(t, env)
	assert.Empty(t, returned)
	audited := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, audited)
}

// The key holds the answer of the first lift: a retry is answered with it and lifts nothing, so the
// opt-out the fixtures still hold stands.
func TestALiftRetriedUnderItsIdempotencyKeyAnswersAsTheFirstDid(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	form := liftOf(fixtures.ContactOptlineServerLeftEmail, sendingsource.Broadcasts())

	again, err := c.UnsubscribeLiftsCreate(t.Context(), form, externalapi.UnsubscribeLiftsCreateParams{IdempotencyKey: externalapi.NewOptString("lift-1")})

	require.NoError(t, err)
	assert.True(t, again.Lifted)
	returned := resubscribedVias(t, env)
	assert.Empty(t, returned)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineServerLeftEmail)
	assert.Equal(t, []string{"broadcasts api"}, standing)
}

// Another Channel is refused, and its opt-out stands.
func TestALiftOnAnotherChannelIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.UnsubscribeLiftsCreate(t.Context(), &externalapi.CreateUnsubscribeInput{
		Channel: externalapi.NewOptConsentChannel(externalapi.ConsentChannelSMS), Destination: fixtures.ContactOptlineTextLeftPhone,
	}, externalapi.UnsubscribeLiftsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineTextLeftPhone)
	assert.Equal(t, []string{"everything api"}, standing)
}

// The lift needs the scope create needs.
func TestTheLiftNeedsTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	_, err := c.UnsubscribeLiftsCreate(t.Context(), liftOf(fixtures.ContactOptlineServerLeftEmail, sendingsource.Broadcasts()), externalapi.UnsubscribeLiftsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
	standing := standingOptOuts(t, env, fixtures.OptlineID, fixtures.ContactOptlineServerLeftEmail)
	assert.Equal(t, []string{"broadcasts api"}, standing)
}

// An Agent connection's opt-out is `manual`, which nothing lifts: an agent's call is not the
// customer's server mirroring a box the person cleared.
func TestAnAgentsOptOutIsManual(t *testing.T) {
	env := testhelper.Setup(t)
	// Mel's Agent connection in Vehement, which holds contacts:write.
	agent := env.ExternalOverMCP(t, credentials.APIToken.Value(fixtures.VehementMemberAgentConnectionPrefix, fixtures.VehementMemberAgentConnectionSecret))

	_, err := agent.UnsubscribesCreate(t.Context(), liftOf(fixtures.ContactVehementVicEmail, sendingsource.Broadcasts()), externalapi.UnsubscribesCreateParams{})

	require.NoError(t, err)
	vias, err := env.Unscoped.Unsubscribe.Query().Where(unsubscribe.DestinationEQ(fixtures.ContactVehementVicEmail)).Select(unsubscribe.FieldVia).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{events.UnsubscribedByManual}, vias)
}

// An opt-out carried to a new address keeps its `via` (ADR 0265, ADR 0270), so the server can lift
// an `api` one there and no other.
func TestAnOptOutCarriedToANewAddressKeepsItsVia(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		via     string
	}{
		"the server's": {fixtures.ContactOptlineServerLeftID, events.UnsubscribedByAPI},
		"a Member's":   {fixtures.ContactOptlineHandLeftID, events.UnsubscribedByManual},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.OptlineID, apitokens.ScopeContactsWrite))
			const moved = "moved@optline.test"

			_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{Email: externalapi.NewOptNilEmailAddress(moved)},
				externalapi.ContactsUpdateParams{ContactID: entityIDString(tc.contact), IfMatch: testhelper.ETag(1)})

			require.NoError(t, err)
			standing := standingOptOuts(t, env, fixtures.OptlineID, moved)
			assert.Equal(t, []string{"broadcasts " + tc.via}, standing)
		})
	}
}

// A takeover is no second unsubscribe: the person's link, followed from a Broadcast's message after the
// server recorded the opt-out, leaves the Broadcast's count of unsubscribes where it was.
func TestATakeoverLeavesABroadcastsUnsubscribeCountUnchanged(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the stop by the link or the one click is the way of opting out that the lift under test must refuse or keep
	env.OptOutByLink(t, linktarget.Unsubscribe{
		Channel: channels.Email, Source: sendingsource.Broadcasts(), Destination: fixtures.ContactOptlineMailedEmail,
		WorkspaceID: fixtures.OptlineID, ContactID: fixtures.ContactOptlineMailedID, BroadcastID: fixtures.BroadcastOptlineID,
		OutboundMessageID: fixtures.OutboundMessageOptlineMailedID,
	})

	row, err := scoped.New(env.DB, fixtures.OptlineID).Unsubscribe().Query().Where(unsubscribe.DestinationEQ(fixtures.ContactOptlineMailedEmail)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, unsubscribevia.Link, lo.FromPtr(row.Via), "the link took the row over")
	counted := env.JobsOf(t, jobs.BroadcastUnsubscribeEventArgs{}.Kind())
	assert.Empty(t, counted, "no unsubscribe is counted against the Broadcast")
}
