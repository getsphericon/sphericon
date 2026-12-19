package telegram_test

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"strconv"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	provider "github.com/getsphericon/integrations/providers/telegram"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound/telegram"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/inboundfacts"
)

const secret = "telegram-test-secret-0123456789"

// handle posts an update to the adapter the way Telegram does, with the webhook's secret token in
// its header unless token is "".
func handle(t interface {
	Helper()
	Context() context.Context
}, token, body string) (inboundfacts.Result, error) {
	t.Helper()
	header := http.Header{}
	if token != "" {
		header.Set("X-Telegram-Bot-Api-Secret-Token", token)
	}
	return telegram.New(provider.New(nil, "")).Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Method: http.MethodPost, Header: header, Body: []byte(body)},
	}, inbound.TelegramSettings{Secret: inbound.NewSecret(secret)})
}

func at(s string) time.Time {
	v, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return v
}

func TestTelegramReportsNeitherDeliveriesNorComplaints(t *testing.T) {
	assert.Equal(t, inbound.Reporting{}, telegram.New(provider.New(nil, "")).Reporting(inbound.TelegramSettings{}))
}

func TestAPrivateMessageBecomesAnInboundMessage(t *testing.T) {
	res, err := handle(t, secret, `{"update_id":10000,"message":{"message_id":1,"date":1767225600,"chat":{"id":4242,"type":"private","first_name":"Alice"},"from":{"id":42,"is_bot":false,"first_name":"Alice"},"text":"/start abc_DEF-1"}}`)

	require.NoError(t, err)
	assert.Equal(t, []inboundfacts.InboundMessage{{
		ID: "10000", Channel: "telegram", Destination: "42", ChatID: "4242", MessageID: "1",
		Text: "/start abc_DEF-1", OccurredAt: at("2026-01-01T00:00:00Z"),
	}}, res.InboundMessages)
	assert.Empty(t, res.Notices)
	assert.Empty(t, res.ReachabilityChanges)
}

func TestAPressedButtonBecomesAnInboundMessageWithItsPayloadAndCallbackID(t *testing.T) {
	res, err := handle(t, secret, `{"update_id":10004,"callback_query":{"id":"7771","from":{"id":42,"is_bot":false},"message":{"message_id":9,"date":1767225600,"chat":{"id":4242,"type":"private"}},"chat_instance":"1","data":"unsubscribe"}}`)

	require.NoError(t, err)
	assert.Equal(t, []inboundfacts.InboundMessage{{
		ID: "10004", Channel: "telegram", Destination: "42", ChatID: "4242", MessageID: "9",
		Payload: "unsubscribe", CallbackID: "7771",
	}}, res.InboundMessages)
}

func TestBlockingAndUnblockingTheBotAreReachabilityChanges(t *testing.T) {
	blocked, err := handle(t, secret, `{"update_id":10006,"my_chat_member":{"chat":{"id":42,"type":"private"},"from":{"id":42,"is_bot":false},"date":1767225600,"old_chat_member":{"status":"member"},"new_chat_member":{"status":"kicked","until_date":0}}}`)
	require.NoError(t, err)
	unblocked, err := handle(t, secret, `{"update_id":10007,"my_chat_member":{"chat":{"id":42,"type":"private"},"from":{"id":42,"is_bot":false},"date":1767225600,"new_chat_member":{"status":"member"}}}`)
	require.NoError(t, err)
	left, err := handle(t, secret, `{"update_id":10009,"my_chat_member":{"chat":{"id":42,"type":"private"},"from":{"id":42},"date":1767225600,"new_chat_member":{"status":"left"}}}`)
	require.NoError(t, err)

	assert.Equal(t, []inboundfacts.ReachabilityChange{{ID: "10006", Destination: "42", Reason: inboundfacts.Blocked, OccurredAt: at("2026-01-01T00:00:00Z")}}, blocked.ReachabilityChanges)
	assert.Equal(t, []inboundfacts.ReachabilityChange{{ID: "10007", Destination: "42", Reachable: true, OccurredAt: at("2026-01-01T00:00:00Z")}}, unblocked.ReachabilityChanges)
	assert.Equal(t, inboundfacts.Blocked, left.ReachabilityChanges[0].Reason)
}

