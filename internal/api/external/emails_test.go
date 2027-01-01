package external_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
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
func variablesTemplate(db *scoped.Unscoped) *ent.EmailTemplate {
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
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.RebuyID, apitokens.ScopeEmailsSend))
	input := &externalapi.SendTransactionalEmailInput{
		TemplateID: entityIDString(fixtures.TemplateRebuyBlocksCodeID), Destination: "customer@example.com",
		Variables: externalapi.NewOptJSONObject(externalapi.JSONObject{"code": jx.Raw(`"482913"`)}),
	}

	_, err := c.EmailsSend(t.Context(), input, externalapi.EmailsSendParams{})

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
	assert.Equal(t, externalapi.SkippedReasonSuppressed, res.SkippedReason.Value)
	stored := env.Unscoped.OutboundMessage.GetX(ctx, testhelper.Key(res.ID))
	assert.Equal(t, deliverystate.Skipped, stored.DeliveryState)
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

	rec, err := scoped.New(env.DB, fixtures.AcmeID).OutboundMessage().Get(ctx, testhelper.Key(sentMessage.ID))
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

// A send under an Idempotency-Key keeps its answer, which a repeat of the request replays without a
// second send (idempotency_test.go).
func TestExternalEmailsSendKeepsItsAnswerUnderTheIdempotencyKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)
	input := &externalapi.SendTransactionalEmailInput{TemplateID: templateID(variablesTemplate(env.Unscoped)), Destination: "once@example.com"}
	params := externalapi.EmailsSendParams{IdempotencyKey: externalapi.NewOptString("key-1")}

	res, err := c.EmailsSend(t.Context(), input, params)

	require.NoError(t, err)
	row := env.Unscoped.IdempotencyKey.Query().Where(idempotencykey.Key("key-1")).OnlyX(t.Context())
	assert.Equal(t, new(http.StatusAccepted), row.ResponseStatus)
	var kept externalapi.MessageResource
	require.NoError(t, kept.UnmarshalJSON(row.ResponseBody))
	assert.Equal(t, res.ID, kept.ID)
	recorded := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.Destination("once@example.com")).IDsX(t.Context())
	assert.Equal(t, []int64{testhelper.Key(res.ID)}, recorded)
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

// A sent Message reads by its id with the status its delivery has reached.
func TestExternalMessagesGetReadsASentMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)
	params := externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageWelcomeID)}

	read, err := c.MessagesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, params.MessageID, read.ID)
	assert.Equal(t, externalapi.MessageDeliveryStateSent, read.DeliveryState)
	assert.Equal(t, "liam.python@codebasics.dev", read.Destination.Value)
	assert.Equal(t, entityIDString(fixtures.TemplateWelcomeID), read.TemplateID.Value)
	assert.False(t, read.SentAt.Null, "the provider accepted it")
	assert.True(t, read.DeliveredAt.Null)
}

// A Message the provider confirmed delivered reads delivered.
func TestExternalMessagesGetReadsADeliveredMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MailedID, apitokens.ScopeMessagesRead))
	params := externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageMailedDeliveredID)}

	delivered, err := c.MessagesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateDelivered, delivered.DeliveryState, "its status moved with the delivery")
	assert.False(t, delivered.DeliveredAt.Null)
}

// A bounce after the delivery is final.
func TestExternalMessagesGetReadsABouncedMessage(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.MailedID, apitokens.ScopeMessagesRead))
	params := externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageMailedBouncedID)}

	bounced, err := c.MessagesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateBounced, bounced.DeliveryState, "a bounce is final")
}

// A skipped Message reads with the reason, and the Broadcast that asked for it.
func TestExternalMessagesGetReadsASkippedMessageWithItsReason(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)
	params := externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageSkippedBroadcastID)}

	read, err := c.MessagesGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.MessageDeliveryStateSkipped, read.DeliveryState)
	assert.Equal(t, externalapi.SkippedReasonSuppressed, read.SkippedReason.Value)
	assert.Equal(t, entityIDString(fixtures.BroadcastFailedID), read.BroadcastID.Value)
}

// A Message of another Workspace is not found, and the scope is the read's own.
func TestExternalMessagesGetRefusesAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeMessagesRead))

	_, err := c.MessagesGet(t.Context(), externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageWelcomeID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalMessagesGetRefusesAnotherScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeEmailsSend)

	_, err := c.MessagesGet(t.Context(), externalapi.MessagesGetParams{MessageID: entityIDString(fixtures.OutboundMessageWelcomeID)})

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

