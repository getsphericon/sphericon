package external_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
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

// A template that cannot render is a 400 naming the cause, and the key keeps that answer, so a retry
// replays it instead of sending (ADR 0222; the replay is every keyed write's, idempotency_test.go).
func TestExternalEmailsSendFailedRenderKeepsItsAnswerUnderTheIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	input := &externalapi.SendTransactionalEmailInput{TemplateID: entityIDString(fixtures.TemplateBrokenSubjectID), Destination: "render@example.com"}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("render-1")}

	_, err := c.EmailsSend(t.Context(), input, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Value, "message content cannot be rendered")
	rec := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("render@example.com")).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Failed, rec.DeliveryState)
	kept := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("render-1")).OnlyX(t.Context())
	assert.Equal(t, new(http.StatusBadRequest), kept.ResponseStatus)
	var answered externalapi.ProblemDetails
	require.NoError(t, answered.UnmarshalJSON(kept.ResponseBody))
	assert.Equal(t, refused.Detail, answered.Detail)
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

// A keyed send keys its message by the key's row, with no value of the client's in it (ADR 0245): a
// retry that takes the row over (idempotencykeys_test.go) is the same send to the message layer, which
// sends one key once (outboundmessages_test.go).
func TestAKeyedSendKeysItsMessageByTheKeysRow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "lost@example.com"}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("lost-secret-key")}

	res, err := c.EmailsSend(t.Context(), input, params)

	require.NoError(t, err)
	row := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("lost-secret-key")).OnlyX(t.Context())
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), testhelper.Key(res.ID))
	assert.Equal(t, fmt.Sprintf("transactional:%d", row.ID), msg.IdempotencyKey)
	assert.NotContains(t, msg.IdempotencyKey, "lost-secret-key")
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
	_, err = keys.Run(t.Context(), scoped.New(env.DB, fixtures.AcmeID), held, func(ctx context.Context) (idempotencykeys.Answer, bool) {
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

// A request without a key keeps nothing to replay: an address that was sent to is sent to again.
func TestAnEmailsSendWithoutAKeyKeepsNothingToReplay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: fixtures.ContactLiamEmail}
	keysBefore := env.Unscoped.IdempotencyKey.Query().IDsX(t.Context())
	liam := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination(fixtures.ContactLiamEmail))
	before := liam.Clone().IDsX(t.Context())

	res, err := c.EmailsSend(t.Context(), input, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	after := liam.Clone().IDsX(t.Context())
	assert.ElementsMatch(t, append(before, testhelper.Key(res.ID)), after)
	keysAfter := env.Unscoped.IdempotencyKey.Query().IDsX(t.Context())
	assert.ElementsMatch(t, keysBefore, keysAfter)
	assert.Equal(t, []string{fixtures.ContactLiamEmail}, sentTo(env))
}

// A provider that did not take the message and named no cause of its own (a relay's 4xx, a dropped
// connection) is a 503 the client may retry, never a 500: nothing was sent, a Transactional send
// never defers (ADR 0023), and the key is freed, so the retry under it is a first send (ADR 0245).
func TestAProviderThatDidNotTakeTheSendIsA503ThatFreesItsKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	env.CustomerMail.SetErr(errors.New("smtp: relay transaction failed"))
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "relay@example.com"}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("relay-4xx-1")}

	_, err := c.EmailsSend(t.Context(), input, params)

	refused := testhelper.ExternalRefusal(t, err, http.StatusServiceUnavailable)
	assert.NotContains(t, refused.Detail.Value, "relay", "the provider's words stay in the log")
	kept := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("relay-4xx-1")).IDsX(t.Context())
	assert.Empty(t, kept)
	assert.Empty(t, env.CustomerMail.Messages())
}

// sentTo is the recipient of each message the provider was called with.
func sentTo(env *testhelper.TestEnv) []string {
	return lo.Map(env.CustomerMail.Messages(), func(m messaging.EmailMessage, _ int) string { return m.To })
}

// A send whose provider never answered is answered with the state it is in, `unconfirmed`: the
// message may or may not have gone out, and the app never sends it again (ADR 0245). The key keeps
// that answer, so a retry under it reaches no provider.
func TestExternalEmailsSendReturnsUnconfirmedWhenTheProviderNeverAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	env.CustomerMail.SetErr(fmt.Errorf("%w: i/o timeout", messaging.ErrAmbiguous))
	input := &externalapi.SendTransactionalEmailInput{TemplateID: entityIDString(fixtures.TemplateWithLinkID), Destination: "unanswered@example.com"}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("unanswered-1")}

	res, err := c.EmailsSend(t.Context(), input, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, res.DeliveryState)
	rec := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("unanswered@example.com")).OnlyX(t.Context())
	assert.Equal(t, deliverystate.Unconfirmed, rec.DeliveryState)
	row := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("unanswered-1")).OnlyX(t.Context())
	var kept externalapi.MessageResource
	require.NoError(t, kept.UnmarshalJSON(row.ResponseBody))
	assert.Equal(t, res.ID, kept.ID)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, kept.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages())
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
