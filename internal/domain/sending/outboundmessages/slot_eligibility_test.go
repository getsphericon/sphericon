package outboundmessages_test

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connectionlimiter"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/consentorder"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram/telegramtest"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
)

// Send-eligibility is asked again after a send's wait for its slot (ADR 0409): what was recorded
// meanwhile stops the message.

// waiting is an env on a standing clock whose sends run *during in each wait for a slot.
func waiting(t *testing.T) (env *testhelper.TestEnv, during *func()) {
	t.Helper()
	during = new(func())
	clock := startClock()
	env = testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithSlotWait(func(context.Context, time.Duration) error {
		if *during != nil {
			(*during)()
		}
		return nil
	}))
	return env, during
}

// sendNow is a Send of req in the Workspace ws through the Instance's module.
func sendNow(t *testing.T, env *testhelper.TestEnv, ws int64, req outboundmessages.Request) outboundmessages.Result {
	t.Helper()
	// test writes: Send is the operation under test: every caller asserts what the send came to
	res, err := testhelper.Module[*outboundmessages.Module](env).Send(t.Context(), env.DB.Scoped(ws), req)
	require.NoError(t, err)
	return res
}

// optOut records that dest opted out of everything on the Channel.
func optOut(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, dest string) {
	t.Helper()
	// test writes: the opt-out recorded while the send waits is the scenario under test
	_, err := testhelper.Module[*unsubscribes.Module](env).Add(t.Context(), env.DB.Scoped(ws), unsubscribes.OptOut{
		Channel: ch, Destination: dest, Source: sendingsource.Everything(), Via: unsubscribevia.Manual, At: consentorder.At(time.Now()),
	})
	require.NoError(t, err)
}

func suppress(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, dest string) {
	t.Helper()
	// test writes: the Suppression recorded while the send waits is the scenario under test
	err := testhelper.Module[*suppressions.Module](env).Add(t.Context(), env.DB.Scoped(ws), suppressions.Entry{
		Channel: ch, Destination: dest, Reason: suppressionfact.Manual,
	})
	require.NoError(t, err)
}

func TestWhatIsRecordedWhileASendWaitsSkipsIt(t *testing.T) {
	stops := map[string]struct {
		record func(t *testing.T, env *testhelper.TestEnv, ws int64, ch channels.Channel, dest string)
		reason skipreason.Reason
	}{
		"an opt-out":    {optOut, skipreason.UnsubscribedEverything},
		"a suppression": {suppress, skipreason.Suppressed},
	}
	// Each channel has a first send, which takes the token the account holds, and the one that waits.
	type scenario struct {
		ws    int64
		dest  string
		first func(t *testing.T, env *testhelper.TestEnv) outboundmessages.Request
		next  func(t *testing.T, env *testhelper.TestEnv) outboundmessages.Request
		// reached is the ids of the messages that reached the provider, and of is the one of a message.
		reached func(t *testing.T, env *testhelper.TestEnv) []string
		of      func(t *testing.T, env *testhelper.TestEnv, messageID int64) []string
	}
	email := func(req func(*testing.T, *testhelper.TestEnv, string) outboundmessages.Request) scenario {
		of := func(key string) func(*testing.T, *testhelper.TestEnv) outboundmessages.Request {
			return func(t *testing.T, env *testhelper.TestEnv) outboundmessages.Request {
				return named(req(t, env, key), fixtures.IntegrationAcmeLimitS1ID)
			}
		}
		return scenario{
			ws: fixtures.AcmeID, dest: fixtures.ContactAliceEmail, first: of("wait:1"), next: of("wait:2"),
			reached: func(_ *testing.T, env *testhelper.TestEnv) []string {
				return lo.Map(outboundIDs(env.CustomerMail.Messages()), func(id int64, _ int) string { return strconv.FormatInt(id, 10) })
			},
			of: func(_ *testing.T, _ *testhelper.TestEnv, id int64) []string {
				return []string{strconv.FormatInt(id, 10)}
			},
		}
	}
	text := func(ref func(*testing.T, *testhelper.TestEnv) outboundmessages.Ref) scenario {
		of := func(key string) func(*testing.T, *testhelper.TestEnv) outboundmessages.Request {
			return func(t *testing.T, env *testhelper.TestEnv) outboundmessages.Request {
				req := textToIn(t, env, env.SMSSender(fixtures.IntegrationPacerSmsID, fixtures.IntegrationPacerSmsIngestKey), fixtures.ContactPacerAdaID, fixtures.BroadcastPacerSmsHelloID, key)
				req.Ref = ref(t, env)
				return req
			}
		}
		return scenario{
			ws: fixtures.PacerID, dest: fixtures.ContactPacerAdaPhone, first: of("wait:1"), next: of("wait:2"),
			reached: func(_ *testing.T, env *testhelper.TestEnv) []string { return textIDs(env.SMS.Texts()) },
			of: func(t *testing.T, env *testhelper.TestEnv, id int64) []string {
				return providerIDsOf(t, env, id)
			},
		}
	}
	scenarios := map[string]struct {
		channel channels.Channel
		scenario
	}{
		"a Broadcast's email": {channels.Email, email(func(t *testing.T, env *testhelper.TestEnv, key string) outboundmessages.Request {
			return marketing(t, env, key, fixtures.ContactAliceID)
		})},
		"an Automation's email": {channels.Email, email(automated)},
		"a Broadcast's text": {channels.SMS, text(func(*testing.T, *testhelper.TestEnv) outboundmessages.Ref {
			return outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastPacerSmsHelloID}
		})},
		"an Automation's text": {channels.SMS, text(func(t *testing.T, env *testhelper.TestEnv) outboundmessages.Ref {
			ref, ok := automated(t, env, "unused").Ref.(outboundmessages.AutomationRef)
			require.True(t, ok)
			ref.AutomationID = fixtures.AutomationPacerTextsID
			ref.Step.VersionID = fixtures.AutomationPacerTextsVersionID
			ref.Step.StepID = automationstep.MustParseID("8a0b3c52-9103-4c1e-9a1e-910300000002")
			return ref
		})},
	}
	for scenarioName, c := range scenarios {
		for stopName, stop := range stops {
			t.Run(stopName+" stops "+scenarioName, func(t *testing.T) {
				env, during := waiting(t)
				first := sendNow(t, env, c.ws, c.first(t, env))
				require.Equal(t, outboundmessages.Sent, first.Outcome)
				waited := false
				*during = func() {
					waited = true
					stop.record(t, env, c.ws, c.channel, c.dest)
				}

				res := sendNow(t, env, c.ws, c.next(t, env))

				require.True(t, waited, "the send waited for its slot")
				assert.Equal(t, outboundmessages.Skipped, res.Outcome)
				assert.Equal(t, stop.reason, res.SkippedReason)
				reached, onlyFirst := c.reached(t, env), c.of(t, env, first.MessageID)
				assert.Equal(t, onlyFirst, reached, "the provider is not called")
				places := counted(t, env, c.ws, c.channel, c.dest)
				assert.Equal(t, 1, places, "the skipped message holds no place")
			})
		}
	}
}

