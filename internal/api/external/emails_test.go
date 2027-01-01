package external_test

import (
	"cmp"
	"context"
	"net/http"
	"slices"
	"testing"
	"time"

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
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// variablesTemplate is the fixture template whose subject and body take the variables name and code.
func variablesTemplate(db *ent.Unscoped) *ent.EmailTemplate {
	return db.EmailTemplate.GetX(context.Background(), fixtures.TemplateWithVariablesID)
}

func templateID(tmpl *ent.EmailTemplate) externalapi.EntityID {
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
		TemplateID:  templateID(tmpl),
		Destination: "Customer@Example.com",
		Variables: externalapi.NewOptJSONObject(
			externalapi.JSONObject{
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
		Doc:         testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[{"type":"text","text":"Your code is ","styles":{}},{"type":"variable","props":{"name":"code"}}]}]`),
	}, externalapi.TemplatesCreateParams{})
	require.NoError(t, err)

	_, err = c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID: tmpl.Response.ID, Destination: "customer@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"code": jx.Raw(`"482913"`)}),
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
		TemplateID:  templateID(tmpl),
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
		TemplateID:  templateID(tmpl),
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
		TemplateID:  templateID(tmpl),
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
		TemplateID:  templateID(otherTmpl),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	assert.Empty(t, env.CustomerMail.Messages())
}

func TestExternalEmailsSendMissingTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID:  entityIDString(999999),
		Destination: "x@example.com",
	}, externalapi.EmailsSendParams{})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

// A successful send writes a durable record (the trace), resolves the destination
// to a contact when one exists, and publishes message.sent so the
// send is segmentable like broadcast/automation sends.
func TestExternalEmailsSendRecordsTrace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	contact := env.Unscoped.Contact.GetX(ctx, fixtures.ContactAliceID)

	sentMessage, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID:  templateID(tmpl),
		Destination: fixtures.ContactAliceEmail,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	rec, err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Get(ctx, testhelper.Key(sentMessage.ID))
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Sent, rec.DeliveryState)
	assert.Equal(t, messagekind.Transactional, rec.Kind)
	assert.Equal(t, fixtures.ContactAliceEmail, rec.Destination)
	require.NotNil(t, rec.TemplateID)
	assert.Equal(t, tmpl.ID, *rec.TemplateID)
	require.NotNil(t, rec.ContactID)
	assert.Equal(t, contact.ID, *rec.ContactID, "destination resolved to the contact")

	// message.sent is published once.
	env.QueuedOne(t, systemevent.MessageSent, map[string]any{"email": fixtures.ContactAliceEmail})
}

// A repeated Idempotency-Key replays the original outcome without a second send.
func TestExternalEmailsSendIdempotentReplay(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	send := func() *externalapi.MessageResource {
		res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
			TemplateID:  templateID(tmpl),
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
// no email and no message.sent event.
func TestExternalEmailsSendSuppressedRecordsNoEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	res, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID:  templateID(tmpl),
		Destination: fixtures.SuppressionGhostBounceDestination,
	}, externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("sup-1")})
	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, res.DeliveryState)

	rec, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination(fixtures.SuppressionGhostBounceDestination)).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, deliverystate.Skipped, rec.DeliveryState)

	sent := env.QueuedMatching(t, systemevent.MessageSent, map[string]any{"email": fixtures.SuppressionGhostBounceDestination})
	assert.Empty(t, sent, "no send happened, so no message.sent")
}

// A send answers the Message it queued, and the Message reads again by its id with the status its
// delivery has reached: sent, then delivered, or bounced.
func TestExternalMessagesGetFollowsTheDeliveryOfASend(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend, apitokens.ScopeMessagesRead)
	ctx := t.Context()
	tmpl := variablesTemplate(env.Unscoped)

	sent, err := c.EmailsSend(ctx, &externalapi.SendTransactionalEmailInput{
		TemplateID: templateID(tmpl), Destination: "follow@example.com",
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)
	require.Equal(t, externalapi.MessageDeliveryStateSent, sent.DeliveryState)

	read, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: sent.ID})
	require.NoError(t, err)
	assert.Equal(t, sent.ID, read.ID)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, read.DeliveryState)
	assert.Equal(t, "follow@example.com", read.Destination.Value)
	assert.Equal(t, templateID(tmpl), read.TemplateID.Value)
	assert.False(t, read.SentAt.Null, "the provider accepted it")
	assert.True(t, read.DeliveredAt.Null)
}

// A Message the provider confirmed delivered reads delivered, and one that bounced after the delivery
// reads bounced: a bounce is final.
func TestExternalMessagesGetFollowsTheDeliveryAndTheBounce(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MailedID, apitokens.ScopeMessagesRead))
	ctx := t.Context()

	delivered, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageMailedDeliveredID)})
	require.NoError(t, err)
	bounced, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageMailedBouncedID)})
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
		TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: fixtures.SuppressionGhostBounceDestination,
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	read, err := c.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: sent.ID})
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
		TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "acme-only@example.com",
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeMessagesRead))
	_, err = globex.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: sent.ID})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	sender := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	_, err = sender.MessagesGet(ctx, externalapi.MessagesGetParams{MessageID: sent.ID})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// A Transactional send references only transactional Templates: a marketing one is refused on the
// templateId field with its reason (ADR 0255).
func TestExternalEmailsSendRefusesAMarketingTemplate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateWelcomeID), Destination: "customer@example.com",
	}, externalapi.EmailsSendParams{})
	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), testhelper.FieldPointer("templateId"))
	assert.Empty(t, env.CustomerMail.Messages(), "nothing was sent")
}

// A Contact's messages are listed whatever asked for them and however they ended, so a message the
// Contact never got says why. Fixtures: Ava was skipped by Acme's failed Broadcast.
func TestExternalMessagesListForContactSaysWhyABroadcastSkippedIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)

	page, err := c.MessagesListForContact(t.Context(), externalapi.MessagesListForContactParams{ContactID: entityIDString(fixtures.ContactAvaID)})
	require.NoError(t, err)

	skipped, found := lo.Find(page.Items, func(m externalapi.MessageResource) bool {
		return m.ID == entityIDString(fixtures.OutboundMessageSkippedBroadcastID)
	})
	require.True(t, found, "the skipped message is listed")
	assert.Equal(t, externalapi.MessageKindBroadcast, skipped.Kind)
	assert.Equal(t, entityIDString(fixtures.ContactAvaID), skipped.ContactID.Value)
	assert.Equal(t, entityIDString(fixtures.BroadcastFailedID), skipped.BroadcastID.Value)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, skipped.DeliveryState)
	assert.Equal(t, externalapi.SkippedReasonSuppressed, skipped.SkippedReason.Value)
	assert.True(t, skipped.SentAt.Null, "nothing was sent")
}

// The list is the Contact's own, newest first, and pages by number. Fixtures: Liam's messages in Acme,
// a Transactional one and Broadcasts' on two Channels among them.
func TestExternalMessagesListForContactIsNewestFirstAndPages(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)
	ctx := t.Context()
	liam := entityIDString(fixtures.ContactLiamID)

	all, err := c.MessagesListForContact(ctx, externalapi.MessagesListForContactParams{ContactID: liam})
	require.NoError(t, err)
	second, err := c.MessagesListForContact(ctx, externalapi.MessagesListForContactParams{
		ContactID: liam, Page: externalapi.NewOptInt32(2), PageSize: externalapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	ids := lo.Map(all.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
	assert.True(t, slices.IsSortedFunc(ids, func(a, b int64) int { return cmp.Compare(b, a) }), "newest first: %v", ids)
	assert.Contains(t, ids, int64(fixtures.OutboundMessageWelcomeID))
	owners := lo.Uniq(lo.Map(all.Items, func(m externalapi.MessageResource, _ int) externalapi.EntityID { return m.ContactID.Value }))
	assert.Equal(t, []externalapi.EntityID{liam}, owners, "only the Contact's messages")
	onSecondPage := lo.Map(second.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, ids[1:2], onSecondPage)
	assert.Equal(t, all.TotalItems, second.TotalPages)
}

// An SMS the provider reported undelivered does not read as sent. Fixtures: Gotham's undelivered SMS.
func TestExternalMessagesReadAnUndeliveredSMS(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeMessagesRead))

	read, err := c.MessagesGet(t.Context(), externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageGothamUndeliveredID)})
	require.NoError(t, err)

	assert.Equal(t, externalapi.MessageDeliveryStateUndelivered, read.DeliveryState)
	assert.Equal(t, "30005", read.UndeliveredCode.Value)
	assert.False(t, read.UndeliveredAt.Null)
}

// A message whose tracking was withdrawn reads as untracked, so its missing open says nothing.
func TestExternalMessagesReadAWithdrawnMessageAsUntracked(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)

	read, err := c.MessagesGet(t.Context(), externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageTrackingWithdrawnID)})
	require.NoError(t, err)

	assert.False(t, read.Tracked)
	assert.True(t, read.OpenedAt.Null)
}

// A message of a Broadcast reads by its id as a Transactional one does.
func TestExternalMessagesGetReadsABroadcastsMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)

	read, err := c.MessagesGet(t.Context(), externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageSkippedBroadcastID)})
	require.NoError(t, err)

	assert.Equal(t, entityIDString(fixtures.BroadcastFailedID), read.BroadcastID.Value)
}

// A Contact of another Workspace has no messages to list, and the scope is the messages' own.
func TestExternalMessagesListForContactRefusesAnotherWorkspaceAndAnotherScope(t *testing.T) {
	env := testhelper.Setup(t)
	params := externalapi.MessagesListForContactParams{ContactID: entityIDString(fixtures.ContactAvaID)}

	globex := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeMessagesRead))
	_, err := globex.MessagesListForContact(t.Context(), params)
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	contacts := env.ExternalScoped(t, apitokens.ScopeContactsRead)
	_, err = contacts.MessagesListForContact(t.Context(), params)
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// messagesBy is the ids of Gotham's messages the filter keeps, newest first.
func messagesBy(t *testing.T, c *externalapi.Client, filter externalapi.MessagesListParams) []int64 {
	t.Helper()
	filter.PageSize = externalapi.NewOptInt32(100)
	page, err := c.MessagesList(t.Context(), filter)
	require.NoError(t, err)
	return lo.Map(page.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
}

// The Workspace's messages of every kind are one list, newest first, and each filter narrows it.
// Fixtures: Gotham's Broadcast to a mix of providers, the messages of its Automation, and its
// Transactional ones of April, one of them undelivered.
func TestExternalMessagesListIsEveryKindNarrowedByItsFilters(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeMessagesRead))
	at := func(day int) externalapi.OptTimestamp {
		return externalapi.NewOptTimestamp(externalapi.Timestamp(time.Date(2026, 4, day, 0, 0, 0, 0, time.UTC)))
	}
	mix := externalapi.NewOptEntityID(entityIDString(fixtures.BroadcastGothamProviderMixID))

	all := messagesBy(t, c, externalapi.MessagesListParams{})
	ofBroadcast := messagesBy(t, c, externalapi.MessagesListParams{BroadcastID: mix})
	bounced := messagesBy(t, c, externalapi.MessagesListParams{BroadcastID: mix, DeliveryState: externalapi.NewOptMessageDeliveryState(externalapi.MessageDeliveryStateBounced)})
	ofAutomation := messagesBy(t, c, externalapi.MessagesListParams{AutomationID: externalapi.NewOptEntityID(entityIDString(fixtures.AutomationGothamResultsID))})
	automated := messagesBy(t, c, externalapi.MessagesListParams{Kind: externalapi.NewOptMessageKind(externalapi.MessageKindAutomation)})
	undelivered := messagesBy(t, c, externalapi.MessagesListParams{CreatedAfter: at(15), CreatedBefore: at(16), DeliveryState: externalapi.NewOptMessageDeliveryState(externalapi.MessageDeliveryStateUndelivered)})
	beforeIt := messagesBy(t, c, externalapi.MessagesListParams{CreatedAfter: at(12), CreatedBefore: at(15)})

	assert.True(t, slices.IsSortedFunc(all, func(a, b int64) int { return cmp.Compare(b, a) }), "newest first: %v", all)
	assert.Subset(t, all, slices.Concat(ofBroadcast, ofAutomation, undelivered))
	assert.NotContains(t, all, int64(fixtures.OutboundMessageWelcomeID), "a message of another Workspace")
	assert.Equal(t, []int64{fixtures.OutboundMessageGothamNotLookedUpID, fixtures.OutboundMessageGothamYahooComplainedID, fixtures.OutboundMessageGothamGoogleBouncedID, fixtures.OutboundMessageGothamGoogleClickedID}, ofBroadcast)
	assert.Equal(t, []int64{fixtures.OutboundMessageGothamGoogleBouncedID}, bounced)
	assert.Contains(t, ofAutomation, int64(fixtures.OutboundMessageGothamAutomatedID))
	assert.Equal(t, automated, ofAutomation, "its one Automation sent every automated message")
	assert.Equal(t, []int64{fixtures.OutboundMessageGothamUndeliveredID}, undelivered)
	assert.Contains(t, beforeIt, int64(fixtures.OutboundMessageGothamMorningBeforeID))
	assert.NotContains(t, beforeIt, int64(fixtures.OutboundMessageGothamUndeliveredID))
}

func TestExternalMessagesListRefusesAnotherScope(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.ExternalScoped(t, apitokens.ScopeContactsRead).MessagesList(t.Context(), externalapi.MessagesListParams{})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// The reply address, the copies and the files of the request reach the provider.
func TestExternalEmailsSendWithCopiesAndAttachments(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "customer@example.com",
		ReplyTo: externalapi.NewOptEmailAddress("support@example.com"),
		Cc:      []externalapi.EmailAddress{"books@example.com"}, Bcc: []externalapi.EmailAddress{"audit@example.com"},
		Attachments: []externalapi.EmailAttachmentInput{{Filename: "receipt.pdf", ContentType: externalapi.NewOptString("application/pdf"), Content: []byte("%PDF-1.7")}},
	}, externalapi.EmailsSendParams{})
	require.NoError(t, err)

	sent := env.CustomerMail.Messages()
	require.Equal(t, []string{"customer@example.com"}, testhelper.MailRecipients(sent))
	assert.Equal(t, "support@example.com", sent[0].ReplyTo)
	assert.Equal(t, []string{"books@example.com"}, sent[0].Cc)
	assert.Equal(t, []string{"audit@example.com"}, sent[0].Bcc)
	assert.Equal(t, []messaging.Attachment{{Filename: "receipt.pdf", ContentType: "application/pdf", Content: []byte("%PDF-1.7")}}, sent[0].Attachments)
}
