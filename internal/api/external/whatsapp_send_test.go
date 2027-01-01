package external_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// whatsAppRecipient is the number the WhatsApp sends of these tests go to.
const whatsAppRecipient = fixtures.ContactTexterPhone

func springSale() outboundmessages.WhatsAppContent {
	return outboundmessages.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		HeaderMedia: &outboundmessages.WhatsAppMedia{Kind: messaging.WhatsAppImage, URL: "https://cdn.example.com/{{ first_name }}.png"},
		Body: []outboundmessages.WhatsAppVariable{
			{Placeholder: "1", Value: "{{ first_name | default: 'there' }}"},
			{Placeholder: "2", Value: "20%"},
		},
		Buttons: []outboundmessages.WhatsAppButton{{Index: 1, Suffix: "spring"}},
	}
}

func TestWhatsAppTestSendBuildsTheTemplateRequest(t *testing.T) {
	env := connectWhatsApp(t)
	out := testhelper.Module[*outboundmessages.Module](env.TestEnv)
	first := testhelper.Key(string(env.first))

	// test writes: the Test send is the operation under test
	err := out.SendWhatsAppTest(t.Context(), env.DB.Scoped(fixtures.AcmeID), outboundmessages.SendWhatsAppTestInput{Content: springSale(), Phone: whatsAppRecipient, IntegrationID: &first})

	require.NoError(t, err)
	sent := env.marketingSends()
	paths := lo.Map(sent, func(s marketingSend, _ int) string { return s.path })
	require.Equal(t, []string{applink.At("/", firstWhatsAppNumber, "marketing_messages").String()}, paths)
	parameters := func(kind, member string, value any) []any {
		return []any{map[string]any{"type": kind, member: value}}
	}
	want := testhelper.Document(t, map[string]any{
		"messaging_product": "whatsapp", "recipient_type": "individual", "to": whatsAppRecipient, "type": "template",
		"template": map[string]any{
			"name": "spring_sale", "language": map[string]any{"code": "en_US"},
			"components": []any{
				map[string]any{"type": "header", "parameters": parameters("image", "image", map[string]any{"link": "https://cdn.example.com/Alex.png"})},
				map[string]any{"type": "body", "parameters": append(parameters("text", "text", "Alex"), parameters("text", "text", "20%")...)},
				map[string]any{"type": "button", "sub_type": "url", "index": "1", "parameters": parameters("text", "text", "spring")},
			},
		},
	})
	assert.JSONEq(t, want, sent[0].body)
}

// marketingSend is one request the fake Graph API took on the marketing messages endpoint: the
// path after the API version, and the body.
type marketingSend struct{ path, body string }

func (e whatsAppEnv) marketingSends() []marketingSend {
	return lo.FilterMap(e.Meta.Requests(), func(r testhelper.MetaRequest, _ int) (marketingSend, bool) {
		_, path, _ := strings.Cut(strings.TrimPrefix(r.Path, "/"), "/")
		return marketingSend{path: "/" + path, body: r.Body}, strings.HasSuffix(r.Path, "/marketing_messages")
	})
}

// confirmedWhatsApp is an env whose recipient has a WhatsApp Confirmation, which a marketing send needs.
func confirmedWhatsApp(t *testing.T, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	return whatsAppConfirmedBy(t, whatsAppRecipient, opts...)
}

// whatsAppConfirmedBy is an env where the number has that Confirmation.
func whatsAppConfirmedBy(t *testing.T, number string, opts ...testhelper.Option) whatsAppEnv {
	t.Helper()
	env := connectWhatsApp(t, opts...)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: a marketing send needs the Confirmation; a fixture one would give the shared texter
	// consent in every test, those of a number without it among them.
	_, err := c.ConfirmationsCreate(t.Context(), whatsAppConsent(number), externalapi.ConfirmationsCreateParams{})
	require.NoError(t, err)
	return env
}

// send is one marketing send of the content through the Integration, its own logical send by key.
func (e whatsAppEnv) send(t *testing.T, key string, integrationID externalapi.EntityID, content outboundmessages.WhatsAppContent) outboundmessages.Result {
	t.Helper()
	id := testhelper.Key(string(integrationID))
	// test writes: the send is the operation under test.
	res, err := testhelper.Module[*outboundmessages.Module](e.TestEnv).Send(t.Context(), e.DB.Scoped(fixtures.AcmeID), outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastDraftID},
		Key: key, Destination: whatsAppRecipient, Content: content, IntegrationID: &id,
	})
	require.NoError(t, err)
	return res
}

func plainTemplate() outboundmessages.WhatsAppContent {
	return outboundmessages.WhatsAppContent{TemplateName: "spring_sale", TemplateLanguage: "en_US"}
}