// A message Skipped after its wait gives back what it spent: its slot, and its count under the
// maximum per 24 hours and under the Send cap.
func TestAMessageSkippedAfterItsWaitGivesBackWhatItSpent(t *testing.T) {
	for name, c := range map[string]struct {
		ws, contact, integration int64
		email                    string
		counted                  countedUnder
	}{
		"the maximum per 24 hours": {ws: fixtures.AcmeID, contact: fixtures.ContactAliceID, integration: fixtures.IntegrationAcmeLimitS1D2ID, email: fixtures.ContactAliceEmail, counted: countedUnder{ProviderLimit: 1}},
		"the Send cap":             {ws: fixtures.DomCap2Sec1ID, contact: fixtures.ContactDomCap2Sec1ID, integration: fixtures.IntegrationDomCap2Sec1ID, email: fixtures.ContactDomCap2Sec1Email, counted: countedUnder{SendCap: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			clock := startClock()
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			var during func()
			m := configured(env, outboundmessages.Config{SendCaps: true, Wait: func(context.Context, time.Duration) error {
				during()
				return nil
			}})
			send := func(key string) outboundmessages.Result {
				// test writes: Send is the operation under test.
				res, err := m.Send(t.Context(), env.DB.Scoped(c.ws), named(marketing(t, env, key, c.contact), c.integration))
				require.NoError(t, err)
				return res
			}
			require.Equal(t, outboundmessages.Sent, send("wait:1").Outcome)
			before := countedVia(t, env, m, channels.Email, c.ws, c.integration)
			during = func() { suppress(t, env, c.ws, channels.Email, c.email) }

			res := send("wait:2")

			assert.Equal(t, outboundmessages.Skipped, res.Outcome)
			after := countedVia(t, env, m, channels.Email, c.ws, c.integration)
			assert.Equal(t, before, after)
			assert.Equal(t, c.counted, after, "only the first message is counted")
			connection := connectionOf(t, env, c.ws, c.integration)
			limiter := env.Unscoped.ConnectionLimiter.Query().Where(connectionlimiter.ConnectionID(connection.ID)).OnlyX(t.Context())
			assert.InDelta(t, 0, *limiter.SecondTokens, 1e-9, "the slot is free again")
		})
	}
}

var textUnsubscribeToken = regexp.MustCompile(`/e/u/([A-Za-z0-9._-]+)`)

