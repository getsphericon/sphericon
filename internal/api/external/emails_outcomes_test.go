package external_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// A template that cannot render is a 400 naming the cause; the key keeps that answer, so retrying
// it replays the same 400 instead of sending (ADR 0222).
func TestExternalEmailsSendFailedRenderKeepsItsAnswerUnderTheIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	send := func() error {
		_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateID: entityIDString(fixtures.TemplateBrokenSubjectID), Destination: "render@example.com",
		}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("render-1")})
		return err
	}

	first := testhelper.ExternalRefusal(t, send(), http.StatusBadRequest)
	assert.Contains(t, first.Detail.Value, "message content cannot be rendered")

	rec, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("render@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Failed, rec.DeliveryState)

	replayed := testhelper.ExternalRefusal(t, send(), http.StatusBadRequest, "the key replays the first answer")
	assert.Equal(t, first.Detail, replayed.Detail)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A suspended workspace sends nothing: the hold is a 400 with the hold's wording
// and records no message, so the request can succeed once the freeze is lifted.
func TestExternalEmailsSendIsHeldWhileTheWorkspaceIsSuspended(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.FrozenID, apitokens.ScopeEmailsSend))

	_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateFrozenReceiptID), Destination: "held@example.com",
	}, externalapi.EmailsSendParams{})
	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
	assert.Empty(t, env.CustomerMail.Messages())
	recorded, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination("held@example.com")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, recorded, "a hold records nothing")
}

// A Hold is reversible: its answer is not kept under the key, so a retry sends once the Hold lifts (ADR 0245).
func TestAHeldSendsAnswerIsNotKeptUnderItsIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.FrozenID, apitokens.ScopeEmailsSend))
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("held-key-1")}
	input := &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateFrozenReceiptID), Destination: "held-key@example.com",
	}

	_, err := c.EmailsSend(ctx, input, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	kept, err := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("held-key-1")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, kept, "a Held answer frees the key")
}

// A retry after an answer lost following the send finds the message the first attempt made (ADR
// 0245): the same Message id, one provider call in all, and a message keyed by the key row's id, with
// no value of the client's in it.
func TestARetryAfterALostAnswerReturnsTheSameMessageWithOneProviderCall(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2027, 3, 1, 12, 0, 0, 0, time.UTC))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("lost-secret-key")}
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "lost@example.com"}
	// The answer is lost: the key's completion fails after the send.
	var losing atomic.Bool
	losing.Store(true)
	env.Unscoped.IdempotencyKey.Use(func(next ent.Mutator) ent.Mutator {
		return hook.IdempotencyKeyFunc(func(ctx context.Context, m *ent.IdempotencyKeyMutation) (ent.Value, error) {
			if _, completing := m.CompletedAt(); completing && losing.Load() {
				return nil, errors.New("the database went away")
			}
			return next.Mutate(ctx, m)
		})
	})

	first, err := c.EmailsSend(ctx, input, params)
	require.NoError(t, err)
	losing.Store(false)
	clock.Advance(idempotencykeys.Lease + time.Second)
	retry, err := c.EmailsSend(ctx, input, params)

	require.NoError(t, err)
	assert.Equal(t, first.ID, retry.ID, "the retry finds the message the first attempt made")
	assert.Equal(t, externalapi.MessageDeliveryStateSent, retry.DeliveryState)
	assert.Equal(t, []string{"lost@example.com"}, sentTo(env), "one provider call in all")
	row, err := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("lost-secret-key")).Only(ctx)
	require.NoError(t, err, "one row holds the key through the takeover")
	assert.Equal(t, 2, row.Generation, "the takeover raised the generation of the same row")
	msg := env.Unscoped.OutboundMessage.GetX(ctx, testhelper.Key(first.ID))
	assert.Equal(t, fmt.Sprintf("transactional:%d", row.ID), msg.IdempotencyKey)
	assert.NotContains(t, msg.IdempotencyKey, "lost-secret-key", "no value of the client's key is kept in the message")
}