func TestWhatsAppSendFailsOnlyTheMessageMetaRefuses(t *testing.T) {
	env := confirmedWhatsApp(t)

	for name, code := range map[string]int{
		"the portfolio limit": 131049, "a number in an experiment": 130472, "a number that cannot be reached": 131026,
		"content Meta does not take": 132000,
	} {
		t.Run(name, func(t *testing.T) {
			env.Meta.Refuse(firstWhatsAppNumber, code)

			res := env.send(t, name, env.first, plainTemplate())

			assert.Equal(t, outboundmessages.Failed, res.Outcome)
			assert.Contains(t, res.Failure, strconv.Itoa(code))
			assert.True(t, res.MessageOnly(), res.Failure)
			env.Meta.Accept(firstWhatsAppNumber)
			// Neither a suppression of the number nor a hold of the sender is left behind.
			next := env.send(t, name+" again", env.first, plainTemplate())
			assert.Equal(t, outboundmessages.Sent, next.Outcome, "%+v", next)
		})
	}
}

// An unavailable template holds the source, not the one recipient (ADR 0079), and the next message
// of the source waits without a call to Meta.
func TestWhatsAppSendHoldsTheSourceOfAnUnavailableTemplate(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 132015)

	res := env.send(t, "paused", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Held, res.Outcome, "%+v", res)
	assert.Equal(t, holdreason.TemplateUnavailable, res.Hold)
	env.Meta.Accept(firstWhatsAppNumber)
	next := env.send(t, "after it", env.first, plainTemplate())
	assert.Equal(t, outboundmessages.Held, next.Outcome, "%+v", next)
	recipients := env.marketingRecipients(t)
	assert.Equal(t, []string{whatsAppRecipient}, recipients)
}

func TestWhatsAppSendDefersOnARateSignal(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 130429)

	res := env.send(t, "throttled", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Deferral, res.Outcome, "%+v", res)
	assert.Positive(t, res.Wait)
}

func TestWhatsAppSendWithoutAnAnswerIsUnconfirmed(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Break(firstWhatsAppNumber)

	res := env.send(t, "broken", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Unconfirmed, res.Outcome, "%+v", res)
}

func TestWhatsAppSendOfAValueThatDoesNotRenderFails(t *testing.T) {
	env := confirmedWhatsApp(t)
	content := plainTemplate()
	content.Body = []outboundmessages.WhatsAppVariable{{Placeholder: "1", Value: "{{ nobody }}"}}

	res := env.send(t, "unrendered", env.first, content)

	assert.Equal(t, outboundmessages.Failed, res.Outcome, "%+v", res)
	sent := env.marketingSends()
	assert.Empty(t, sent)
}

func TestWhatsAppMarketingStoppedRecordsAnOptOut(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 131050)

	res := env.send(t, "stopped", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Skipped, res.Outcome, "%+v", res)
	assert.Equal(t, skipreason.UnsubscribedEverything, res.SkippedReason)
	env.Meta.Accept(firstWhatsAppNumber)
	env.PerformEnqueuedJobs(t)
	env.QueuedOne(t, systemevent.WhatsappUnsubscribed, map[string]any{
		"phone": whatsAppRecipient, "contactId": fixtures.ContactTexterID, "via": "refused_send", "scope": "everything",
	})
	next := env.send(t, "after the stop", env.first, plainTemplate())
	assert.Equal(t, outboundmessages.Skipped, next.Outcome, "%+v", next)
}

func TestWhatsAppRefusedTokenHoldsTheConnection(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 190)

	res := env.send(t, "token", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Held, res.Outcome, "%+v", res)
	assert.Equal(t, holdreason.ProviderRefused, res.Hold)
	second := env.integration(t, env.second)
	assert.Equal(t, externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused), second.ConnectionHold)
}

func TestWhatsAppRefusedNumberHoldsItsIntegrationAlone(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.Meta.Refuse(firstWhatsAppNumber, 131031)

	res := env.send(t, "locked", env.first, plainTemplate())

	assert.Equal(t, outboundmessages.Held, res.Outcome, "%+v", res)
	first, second := env.integration(t, env.first), env.integration(t, env.second)
	assert.Equal(t, externalapi.NewNilHoldReason(externalapi.HoldReasonProviderRefused), first.SenderHold)
	assert.True(t, first.ConnectionHold.Null)
	assert.True(t, second.SenderHold.Null)
}

// marketingTemplate is an approved marketing template of one body variable.
func marketingTemplate(name string) whatsapp.Template {
	return whatsapp.Template{
		Name: name, Language: "en_US", Category: whatsapp.CategoryMarketing, Status: whatsapp.StatusApproved,
		ParameterFormat: whatsapp.ParameterFormatPositional,
		Components: []whatsapp.Component{
			{Type: whatsapp.ComponentBody, Text: "Hi {{1}}, the sale is on."},
			{Type: whatsapp.ComponentFooter, Text: "Reply STOP to opt out"},
		},
	}
}