// Tia holds two chats on Pacer's bot: the chat that opts out while the message waits gets nothing,
// and the other gets the message with its own unsubscribe link.
func TestAChatThatStopsWhileTheSendWaitsIsDroppedAlone(t *testing.T) {
	for name, stopped := range map[string]struct{ stopped, left string }{
		"the chat the message was rendered for": {"91031", "91032"},
		"a later chat":                          {"91032", "91031"},
	} {
		t.Run(name, func(t *testing.T) {
			env, during := waiting(t)
			env.Telegram.AddBotToken(fixtures.IntegrationPacerTelegramID, "pacer_fixture_bot", "910301:AAfixturetokenpacerbot0000000000000")
			toContact := func(contactID int64, key string) outboundmessages.Request {
				c := env.Unscoped.Contact.GetX(t.Context(), contactID)
				return outboundmessages.Request{
					Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastPacerTelegramChathamID}, Key: key, Contact: c,
					Content:       outboundmessages.TelegramContent{Text: "Hello, leave at {{ unsubscribe_url }}"},
					IntegrationID: new(int64(fixtures.IntegrationPacerTelegramID)),
				}
			}
			first := sendNow(t, env, fixtures.PacerID, toContact(fixtures.ContactPacerBenID, "wait:1"))
			require.Equal(t, outboundmessages.Sent, first.Outcome)
			*during = func() { optOut(t, env, fixtures.PacerID, channels.Telegram, stopped.stopped) }

			res := sendNow(t, env, fixtures.PacerID, toContact(fixtures.ContactPacerTiaID, "wait:2"))

			assert.Equal(t, outboundmessages.Sent, res.Outcome)
			requests := env.Telegram.RequestsOf(telegramtest.SendMessage)[1:]
			chats := lo.Map(requests, func(r telegramtest.Request, _ int) string { return r.String("chat_id") })
			require.Equal(t, []string{stopped.left}, chats)
			token := textUnsubscribeToken.FindStringSubmatch(requests[0].String("text"))
			require.NotNil(t, token)
			target, err := testhelper.Module[*messagetoken.Tracker](env).DecodeUnsub(token[1])
			require.NoError(t, err)
			assert.Equal(t, stopped.left, target.Destination, "the link opts out the chat that got it")
			dropped := counted(t, env, fixtures.PacerID, channels.Telegram, stopped.stopped)
			assert.Zero(t, dropped)
			kept := counted(t, env, fixtures.PacerID, channels.Telegram, stopped.left)
			assert.Equal(t, 1, kept)
		})
	}
}

// A check after the wait that cannot be made fails closed: nothing goes out, the claim is released
// for the retry and the slot is given back.
func TestEligibilityFailureAfterTheWaitSendsNothing(t *testing.T) {
	env, during := waiting(t)
	m := testhelper.Module[*outboundmessages.Module](env)
	req := func(key string) outboundmessages.Request {
		return named(marketing(t, env, key, fixtures.ContactAliceID), fixtures.IntegrationAcmeLimitS1ID)
	}
	first := sendNow(t, env, fixtures.AcmeID, req("wait:1"))
	require.Equal(t, outboundmessages.Sent, first.Outcome)
	*during = func() {
		// The eligibility rule runs through the Workspace's Suppression query.
		env.Unscoped.Suppression.Intercept(ent.InterceptFunc(func(_ ent.Querier) ent.Querier {
			return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
				return nil, errors.New("rule store unavailable")
			})
		}))
	}

	// test writes: Send is the operation under test.
	_, err := m.Send(t.Context(), acme(env), req("wait:2"))

	require.ErrorContains(t, err, "rule store unavailable")
	reached := outboundIDs(env.CustomerMail.Messages())
	assert.Equal(t, []int64{first.MessageID}, reached)
	leased := acme(env).OutboundMessage().Query().
		Where(outboundmessage.IdempotencyKey("wait:2"), outboundmessage.LeaseEndsAtNotNil()).IDsX(t.Context())
	assert.Empty(t, leased)
	connection := connectionOf(t, env, fixtures.AcmeID, fixtures.IntegrationAcmeLimitS1ID)
	limiter := env.Unscoped.ConnectionLimiter.Query().Where(connectionlimiter.ConnectionID(connection.ID)).OnlyX(t.Context())
	assert.InDelta(t, 0, *limiter.SecondTokens, 1e-9, "the slot is free again")
}

// Send-eligibility is asked once of a send that goes at once, and once more of one that waited.
func TestOnlyASendThatWaitedAsksSendEligibilityAgain(t *testing.T) {
	env, _ := waiting(t)
	checks := 0
	env.Unscoped.Suppression.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			checks++
			return next.Query(ctx, q)
		})
	}))
	send := func(key string) {
		req := named(marketing(t, env, key, fixtures.ContactAliceID), fixtures.IntegrationAcmeLimitS1ID)
		res := sendNow(t, env, fixtures.AcmeID, req)
		require.Equal(t, outboundmessages.Sent, res.Outcome)
	}

	send("wait:1")
	atOnce := checks
	send("wait:2")

	assert.Equal(t, 1, atOnce)
	assert.Equal(t, 2, checks-atOnce)
}