// A retry that arrives while the first attempt still holds its key is answered 409 and sends nothing.
func TestARetryWhileTheFirstSendHoldsTheKeyAnswers409(t *testing.T) {
	env := testhelper.Setup(t)
	bearer := env.ScopedBearer(t, apitokens.ScopeEmailsSend)
	body := testhelper.JSONOf(t, &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "busy@example.com"})
	keys := testhelper.Module[*idempotencykeys.Module](env)
	tokenID, err := env.Unscoped.APIToken.Query().Where(apitoken.Prefix(credentials.APIToken.Parse(bearer).Prefix)).OnlyID(t.Context())
	require.NoError(t, err)
	address := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/emails", strings.NewReader(body))
	held := idempotencykeys.Request{TokenID: tokenID, Key: "busy-send", Hash: external.RequestHash(externalapi.EmailsSendOperation, address, []byte(body))}

	var repeat *httptest.ResponseRecorder
	// test writes: the Run holds the key while the retry arrives, which the test asserts
	_, err = keys.Run(t.Context(), env.DB.Scoped(fixtures.AcmeID), held, func(ctx context.Context) (idempotencykeys.Answer, bool) {
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/api/emails", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", "busy-send")
		repeat = env.Serve(req)
		return idempotencykeys.Answer{}, false
	})

	require.NoError(t, err)
	assert.Equal(t, http.StatusConflict, repeat.Code)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A request without a key sends each time.
func TestAnEmailsSendWithoutAKeySendsEachTime(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "twice@example.com"}

	first, err := c.EmailsSend(t.Context(), input, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	second, err := c.EmailsSend(t.Context(), input, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	assert.NotEqual(t, first.ID, second.ID)
	assert.Equal(t, []string{"twice@example.com", "twice@example.com"}, sentTo(env))
}

// A provider that did not take the message and named no cause of its own (a relay's 4xx, a dropped
// connection) is a 503 the client may retry, never a 500: nothing was sent, a Transactional send
// never defers (ADR 0023), and the key is freed, so the retry under it sends once (ADR 0245).
func TestAProviderThatDidNotTakeTheSendIsA503TheKeyRetries(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("relay-4xx-1")}
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "relay@example.com"}

	env.CustomerMail.SetErr(errors.New("smtp: relay transaction failed"))
	_, err := c.EmailsSend(ctx, input, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusServiceUnavailable)
	assert.NotContains(t, refused.Detail.Value, "relay", "the provider's words stay in the log")
	env.CustomerMail.SetErr(nil)
	retried, err := c.EmailsSend(ctx, input, params)
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, retried.DeliveryState)
	assert.Equal(t, []string{"relay@example.com"}, sentTo(env))
}

// sentTo is the recipient of each message the provider was called with.
func sentTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
}

// A send whose provider never answered is answered with the state it is in, `unconfirmed`: the
// message may or may not have gone out, and the app never sends it again (ADR 0245).
func TestExternalEmailsSendReturnsUnconfirmedWhenTheProviderNeverAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	env.CustomerMail.SetErr(fmt.Errorf("%w: i/o timeout", messaging.ErrAmbiguous))

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateWithLinkID), Destination: "unanswered@example.com",
	}, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, res.DeliveryState)
	rec := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("unanswered@example.com")).OnlyX(ctx)
	assert.Equal(t, deliverystate.Unconfirmed, rec.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A retry of a send the provider never answered, under the same Idempotency-Key, is answered as the
// first was and calls the provider no second time: it may have gone out already (ADR 0245).
func TestExternalEmailsSendRetryOfAnUnconfirmedSendMakesNoSecondProviderCall(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	env.CustomerMail.SetErr(fmt.Errorf("%w: i/o timeout", messaging.ErrAmbiguous))
	input := &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateWithLinkID), Destination: "retried@example.com",
	}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("unanswered-1")}

	first, err := c.EmailsSend(ctx, input, params)
	require.NoError(t, err)
	require.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, first.DeliveryState)

	// The provider would take a second call now: a retry that reached it would be sent.
	env.CustomerMail.SetErr(nil)
	retry, err := c.EmailsSend(ctx, input, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, retry.DeliveryState)
	assert.Equal(t, first.ID, retry.ID)
	assert.Empty(t, env.CustomerMail.Messages(), "the retry reached no provider")
	// Only: the retry recorded no second message.
	rec, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("retried@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Unconfirmed, rec.DeliveryState)
}

// A Transactional send is no marketing: it goes out from a Workspace that has not stated its Consent statement.
func TestExternalEmailsSendGoesOutWithoutTheConsentStatement(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.UnstatedID, apitokens.ScopeEmailsSend))

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateUnstatedReceiptID), Destination: "receipt@example.com",
	}, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	recipients := testhelper.MailRecipients(env.CustomerMail.Messages())
	assert.Equal(t, []string{"receipt@example.com"}, recipients)
}