func TestWhatIsNotAPrivateMessageButtonOrMembershipYieldsNothing(t *testing.T) {
	for name, body := range map[string]string{
		"a message in a group":           `{"update_id":10001,"message":{"message_id":2,"date":1767225600,"chat":{"id":-100,"type":"supergroup"},"from":{"id":42},"text":"/start abc"}}`,
		"a message with no text":         `{"update_id":10002,"message":{"message_id":3,"chat":{"id":42,"type":"private"},"from":{"id":42},"sticker":{}}}`,
		"an edited message":              `{"update_id":10003,"edited_message":{"message_id":3,"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"hi"}}`,
		"a button press in a group":      `{"update_id":10005,"callback_query":{"id":"7772","from":{"id":42},"message":{"message_id":9,"chat":{"id":-100,"type":"supergroup"}},"data":"unsubscribe"}}`,
		"a membership change in a group": `{"update_id":10008,"my_chat_member":{"chat":{"id":-100,"type":"supergroup"},"from":{"id":42},"new_chat_member":{"status":"kicked"}}}`,
		"another membership status":      `{"update_id":10010,"my_chat_member":{"chat":{"id":42,"type":"private"},"from":{"id":42},"new_chat_member":{"status":"administrator"}}}`,
	} {
		t.Run(name, func(t *testing.T) {
			res, err := handle(t, secret, body)

			require.NoError(t, err)
			assert.True(t, res.Empty())
		})
	}
}

func TestAnUpdateWithoutTheSecretOrWithAnotherOneIsRefusedBeforeItIsRead(t *testing.T) {
	body := `{"update_id":10000,"message":{"message_id":1,"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/start"}}`

	_, missing := handle(t, "", body)
	_, other := handle(t, "not-the-secret", body)
	_, unreadable := handle(t, "not-the-secret", `not json`)

	require.ErrorIs(t, missing, inboundfacts.ErrUnauthentic)
	require.ErrorIs(t, other, inboundfacts.ErrUnauthentic)
	require.ErrorIs(t, unreadable, inboundfacts.ErrUnauthentic)
}

func TestAnIntegrationWithoutASecretReadsNothingAsAuthentic(t *testing.T) {
	header := http.Header{}
	header.Set("X-Telegram-Bot-Api-Secret-Token", "")

	_, err := telegram.New(provider.New(nil, "")).Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Header: header, Body: []byte(`{"update_id":1}`)},
	}, inbound.TelegramSettings{})

	assert.ErrorIs(t, err, inboundfacts.ErrUnauthentic)
}

func TestAnUpdateWithoutAnIdentityIsMalformed(t *testing.T) {
	for name, body := range map[string]string{
		"no update_id":     `{"message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/stop"}}`,
		"a null update_id": `{"update_id":null,"edited_message":{}}`,
		"a negative id":    `{"update_id":-1}`,
		"a fractional id":  `{"update_id":1.5}`,
		"a string id":      `{"update_id":"7"}`,
		"not an object":    `[]`,
		"not JSON":         `{`,
		"data after":       `{"update_id":1} {}`,
	} {
		t.Run(name, func(t *testing.T) {
			_, err := handle(t, secret, body)

			assert.ErrorIs(t, err, inboundfacts.ErrMalformed)
		})
	}
}

func TestABodyOverTheLimitIsMalformed(t *testing.T) {
	_, err := handle(t, secret, `{"update_id":1,"x":"`+string(make([]byte, inboundfacts.MaxBodyBytes))+`"}`)

	assert.ErrorIs(t, err, inboundfacts.ErrMalformed)
}

func TestTheIdentityOfAnUpdateSurvivesWithoutLoss(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		id := rapid.Int64Range(0, math.MaxInt64).Draw(t, "update_id")
		body := fmt.Sprintf(`{"update_id":%d,"message":{"chat":{"id":42,"type":"private"},"from":{"id":42},"text":"/stop"}}`, id)

		res, err := handle(t, secret, body)

		require.NoError(t, err)
		ids := lo.Map(res.InboundMessages, func(m inboundfacts.InboundMessage, _ int) string { return m.ID })
		assert.Equal(t, []string{strconv.FormatInt(id, 10)}, ids)
	})
}

