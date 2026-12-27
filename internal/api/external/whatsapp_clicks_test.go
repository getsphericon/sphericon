package external_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
)

const (
	whatsAppOffer   = "https://shop.example.com/offer"
	whatsAppProduct = "https://shop.example.com/product/7"
)

// trackingBase is the root of the Instance's host, which Acme's links go out on.
func (e whatsAppEnv) trackingBase() string {
	return strings.TrimSuffix(e.Tracker.ShortURL(""), "c/")
}

// linkedTemplate has a link in a body variable and one in the suffix of a button whose URL is on
// the tracking host.
func (e whatsAppEnv) linkedTemplate() outboundmessages.WhatsAppContent {
	return outboundmessages.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		Body: []outboundmessages.WhatsAppVariable{{Placeholder: "1", Value: "Read " + whatsAppOffer + "."}},
		Buttons: []outboundmessages.WhatsAppButton{
			{Index: 0, URL: e.trackingBase() + "{{1}}", Suffix: whatsAppProduct},
		},
	}
}

var shortToken = regexp.MustCompile(`c/[A-Za-z0-9_-]{11}`)

// sentBody is the body of the message Meta took for the recipient, the only one.
func (e whatsAppEnv) sentBody(t *testing.T) string {
	t.Helper()
	bodies := lo.Map(e.marketingSends(), func(s marketingSend, _ int) string { return s.body })
	require.NotEmpty(t, bodies)
	assert.Equal(t, bodies[:1], bodies, "one message goes out")
	return bodies[0]
}

// shortPaths are the short link paths in the body, in its order: the body's, then the button's.
func shortPaths(body string) []string {
	return lo.Map(shortToken.FindAllString(body, -1), func(found string, _ int) string { return "/" + found })
}

func (e whatsAppEnv) follow(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (iPhone; CPU iPhone OS 17_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Mobile/15E148 Safari/604.1")
	req.Header.Set("X-Forwarded-For", "192.0.2.10")
	return e.Serve(req)
}

// sendToTexter is one marketing send of a Broadcast to the Contact of the recipient's number.
func (e whatsAppEnv) sendToTexter(t *testing.T, content outboundmessages.WhatsAppContent) {
	t.Helper()
	s := e.DB.Scoped(fixtures.AcmeID)
	contact, err := s.Contact().Get(t.Context(), fixtures.ContactTexterID)
	require.NoError(t, err)
	id := testhelper.Key(string(e.first))
	// test writes: the send is the operation under test.
	res, err := testhelper.Module[*outboundmessages.Module](e.TestEnv).Send(t.Context(), s, outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastDraftID},
		Key: "linked", Destination: whatsAppRecipient, Contact: contact, Content: content, IntegrationID: &id, Track: true,
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome, "%+v", res)
}

func TestWhatsAppLinksAreTrackedAndAClickCreditsALaterOrder(t *testing.T) {
	env := confirmedWhatsApp(t)
	env.sendToTexter(t, env.linkedTemplate())
	body := env.sentBody(t)
	assert.NotContains(t, body, whatsAppOffer)
	assert.NotContains(t, body, whatsAppProduct)

	followed := lo.Map(shortPaths(body), func(path string, _ int) string { return env.follow(t, path).Header().Get("Location") })

	require.Equal(t, []string{whatsAppOffer, whatsAppProduct}, followed)
	clicks := testhelper.Queued[*sendingevents.MessageClick](t, env.TestEnv, systemevent.MessageClicked)
	recorded := lo.Map(clicks, func(c *sendingevents.MessageClick, _ int) string {
		return string(c.Channel) + " " + c.Destination + " " + c.URL
	})
	require.Equal(t, []string{
		"whatsapp " + whatsAppRecipient + " " + whatsAppOffer,
		"whatsapp " + whatsAppRecipient + " " + whatsAppProduct,
	}, recorded)

	s := env.DB.Scoped(fixtures.AcmeID)
	completed := orders.OrderEvent{
		Action:     orders.ActionCompleted,
		Properties: map[string]any{"order_id": "wa-1", "total": 20.0, "currency": "USD"},
		ContactID:  fixtures.ContactTexterID, OccurredAt: time.Now(), EventID: "completed-wa-1",
	}
	useCase := testhelper.Module[*orderrecording.UseCase](env.TestEnv)
	// test writes: recording the Order is what reads the click for its credit.
	require.NoError(t, useCase.Prepare(t.Context(), s, completed))
	require.NoError(t, useCase.Record(t.Context(), s, completed))
	credited, err := s.Order().Query().Where(order.OrderID("wa-1")).Only(t.Context())
	require.NoError(t, err)
	require.NotNil(t, credited.BroadcastID)
	assert.EqualValues(t, fixtures.BroadcastDraftID, *credited.BroadcastID)
}

func TestWhatsAppLinksOfANumberThatRefusedTrackingRecordNothing(t *testing.T) {
	env := confirmedWhatsApp(t)
	// test writes: no surface writes a WhatsApp Engagement tracking consent yet.
	_, err := env.DB.Scoped(fixtures.AcmeID).EngagementTrackingConsent().Create().
		SetChannel(channels.WhatsApp).SetDestination(whatsAppRecipient).
		SetState(trackingconsent.Denied).SetProvenance(provenance.ImportedTracking).Save(t.Context())
	require.NoError(t, err)

	env.sendToTexter(t, env.linkedTemplate())

	body := env.sentBody(t)
	assert.Contains(t, body, "Read "+whatsAppOffer+".")
	// The button's URL is on the tracking host, so its suffix still has to be a short link.
	followed := lo.Map(shortPaths(body), func(path string, _ int) string { return env.follow(t, path).Header().Get("Location") })
	require.Equal(t, []string{whatsAppProduct}, followed)
	clicks := env.QueuedMatching(t, systemevent.MessageClicked, nil)
	assert.Empty(t, clicks)
}

func TestWhatsAppFixedAndOffHostLinksGoOutAsWritten(t *testing.T) {
	env := confirmedWhatsApp(t)
	content := plainTemplate()
	content.Buttons = []outboundmessages.WhatsAppButton{
		{Index: 0, URL: "https://shop.example.com/{{1}}", Suffix: whatsAppProduct},
		{Index: 1, URL: env.trackingBase() + "{{1}}", Suffix: "spring"},
	}

	env.sendToTexter(t, content)

	body := env.sentBody(t)
	assert.Contains(t, body, whatsAppProduct)
	assert.Contains(t, body, `"spring"`)
	paths := shortPaths(body)
	assert.Empty(t, paths)
}

// A Rule may start on a click and test one, with WhatsApp chosen.
func TestExternalRuleMayChooseWhatsAppClicks(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	selection := `{"kind":"system","action":"message.clicked","channels":["whatsapp"]}`
	var trigger externalapi.RuleTriggerEventInput
	require.NoError(t, trigger.UnmarshalJSON([]byte(`{"selection":`+selection+`}`)))

	// test writes: saving the Rule is what checks its selections.
	_, err := author.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name:          "Tag who clicks on WhatsApp",
		TriggerEvents: []externalapi.RuleTriggerEventInput{trigger},
		Actions:       []externalapi.RuleActionInput{applyTagAction("clicker")},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			`{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":`+selection+`,"operator":"atLeast","times":2,"withinDays":7}]}`)),
	}, externalapi.RulesCreateParams{})

	require.NoError(t, err)
}
