package external_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A template that cannot render is a 400 naming the cause; the key keeps that answer, so retrying
// it replays the same 400 instead of sending (ADR 0222).
func TestExternalEmailsSendFailedRenderKeepsItsAnswerUnderTheIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	send := func() error {
		_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateId: entityIDString(fixtures.TemplateBrokenSubjectID), Destination: "render@example.com",
		}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("render-1")})
		return err
	}

	first := testhelper.ExternalRefusal(t, send(), http.StatusBadRequest)
	assert.Contains(t, first.Detail.Value, "message content cannot be rendered")

	rec, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("render@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, outboundmessage.DeliveryStateFailed, rec.DeliveryState)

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
		TemplateId: entityIDString(fixtures.TemplateFrozenReceiptID), Destination: "held@example.com",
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
		TemplateId: entityIDString(fixtures.TemplateFrozenReceiptID), Destination: "held-key@example.com",
	}

	_, err := c.EmailsSend(ctx, input, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	kept, err := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("held-key-1")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, kept, "a Held answer frees the key")
}

// A send whose provider never answered is answered with the state it is in, `unconfirmed`: the
// message may or may not have gone out, and the app never sends it again (ADR 0245).
func TestExternalEmailsSendReturnsUnconfirmedWhenTheProviderNeverAnswered(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	env.CustomerMail.SetErr(fmt.Errorf("%w: i/o timeout", messaging.ErrAmbiguous))

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: entityIDString(fixtures.TemplateWelcomeID), Destination: "unanswered@example.com",
	}, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateUnconfirmed, res.DeliveryState)
	rec := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("unanswered@example.com")).OnlyX(ctx)
	assert.Equal(t, outboundmessage.DeliveryStateUnconfirmed, rec.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages())
}
