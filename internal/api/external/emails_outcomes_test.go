package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	tmpl := variablesTemplate(env.Unscoped)
	env.SuspendWorkspace(ctx, fixtures.AcmeID, time.Now())

	_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: templateID(tmpl), Destination: "held@example.com",
	}, externalapi.EmailsSendParams{})
	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
	assert.Empty(t, env.CustomerMail.Messages())
	recorded, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination("held@example.com")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, recorded, "a hold records nothing")
}
