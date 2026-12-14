package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// variablesTemplate is the fixture template whose subject and body take the variables name and code.
func variablesTemplate(db *ent.Unscoped) *ent.EmailTemplate {
	return db.EmailTemplate.GetX(context.Background(), fixtures.TemplateWithVariablesID)
}

func templateID(tmpl *ent.EmailTemplate) externalapi.EntityId {
	return entityIDString(tmpl.ID)
}

// A transactional send renders the referenced template with per-call variables
// and is accepted by the (capturing) provider.
func TestExternalEmailsSend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: "Customer@Example.com",
		Variables: externalapi.NewOptJsonObject(
			externalapi.JsonObject{
				"name": jx.Raw(`"Ada"`),
				"code": jx.Raw(`123456`),
			}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, res.DeliveryState)
	assert.Equal(t, "customer@example.com", res.Destination.Value, "destination normalized")
	assert.NotEmpty(t, res.ID, "the durable send record id is returned")

	// The capturing provider received the rendered message — template content is
	// referenced and rendered at send time, variables merged, no raw braces.
	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{"customer@example.com"}, recipients)
	assert.Equal(t, "Hello Ada", msgs[0].Subject)
	assert.Contains(t, msgs[0].HTML, "Ada")
	assert.Contains(t, msgs[0].HTML, "123456")
	assert.NotContains(t, msgs[0].HTML, "{{")
}