func FuzzAnUpdateBecomesValidFactsOrARefusal(f *testing.F) {
	f.Add(`{"update_id":1,"message":{"message_id":1,"chat":{"id":4,"type":"private"},"from":{"id":4},"text":"x"}}`)
	f.Add(`{"update_id":2,"callback_query":{"id":"9","from":{"id":4},"message":{"message_id":1,"chat":{"id":4,"type":"private"}},"data":"d"}}`)
	f.Add(`{"update_id":3,"my_chat_member":{"chat":{"id":4,"type":"private"},"from":{"id":4},"new_chat_member":{"status":"kicked"}}}`)
	f.Fuzz(func(t *testing.T, body string) {
		res, err := handle(t, secret, body)

		require.True(t, err == nil || res.Empty(), "a refused request carries no fact")
		for i := range res.InboundMessages {
			_, err := inboundfacts.NormalizeMessage(res.InboundMessages[i])
			require.NoError(t, err)
		}
		for i := range res.ReachabilityChanges {
			_, err := inboundfacts.NormalizeReachability(res.ReachabilityChanges[i])
			require.NoError(t, err)
		}
		assert.LessOrEqual(t, len(res.InboundMessages)+len(res.ReachabilityChanges), inboundfacts.MaxFacts)
	})
}

// callbackReply is an executor whose verified callback carries the result the test sets.
type callbackReply struct {
	providerexec.CallbackExecutor

	reply *v1.VerifyCallbackResponse
}

func (c callbackReply) VerifyCallback(context.Context, *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	return c.reply, nil
}

func TestAResultOfAnotherKindIsUnreadable(t *testing.T) {
	for name, result := range map[string]*v1.VerifyCallbackResponse{
		"notices":         {Result: &v1.VerifyCallbackResponse_Notices{Notices: &v1.DeliveryNotices{Notices: []*v1.DeliveryNotice{{}}}}},
		"challenge":       {Result: &v1.VerifyCallbackResponse_Challenge{Challenge: &v1.CallbackChallenge{Body: []byte("x")}}},
		"SMS updates":     {Result: &v1.VerifyCallbackResponse_SmsUpdates{SmsUpdates: &v1.SMSUpdates{Updates: []*v1.SMSUpdate{{}}}}},
		"orders":          {Result: &v1.VerifyCallbackResponse_Orders{Orders: &v1.Orders{Orders: []*v1.Order{{}}}}},
		"WhatsApp events": {Result: &v1.VerifyCallbackResponse_Whatsapp{Whatsapp: &v1.WhatsAppEvents{Updates: []*v1.WhatsAppUpdate{{}}}}},
		"confirmation":    {Result: &v1.VerifyCallbackResponse_ConfirmationUrl{ConfirmationUrl: "https://example.com"}},
	} {
		t.Run(name, func(t *testing.T) {
			result.Outcome = v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED

			_, err := telegram.New(callbackReply{reply: result}).Handle(t.Context(), inbound.Input{
				Request: inbound.Request{Method: http.MethodPost, Body: []byte("{}")},
			}, inbound.TelegramSettings{Secret: inbound.NewSecret(secret)})

			require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
		})
	}
}

// strayAcknowledgement answers a verified callback with an acknowledgement a Telegram webhook cannot return.
type strayAcknowledgement struct{}

func (strayAcknowledgement) VerifyCallback(context.Context, *v1.VerifyCallbackRequest) (*v1.VerifyCallbackResponse, error) {
	return &v1.VerifyCallbackResponse{
		Outcome:         v1.CallbackOutcome_CALLBACK_OUTCOME_VERIFIED,
		Acknowledgement: &v1.CallbackChallenge{Body: []byte("ok"), ContentType: "text/plain"},
	}, nil
}

func TestTelegramRefusesAnAcknowledgementItCannotReturn(t *testing.T) {
	_, err := telegram.New(strayAcknowledgement{}).Handle(t.Context(), inbound.Input{
		Request: inbound.Request{Method: http.MethodPost, Header: http.Header{}, Body: []byte(`{}`)},
	}, inbound.TelegramSettings{Secret: inbound.NewSecret(secret)})

	require.ErrorIs(t, err, inboundfacts.ErrUnreadable)
}