func TestExternalWhatsAppTemplatesOffersOnlyWhatCanBeSent(t *testing.T) {
	env := connectWhatsApp(t)
	paused, utility, coupon := marketingTemplate("paused_sale"), marketingTemplate("receipt"), marketingTemplate("coupon_sale")
	paused.Status = whatsapp.StatusPaused
	utility.Category = whatsapp.CategoryUtility
	coupon.Components = append(coupon.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{{Type: whatsapp.ButtonCopyCode, Text: "Copy code"}},
	})
	env.Meta.SetTemplates("2000000001", paused, utility, coupon, marketingTemplate("spring_sale"))

	list, err := env.c.IntegrationWhatsappListTemplates(t.Context(), externalapi.IntegrationWhatsappListTemplatesParams{IntegrationID: env.first})

	require.NoError(t, err)
	names := lo.Map(list.Items, func(item externalapi.WhatsAppTemplate, _ int) string { return item.Name })
	assert.Equal(t, []string{"spring_sale"}, names)
	offered := list.Items[0]
	assert.Equal(t, "Reply STOP to opt out", offered.Footer)
	assert.Equal(t, []externalapi.WhatsAppTemplateVariable{{Placeholder: "1"}}, offered.Body.Variables)
}

// A quick reply is marked when a tap on it is read as an opt-out, by its label alone.
func TestExternalWhatsAppTemplateButtonsSayWhichUnsubscribe(t *testing.T) {
	env := connectWhatsApp(t)
	sale := marketingTemplate("spring_sale")
	sale.Components = append(sale.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{
			{Type: whatsapp.ButtonQuickReply, Text: "Not now"},
			{Type: whatsapp.ButtonQuickReply, Text: "Stop promotions"},
		},
	})
	env.Meta.SetTemplates("2000000001", sale)

	list, err := env.c.IntegrationWhatsappListTemplates(t.Context(), externalapi.IntegrationWhatsappListTemplatesParams{IntegrationID: env.first})

	require.NoError(t, err)
	require.Equal(t, []string{"spring_sale"}, lo.Map(list.Items, func(item externalapi.WhatsAppTemplate, _ int) string { return item.Name }))
	optOut := lo.SliceToMap(list.Items[0].Buttons, func(b externalapi.WhatsAppTemplateButton) (string, bool) { return b.Text, b.OptOut })
	assert.Equal(t, map[string]bool{"Not now": false, "Stop promotions": true}, optOut)
}

func TestExternalWhatsAppTestSend(t *testing.T) {
	env := connectWhatsApp(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	params := externalapi.IntegrationWhatsappTestSendParams{IntegrationID: env.first}
	input := &externalapi.TestSendWhatsAppInput{Phone: whatsAppRecipient, Content: externalapi.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body:    []externalapi.WhatsAppVariable{{Placeholder: "first_name", ParameterName: "first_name", Value: "{{ first_name }}"}},
		Buttons: []externalapi.WhatsAppButtonValue{},
	}}

	// test writes: the Test send is the operation under test.
	err := c.IntegrationWhatsappTestSend(t.Context(), input, params)

	require.NoError(t, err)
	sent := env.marketingSends()
	bodies := lo.Map(sent, func(s marketingSend, _ int) string { return s.body })
	assert.Contains(t, strings.Join(bodies, "\n"), `{"type":"text","parameter_name":"first_name","text":"Alex"}`)

	env.Meta.Refuse(firstWhatsAppNumber, 132001)
	err = c.IntegrationWhatsappTestSend(t.Context(), input, params)
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	said := testhelper.JSONOf(t, &problem)
	assert.Contains(t, said, "the template is not available")
}

// The answer of Meta that never came is the author's to read too: the message may have been taken.
func TestExternalWhatsAppTestSendWithNoAnswerSaysSo(t *testing.T) {
	env := connectWhatsApp(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	env.Meta.Break(firstWhatsAppNumber)

	// test writes: the Test send is the operation under test.
	err := c.IntegrationWhatsappTestSend(t.Context(), &externalapi.TestSendWhatsAppInput{Phone: whatsAppRecipient, Content: externalapi.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []externalapi.WhatsAppVariable{}, Buttons: []externalapi.WhatsAppButtonValue{},
	}}, externalapi.IntegrationWhatsappTestSendParams{IntegrationID: env.first})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	said := testhelper.JSONOf(t, &problem)
	assert.Contains(t, said, "answer to the send is unknown")
}

