package external_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/order"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/trackedlink"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/whatsapp"
)

const (
	whatsAppOffer   = "https://shop.example.com/offer"
	whatsAppProduct = "https://shop.example.com/product/7"
	whatsAppNews    = "https://shop.example.com/news"
)

// trackingBase is the root of the Instance's host, which Chatline's links go out on.
func (e whatsAppEnv) trackingBase() string {
	return strings.TrimSuffix(e.Tracker.ShortURL(""), "c/")
}

// linkedTemplate has a link in the header's variable, one in a body variable and one in the suffix of a button whose URL is on
// the tracking host.
func (e whatsAppEnv) linkedTemplate() outboundmessages.WhatsAppContent {
	return outboundmessages.WhatsAppContent{
		TemplateName: "spring_sale", TemplateLanguage: "en_US",
		HeaderText: &outboundmessages.WhatsAppVariable{Placeholder: "1", Value: whatsAppNews},
		Body:       []outboundmessages.WhatsAppVariable{{Placeholder: "1", Value: "Read " + whatsAppOffer + "."}},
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

// sendTo is one tracked marketing send of a Broadcast to a Contact of Chatline's at its number.
func (e whatsAppEnv) sendTo(t *testing.T, contactID int64, phone string, content outboundmessages.WhatsAppContent) int64 {
	t.Helper()
	s := scoped.New(e.DB, fixtures.ChatlineID)
	contact, err := s.Contact().Get(t.Context(), contactID)
	require.NoError(t, err)
	id := testhelper.Key(string(e.first))
	// test writes: the send is the operation under test.
	res, err := testhelper.Module[*outboundmessages.Module](e.TestEnv).Send(t.Context(), s, outboundmessages.Request{
		Ref: outboundmessages.BroadcastRef{BroadcastID: fixtures.BroadcastChatlineSentID},
		Key: "linked", Destination: phone, Contact: contact, Content: content, IntegrationID: &id, Track: true,
	})
	require.NoError(t, err)
	require.Equal(t, outboundmessages.Sent, res.Outcome, "%+v", res)
	return res.MessageID
}

// messagesOfLinks are the Outbound messages the short links of the body belong to, in its order.
func (e whatsAppEnv) messagesOfLinks(t *testing.T) []int64 {
	t.Helper()
	return lo.Map(shortPaths(e.sentBody(t)), func(path string, _ int) int64 {
		row, err := e.Unscoped.TrackedLink.Query().Where(trackedlink.Token(strings.TrimPrefix(path, "/c/"))).Only(t.Context())
		require.NoError(t, err)
		return lo.FromPtr(row.OutboundMessageID)
	})
}

// linksOfBody are the URLs the short links of the body stand for, in its order.
func (e whatsAppEnv) linksOfBody(t *testing.T) []string {
	t.Helper()
	return lo.Map(shortPaths(e.sentBody(t)), func(path string, _ int) string {
		row, err := e.Unscoped.TrackedLink.Query().Where(trackedlink.Token(strings.TrimPrefix(path, "/c/"))).Only(t.Context())
		require.NoError(t, err)
		return row.URL
	})
}

func TestWhatsAppLinksGoOutAsShortLinksOfTheMessage(t *testing.T) {
	env := chatline(t)

	sent := env.sendTo(t, fixtures.ContactChatlineTessID, fixtures.ContactChatlineTessPhone, env.linkedTemplate())

	body := env.sentBody(t)
	assert.NotContains(t, body, whatsAppOffer)
	assert.NotContains(t, body, whatsAppProduct)
	urls := env.linksOfBody(t)
	assert.Equal(t, []string{whatsAppNews, whatsAppOffer, whatsAppProduct}, urls)
	linked := env.messagesOfLinks(t)
	assert.Equal(t, []int64{sent, sent, sent}, linked)
}

// A number that refused Engagement tracking gets its links as written; the button's URL is on the
// tracking host, so its suffix still has to be a short link.
func TestWhatsAppLinksOfANumberThatRefusedTrackingGoOutAsWritten(t *testing.T) {
	env := chatline(t)

	sent := env.sendTo(t, fixtures.ContactChatlineDanaID, fixtures.ContactChatlineDanaPhone, env.linkedTemplate())

	body := env.sentBody(t)
	assert.Contains(t, body, "Read "+whatsAppOffer+".")
	urls := env.linksOfBody(t)
	assert.Equal(t, []string{whatsAppProduct}, urls)
	linked := env.messagesOfLinks(t)
	assert.Equal(t, []int64{sent}, linked)
}

// A short link redirects in every case; the click is recorded only of a message that is tracked, to
// a number that has not refused since.
func TestAFollowedWhatsAppLinkRecordsItsClick(t *testing.T) {
	for name, tc := range map[string]struct {
		token  string
		clicks []string
	}{
		"of a tracked message":      {"chatlinksnt", []string{"whatsapp " + fixtures.ContactChatlineTessPhone + " https://shop.example.com/offer"}},
		"of a number that refused":  {"chatlinkref", []string{}},
		"of no message (Test send)": {"chatlinktst", []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := chatline(t)

			short, err := url.Parse(env.Tracker.ShortURL(tc.token))
			require.NoError(t, err)

			res := env.follow(t, short.Path)

			clicks := testhelper.Queued[*sendingevents.MessageClick](t, env.TestEnv, systemevent.MessageClicked)
			recorded := lo.Map(clicks, func(c *sendingevents.MessageClick, _ int) string {
				return string(c.Channel) + " " + c.Destination + " " + c.URL
			})
			assert.Equal(t, "https://shop.example.com/offer", res.Header().Get("Location"))
			assert.Equal(t, tc.clicks, recorded)
		})
	}
}

// Recording an Order reads the Contact's last click for its credit.
func TestAWhatsAppClickCreditsALaterOrder(t *testing.T) {
	env := chatline(t)
	s := scoped.New(env.DB, fixtures.ChatlineID)
	completed := orders.OrderEvent{
		Action:     orders.ActionCompleted,
		Properties: map[string]any{"order_id": "wa-1", "total": 20.0, "currency": "USD"},
		ContactID:  fixtures.ContactChatlineTessID, OccurredAt: time.Now(), EventID: "completed-wa-1",
	}
	useCase := testhelper.Module[*orderrecording.UseCase](env.TestEnv)
	// test writes: recording the Order is what reads the click for its credit.
	require.NoError(t, useCase.Prepare(t.Context(), s, completed))

	// test writes: recording the Order is what reads the click for its credit.
	require.NoError(t, useCase.Record(t.Context(), s, completed))

	credited, err := s.Order().Query().Where(order.OrderID("wa-1")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.BroadcastChatlineSentID)), credited.BroadcastID)
}