// A Transactional send of a Template written in Email blocks delivers its rendered body (ADR 0218):
// the preview text is the body's preheader, which the text part of the send leaves out.
func TestExternalEmailsSendATemplateWrittenInEmailBlocks(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesWrite, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl, err := c.TemplatesCreate(ctx, &externalapi.CreateTemplateInput{
		Purpose: externalapi.TemplatePurposeTransactional,
		Name:    "Code", Subject: externalapi.NewOptString("Your code"),
		PreviewText: externalapi.NewOptPreviewText("Valid for ten minutes"),
		Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[`+
			`{"type":"text","text":"Your code is ","styles":{}},{"type":"variable","props":{"name":"code"}}]}]`),
	}, externalapi.TemplatesCreateParams{})
	require.NoError(t, err)

	_, err = c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: tmpl.Response.ID, Destination: "customer@example.com",
		Variables: externalapi.NewOptJsonObject(externalapi.JsonObject{"code": jx.Raw(`"482913"`)}),
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	msgs := env.CustomerMail.Messages()
	sent := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.Subject })
	require.Equal(t, []string{"Your code"}, sent)
	assert.Contains(t, msgs[0].HTML, "Your code is 482913")
	assert.Contains(t, msgs[0].HTML, "Valid for ten minutes", "the preview text is the preheader")
	assert.Contains(t, msgs[0].Text, "Your code is 482913")
	assert.NotContains(t, msgs[0].Text, "Valid for ten minutes", "the text part leaves the preheader out")
}

// The verified-domain send gate (ADR 0010 slice 3): when the send path rejects an
// unverified From domain, the transactional API returns 400 (a client-correctable
// condition) rather than a 500. It is a reversible hold (ADR 0015), not a failed
// send: nothing is recorded, so the same request can succeed once the domain is back.
func TestExternalEmailsSendRejectsUnverifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	env.CustomerMail.SetErr(messaging.ErrUnverifiedSendingDomain)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: "customer@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "want 400 refused")

	recorded, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.DestinationEQ("customer@example.com")).IDs(ctx)
	require.NoError(t, err)
	assert.Empty(t, recorded, "a hold records no message")
}

// A suppressed destination is skipped (Suppression is the hard floor on every
// surface) and reported as status "suppressed" — not an error.
func TestExternalEmailsSendSuppressed(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: fixtures.SuppressionGhostBounceDestination,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, res.DeliveryState)
	assert.Empty(t, env.CustomerMail.Messages(), "suppressed destination is not sent to")
}

// Transactional skips Unsubscribe: an "everything" opt-out does NOT block a
// transactional send (you cannot unsubscribe from your own password reset).
func TestExternalEmailsSendIgnoresUnsubscribe(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: fixtures.UnsubscribeEverythingNoContactDestination,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, res.DeliveryState)
	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{fixtures.UnsubscribeEverythingNoContactDestination}, recipients)
}

// Multi-tenant isolation: a token cannot send with another workspace's template.
func TestExternalEmailsSendCrossWorkspaceTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	otherTmpl := env.Unscoped.EmailTemplate.GetX(ctx, fixtures.TemplateGlobexID)

	// Token belongs to workspace 1; referencing ws2's template id must 404.
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(otherTmpl),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestExternalEmailsSendMissingTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId:  entityIDString(999999),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// emails:send is required.
func TestExternalEmailsSendScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	tmpl := variablesTemplate(env.Unscoped)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// A successful send writes a durable record (the trace), resolves the destination
// to a contact when one exists, and publishes email.sent so the
// send is segmentable like broadcast/automation sends.
func TestExternalEmailsSendRecordsTrace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	contact := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	sentMessage, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: fixtures.ContactAliceEmail,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	rec, err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Get(ctx, testhelper.Key(sentMessage.ID))
	require.NoError(t, err)
	assert.Equal(t, outboundmessage.DeliveryStateSent, rec.DeliveryState)
	assert.Equal(t, outboundmessage.KindTransactional, rec.Kind)
	assert.Equal(t, fixtures.ContactAliceEmail, rec.Destination)
	require.NotNil(t, rec.TemplateID)
	assert.Equal(t, tmpl.ID, *rec.TemplateID)
	require.NotNil(t, rec.ContactID)
	assert.Equal(t, contact.ID, *rec.ContactID, "destination resolved to the contact")

	// email.sent is published once.
	env.QueuedOne(t, systemevent.EmailSent, map[string]any{"email": fixtures.ContactAliceEmail})
}

// A repeated Idempotency-Key replays the original outcome without a second send.
func TestExternalEmailsSendIdempotentReplay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	send := func() *externalapi.MessageResource {
		res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateId:  templateID(tmpl),
			Destination: "once@example.com",
		}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("key-1")})
		require.NoError(t, err)
		return res
	}

	first := send()
	second := send()

	assert.Equal(t, first.ID, second.ID, "same key replays the same record")
	assert.Equal(t, externalapi.MessageDeliveryStateSent, second.DeliveryState)
	msgs := env.CustomerMail.Messages()
	recipients := lo.Map(msgs, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.Equal(t, []string{"once@example.com"}, recipients, "the email is sent exactly once")

	recorded, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("once@example.com")).IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{testhelper.Key(first.ID)}, recorded, "one record for the key")
}

// A suppressed send still records a row and honors the idempotency key, but emits
// no email and no email.sent event.
func TestExternalEmailsSendSuppressedRecordsNoEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: fixtures.SuppressionGhostBounceDestination,
	}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("sup-1")})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, res.DeliveryState)

	rec, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination(fixtures.SuppressionGhostBounceDestination)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, rec.DeliveryState)

	sent := env.QueuedMatching(t, systemevent.EmailSent, map[string]any{"email": fixtures.SuppressionGhostBounceDestination})
	assert.Empty(t, sent, "no send happened, so no email.sent")
}

// A send answers the Message it queued, and the Message reads again by its id with the status its
// delivery has reached: sent, then delivered, or bounced.
func TestExternalMessagesGetFollowsTheDeliveryOfASend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	sent, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: templateID(tmpl), Destination: "follow@example.com",
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	require.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)

	read, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{ID: sent.ID})
	require.NoError(t, err)
	assert.Equal(t, sent.ID, read.ID)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, read.DeliveryState)
	assert.Equal(t, "follow@example.com", read.Destination.Value)
	assert.Equal(t, templateID(tmpl), read.TemplateId.Value)
	assert.False(t, read.SentAt.Null, "the provider accepted it")
	assert.True(t, read.DeliveredAt.Null)
}

// A Message the provider confirmed delivered reads delivered, and one that bounced after the delivery
// reads bounced: a bounce is final.
func TestExternalMessagesGetFollowsTheDeliveryAndTheBounce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MailedID, apitokens.ScopeMessagesRead))
	ctx := t.Context()

	delivered, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{ID: entityIDString(fixtures.OutboundMessageMailedDeliveredID)})
	require.NoError(t, err)
	bounced, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{ID: entityIDString(fixtures.OutboundMessageMailedBouncedID)})
	require.NoError(t, err)

	assert.Equal(t, externalapi.MessageDeliveryStateDelivered, delivered.DeliveryState, "its status moved with the delivery")
	assert.False(t, delivered.DeliveredAt.Null)
	assert.Equal(t, externalapi.MessageDeliveryStateBounced, bounced.DeliveryState, "a bounce is final")
}

// A suppressed destination answers a skipped Message with the reason.
func TestExternalMessagesGetReadsASkippedSendWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	ctx := t.Context()

	sent, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: templateID(variablesTemplate(env.Unscoped)), Destination: fixtures.SuppressionGhostBounceDestination,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	read, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{ID: sent.ID})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, read.DeliveryState)
	assert.Equal(t, externalapi.SkippedReasonSuppressed, read.SkippedReason.Value)
}

// A Message of another Workspace is not found, and the scope is the read's own.
func TestExternalMessagesGetOfAnotherWorkspaceIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	sent, err := acme.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateId: templateID(variablesTemplate(env.Unscoped)), Destination: "acme-only@example.com",
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeMessagesRead))
	_, err = globex.MessagesGet(ctx, externalapi.MessagesGetParams{ID: sent.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	sender := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = sender.MessagesGet(ctx, externalapi.MessagesGetParams{ID: sent.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// A Transactional send naming a deleted Template is refused as a missing one is (ADR 0246).
func TestExternalEmailsSendDeletedTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeTemplatesWrite)
	tmpl := variablesTemplate(env.Unscoped)
	require.NoError(t, c.TemplatesDelete(t.Context(), externalapi.TemplatesDeleteParams{ID: templateID(tmpl)}))

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId:  templateID(tmpl),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
}

// A Transactional send references only transactional Templates: a marketing one is refused on the
// templateId field with its reason (ADR 0255).
func TestExternalEmailsSendRefusesAMarketingTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: entityIDString(fixtures.TemplateWelcomeID), Destination: "customer@example.com",
	}, externalapi.EmailsSendParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), testhelper.FieldPointer("templateId"))
	assert.Empty(t, env.CustomerMail.Messages(), "nothing was sent")
}