// A Test send names no source to opt out of, and Meta takes no empty value: the link it shows is one
// that unsubscribes no one.
func TestExternalWhatsAppTestSendShowsAnUnsubscribeLink(t *testing.T) {
	env := connectWhatsApp(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)

	// test writes: the Test send is the operation under test.
	err := c.IntegrationWhatsappTestSend(t.Context(), &externalapi.TestSendWhatsAppInput{Phone: whatsAppRecipient, Content: externalapi.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []externalapi.WhatsAppVariable{{Placeholder: "1", Value: "{{ unsubscribe_url }}"}}, Buttons: []externalapi.WhatsAppButtonValue{},
	}}, externalapi.IntegrationWhatsappTestSendParams{IntegrationID: env.first})

	require.NoError(t, err)
	bodies := lo.Map(env.marketingSends(), func(s marketingSend, _ int) string { return s.body })
	assert.Contains(t, strings.Join(bodies, "\n"), "/e/u/")
}

func TestExternalWhatsAppTestSendRefusesWhatCannotBeSent(t *testing.T) {
	env := connectWhatsApp(t)
	c := env.ExternalScoped(t, apitokens.ScopeBroadcastsWrite)
	value := func(source string) []externalapi.WhatsAppVariable {
		return []externalapi.WhatsAppVariable{{Placeholder: "1", Value: source}}
	}

	media := func(url string) externalapi.OptWhatsAppHeaderMedia {
		return externalapi.NewOptWhatsAppHeaderMedia(externalapi.WhatsAppHeaderMedia{Kind: externalapi.WhatsAppMediaKindImage, URL: url})
	}

	for name, tc := range map[string]struct {
		body  []externalapi.WhatsAppVariable
		media externalapi.OptWhatsAppHeaderMedia
		says  string
	}{
		"a value left blank":                {body: value(" "), says: "content"},
		"a value that renders to nothing":   {body: value("{{ nobody }}"), says: "{{1}} is empty"},
		"a media address that is not https": {media: media("http://cdn.example.com/a.png"), says: "no https URL"},
		"a media address that is not a URL": {media: media("a.png"), says: "no https URL"},
	} {
		t.Run(name, func(t *testing.T) {
			content := externalapi.WhatsAppContent{
				TemplateName: "spring_sale", TemplateLanguage: "en_US",
				Body: tc.body, HeaderMedia: tc.media, Buttons: []externalapi.WhatsAppButtonValue{},
			}

			// test writes: the Test send is the operation under test.
			err := c.IntegrationWhatsappTestSend(t.Context(), &externalapi.TestSendWhatsAppInput{Phone: whatsAppRecipient, Content: content},
				externalapi.IntegrationWhatsappTestSendParams{IntegrationID: env.first})

			problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			said := testhelper.JSONOf(t, &problem)
			assert.Contains(t, said, tc.says)
			sent := env.marketingSends()
			assert.Empty(t, sent)
		})
	}
}

func TestExternalWhatsAppTemplatesOfASenderThatCannotBeRead(t *testing.T) {
	env := connectWhatsApp(t)

	_, err := env.c.IntegrationWhatsappListTemplates(t.Context(), externalapi.IntegrationWhatsappListTemplatesParams{
		IntegrationID: testhelper.EID[externalapi.EntityID](fixtures.IntegrationAcmeSmsID),
	})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	env.Meta.Refuse("2000000001", 190)
	_, err = env.c.IntegrationWhatsappListTemplates(t.Context(), externalapi.IntegrationWhatsappListTemplatesParams{IntegrationID: env.first})
	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	said := testhelper.JSONOf(t, &problem)
	assert.Contains(t, said, "templates could not be read")
}

// An Agent connection without mcp:send has no phone it may message (ADR 0132).
func TestExternalAgentConnectionWithoutTheSendScopeHasNoWhatsAppTestSend(t *testing.T) {
	env := connectWhatsApp(t)
	c := env.ExternalOverMCP(t, env.AgentConnectionBearer(t, fixtures.OwnerJohnEmail, authorScopes...))

	// test writes: the Test send is the operation under test: the Agent connection may not do it.
	err := c.IntegrationWhatsappTestSend(t.Context(), &externalapi.TestSendWhatsAppInput{
		Phone:   whatsAppRecipient,
		Content: externalapi.WhatsAppContent{TemplateName: "spring_sale", TemplateLanguage: "en_US", Body: []externalapi.WhatsAppVariable{}, Buttons: []externalapi.WhatsAppButtonValue{}},
	}, externalapi.IntegrationWhatsappTestSendParams{IntegrationID: env.first})

	problem := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	said := testhelper.JSONOf(t, &problem)
	assert.Contains(t, said, "not to a phone")
	sent := env.marketingSends()
	assert.Empty(t, sent)
}