// liamMessages is the ids of Liam's messages in Acme, newest first: a Transactional one and Broadcasts'
// on two Channels among them.
func liamMessages(t *testing.T, env *testhelper.TestEnv) []int64 {
	t.Helper()
	ids, err := env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.WorkspaceID(fixtures.AcmeID), outboundmessage.ContactID(fixtures.ContactLiamID)).
		Order(ent.Desc(outboundmessage.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The list is the Contact's own, newest first.
func TestExternalMessagesListForContactIsNewestFirst(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)
	want := liamMessages(t, env)

	all, err := c.MessagesListForContact(t.Context(), externalapi.MessagesListForContactParams{ContactID: entityIDString(fixtures.ContactLiamID)})

	require.NoError(t, err)
	ids := lo.Map(all.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, want, ids)
	assert.Contains(t, ids, int64(fixtures.OutboundMessageWelcomeID))
}

func TestExternalMessagesListForContactPages(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeMessagesRead)
	params := externalapi.MessagesListForContactParams{
		ContactID: entityIDString(fixtures.ContactLiamID), Page: externalapi.NewOptInt32(2), PageSize: externalapi.NewOptInt32(1),
	}
	want := liamMessages(t, env)

	second, err := c.MessagesListForContact(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(second.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
	assert.Equal(t, want[1:2], ids)
	assert.Equal(t, int32(7), second.TotalPages, "Liam has seven messages, one a page")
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
func TestExternalMessagesListForContactRefusesAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GlobexID, apitokens.ScopeMessagesRead))

	_, err := c.MessagesListForContact(t.Context(), externalapi.MessagesListForContactParams{ContactID: entityIDString(fixtures.ContactAvaID)})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExternalMessagesListForContactRefusesAnotherScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.MessagesListForContact(t.Context(), externalapi.MessagesListForContactParams{ContactID: entityIDString(fixtures.ContactAvaID)})

	testhelper.ExternalRefusal(t, err, http.StatusForbidden)
}

// gothamMessages is the ids of Gotham's messages the predicates keep, newest first.
func gothamMessages(t *testing.T, env *testhelper.TestEnv, where ...predicate.OutboundMessage) []int64 {
	t.Helper()
	ids, err := env.Unscoped.OutboundMessage.Query().
		Where(append(where, outboundmessage.WorkspaceID(fixtures.GothamID))...).
		Order(ent.Desc(outboundmessage.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// The Workspace's messages of every kind are one list, newest first, and each filter narrows it.
// Fixtures: Gotham's Broadcast to a mix of providers, the messages of its Automation, and its
// Transactional ones of April, one of them undelivered.
func TestExternalMessagesListIsEveryKindNarrowedByItsFilters(t *testing.T) {
	at := func(day int) time.Time { return time.Date(2026, 4, day, 0, 0, 0, 0, time.UTC) }
	after := func(day int) externalapi.OptTimestamp {
		return externalapi.NewOptTimestamp(externalapi.Timestamp(at(day)))
	}
	mix := externalapi.NewOptEntityID(entityIDString(fixtures.BroadcastGothamProviderMixID))
	state := externalapi.NewOptMessageDeliveryState
	fixed := func(ids ...int64) func(*testing.T, *testhelper.TestEnv) []int64 {
		return func(*testing.T, *testhelper.TestEnv) []int64 { return ids }
	}
	stored := func(where ...predicate.OutboundMessage) func(*testing.T, *testhelper.TestEnv) []int64 {
		return func(t *testing.T, env *testhelper.TestEnv) []int64 {
			t.Helper()
			return gothamMessages(t, env, where...)
		}
	}
	automated := stored(outboundmessage.KindEQ(messagekind.Automation))
	for name, tc := range map[string]struct {
		params externalapi.MessagesListParams
		want   func(*testing.T, *testhelper.TestEnv) []int64
	}{
		"no filter": {externalapi.MessagesListParams{}, stored()},
		"of a Broadcast": {externalapi.MessagesListParams{BroadcastID: mix}, fixed(fixtures.OutboundMessageGothamNotLookedUpID,
			fixtures.OutboundMessageGothamYahooComplainedID, fixtures.OutboundMessageGothamGoogleBouncedID, fixtures.OutboundMessageGothamGoogleClickedID)},
		"of a Broadcast and bounced": {externalapi.MessagesListParams{BroadcastID: mix, DeliveryState: state(externalapi.MessageDeliveryStateBounced)},
			fixed(fixtures.OutboundMessageGothamGoogleBouncedID)},
		// Its one Automation sent every automated message.
		"of an Automation": {externalapi.MessagesListParams{AutomationID: externalapi.NewOptEntityID(entityIDString(fixtures.AutomationGothamResultsID))}, automated},
		"of a kind":        {externalapi.MessagesListParams{Kind: externalapi.NewOptMessageKind(externalapi.MessageKindAutomation)}, automated},
		"of a day and undelivered": {externalapi.MessagesListParams{CreatedAfter: after(15), CreatedBefore: after(16), DeliveryState: state(externalapi.MessageDeliveryStateUndelivered)},
			fixed(fixtures.OutboundMessageGothamUndeliveredID)},
		"of the days before it": {externalapi.MessagesListParams{CreatedAfter: after(12), CreatedBefore: after(15)},
			stored(outboundmessage.CreatedAtGT(at(12)), outboundmessage.CreatedAtLT(at(15)))},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.GothamID, apitokens.ScopeMessagesRead))
			params := tc.params
			params.PageSize = externalapi.NewOptInt32(100)
			want := tc.want(t, env)

			page, err := c.MessagesList(t.Context(), params)

			require.NoError(t, err)
			ids := lo.Map(page.Items, func(m externalapi.MessageResource, _ int) int64 { return testhelper.Key(m.ID) })
			require.NotEmpty(t, ids)
			assert.Equal(t, want, ids)
		})
	}
}

func TestExternalMessagesListRefusesAnotherScope(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	_, err := c.MessagesList(t.Context(), externalapi.MessagesListParams{})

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