func TestWhatsAppFixedAndOffHostLinksGoOutAsWritten(t *testing.T) {
	env := chatline(t)
	content := plainTemplate()
	content.Buttons = []outboundmessages.WhatsAppButton{
		{Index: 0, URL: "https://shop.example.com/{{1}}", Suffix: whatsAppProduct},
		{Index: 1, URL: env.trackingBase() + "{{1}}", Suffix: "spring"},
	}

	env.sendTo(t, fixtures.ContactChatlineTessID, fixtures.ContactChatlineTessPhone, content)

	body := env.sentBody(t)
	assert.Contains(t, body, whatsAppProduct)
	assert.Contains(t, body, `"spring"`)
	paths := shortPaths(body)
	assert.Empty(t, paths)
}

// A Test send goes out in the form a real send has; its links belong to no message.
func TestWhatsAppTestSendWritesShortLinksOfNoMessage(t *testing.T) {
	env := chatline(t)
	id := testhelper.Key(string(env.first))

	// test writes: the Test send is the operation under test.
	err := testhelper.Module[*outboundmessages.Module](env.TestEnv).SendWhatsAppTest(t.Context(), scoped.New(env.DB, fixtures.ChatlineID), outboundmessages.SendWhatsAppTestInput{
		Content: env.linkedTemplate(), Phone: fixtures.ContactChatlineTessPhone, IntegrationID: &id,
	})

	require.NoError(t, err)
	urls := env.linksOfBody(t)
	assert.Equal(t, []string{whatsAppNews, whatsAppOffer, whatsAppProduct}, urls)
	tokens := lo.Map(shortPaths(env.sentBody(t)), func(path string, _ int) string { return strings.TrimPrefix(path, "/c/") })
	ofAMessage := env.Unscoped.TrackedLink.Query().Where(trackedlink.TokenIn(tokens...), trackedlink.OutboundMessageIDNotNil()).AllX(t.Context())
	assert.Empty(t, ofAMessage)
}

// A send to a bare number names no Contact: its links go with the number's Erasure.
func TestExternalErasureDeletesTheShortLinksOfAWhatsAppMessageToTheNumber(t *testing.T) {
	env := chatline(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.NightfallID, apitokens.ScopeContactsWrite, apitokens.ScopeContactsErase))

	// test writes: the Erasure is the operation under test.
	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactNightfallTessID)})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)
	left := env.Unscoped.TrackedLink.Query().Where(trackedlink.OutboundMessageID(fixtures.OutboundMessageNightfallBareID)).AllX(t.Context())
	assert.Empty(t, left)
}

func TestExternalWhatsAppTemplatesSayWhichButtonSuffixesAreTracked(t *testing.T) {
	env := chatline(t)
	base := env.trackingBase()
	template := marketingTemplate("spring_sale")
	button := func(url string) whatsapp.Button {
		return whatsapp.Button{Type: whatsapp.ButtonURL, Text: "Shop", URL: url}
	}
	template.Components = append(template.Components, whatsapp.Component{
		Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{
			button(base + "{{1}}"), button(base + "c/{{1}}"), button("https://shop.example.com/{{1}}"),
			// A variable inside the host name, and a path the short link does not begin with.
			button(strings.TrimSuffix(base, "/") + "{{1}}"), button(base + "p/{{1}}"),
		},
	})
	env.Meta.SetTemplates("2000000001", template)

	list, err := env.c.IntegrationWhatsappListTemplates(t.Context(), externalapi.IntegrationWhatsappListTemplatesParams{IntegrationID: env.first})

	require.NoError(t, err)
	tracked := lo.FlatMap(list.Items, func(item externalapi.WhatsAppTemplate, _ int) []bool {
		return lo.Map(item.Buttons, func(b externalapi.WhatsAppTemplateButton, _ int) bool { return b.TracksSuffix })
	})
	assert.Equal(t, []bool{true, true, false, false, false}, tracked)
}

// A Rule may start on a click and test one, with WhatsApp chosen.
func TestExternalRuleMayChooseWhatsAppClicks(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	selection := `{"kind":"system","action":"message.clicked","channels":["whatsapp"]}`
	var started externalapi.RuleEventSelectionInput
	require.NoError(t, started.UnmarshalJSON([]byte(selection)))
	var counted externalapi.EventCountSelectionInput
	require.NoError(t, counted.UnmarshalJSON([]byte(selection)))
	trigger := externalapi.RuleTriggerEventInput{Selection: started}
	clickedTwice := testhelper.JSONOf(t, &externalapi.EventLeafInput{
		Kind: externalapi.EventLeafInputKindEvent, Selection: counted,
		Operator: externalapi.EventCountOperatorAtLeast, Times: 2, WithinDays: externalapi.NewOptInt32(7),
	})

	// test writes: saving the Rule is what checks its selections.
	_, err := author.RulesCreate(t.Context(), &externalapi.CreateRuleInput{
		Name:          "Tag who clicks on WhatsApp",
		TriggerEvents: []externalapi.RuleTriggerEventInput{trigger},
		Actions:       []externalapi.RuleActionInput{applyTagAction("clicker")},
		Condition: externalapi.NewOptRuleConditionInput(testhelper.ConditionInput[externalapi.RuleConditionInput](t,
			testhelper.GroupOf(t, conditiontree.And, clickedTwice))),
	}, externalapi.RulesCreateParams{})

	require.NoError(t, err)
}
