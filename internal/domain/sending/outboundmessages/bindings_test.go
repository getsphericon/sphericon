package outboundmessages_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
	"github.com/getsphericon/sphericon/libs/liquid"
)

// A Contact's city, country and locale are merge tags; the country reads as its English name, and
// a Custom field of the same name never shadows a core one.
func TestACoreAttributeIsAMergeTagAndTheCountryReadsByName(t *testing.T) {
	c := &ent.Contact{
		City: new("Berlin"), Country: new("DE"), Locale: new("de-DE"),
		CustomFields: map[string]any{"city": "forged"},
	}

	b := outboundmessages.Bindings(c, nil)

	assert.Equal(t, "Berlin", b["city"])
	assert.Equal(t, "Germany", b["country"])
	assert.Equal(t, "de-DE", b["locale"])
}

func TestAContactWithoutTheAttributesBindsThemEmpty(t *testing.T) {
	b := outboundmessages.Bindings(&ent.Contact{}, nil)

	assert.Empty(t, b["city"])
	assert.Empty(t, b["country"])
	assert.Empty(t, b["locale"])
}

// A Custom field renders by the merge tag written with its key, dots included, as an import names
// its fields (fieldtags.Of holds the rules of a key).
func TestACustomFieldRendersByItsKey(t *testing.T) {
	for name, tc := range map[string]struct {
		fields    map[string]any
		tmpl, out string
	}{
		"long numbers": {
			map[string]any{"crm_id": json.Number("9007199254740993"), "balance": json.Number("1234567890.123456789")},
			"{{ crm_id }}|{{ balance }}", "9007199254740993|1234567890.123456789",
		},
		"without dots": {
			map[string]any{"plan": "pro", "seats": 4.0, "vip": true},
			"{{ plan }}|{{ seats }}|{{ vip }}", "pro|4|true",
		},
		"two fields under one prefix": {
			map[string]any{"stripe.custom.name": "Ada", "stripe.custom.plan-name": "Gold", "stripe.visits": 3.0},
			"{{ stripe.custom.name }}|{{ stripe.custom.plan-name }}|{{ stripe.visits }}", "Ada|Gold|3",
		},
		"a part no tag reads after a dot, in brackets": {
			map[string]any{"stripe.custom.2fa": "on", "stripe.custom.plan name": "Gold"},
			`{{ stripe.custom["2fa"] }}|{{ stripe.custom["plan name"] }}`, "on|Gold",
		},
		"a key that begins others keeps its value and they render nothing": {
			map[string]any{"plan": "pro", "plan.name": "Pro plan", "plan.name.short": "P", "plan-b": "free"},
			"{{ plan }}|{{ plan.name }}|{{ plan.name.short }}|{{ plan-b }}", "pro|||free",
		},
		"empty parts": {
			map[string]any{"a..b": "middle", "c.": "end", ".d": "start"},
			`{{ a[""].b }}|{{ c[""] }}|{{ d }}`, "middle|end|",
		},
	} {
		t.Run(name, func(t *testing.T) {
			b := outboundmessages.Bindings(&ent.Contact{CustomFields: tc.fields}, nil)

			got, err := liquid.Render(tc.tmpl, b)

			require.NoError(t, err)
			assert.Equal(t, tc.out, got)
		})
	}
}

// What a send binds itself wins over the Custom fields under the same first name.
func TestACustomFieldUnderANameASendBindsNeverStandsIn(t *testing.T) {
	c := &ent.Contact{
		Email:        new(emailaddress.Address("ada@example.com")),
		CustomFields: map[string]any{"email.work": "forged", "event.action": "forged", "event.plan": "forged"},
	}
	paid := outboundmessages.EventVariables("paid", nil)
	b := outboundmessages.Bindings(c, paid)

	got, err := liquid.Render("{{ email }}|{{ email.work }}|{{ event.action }}|{{ event.plan }}", b)

	require.NoError(t, err)
	assert.Equal(t, "ada@example.com||paid|", got)
}

func TestARenderLeavesTheContactsCustomFieldsAsStored(t *testing.T) {
	stored := func() map[string]any {
		return map[string]any{
			"plan": map[string]any{"tier": "gold"}, "plan.name": "Pro plan", "plan.tier.level": 2.0,
			"stripe.custom.name": "Ada", "stripe.custom.tags": []any{"vip"},
		}
	}
	c := &ent.Contact{CustomFields: stored()}

	b := outboundmessages.Bindings(c, nil)
	_, err := liquid.Render("{{ plan.tier }} {{ stripe.custom.name }} {{ stripe.custom.tags | join }}", b)

	require.NoError(t, err)
	assert.Equal(t, stored(), map[string]any(c.CustomFields))
}

// An imported field reaches the reader of an email through its subject and its body, whether the
// body holds the tag as a variable of the editor (ADR 0391) or in the address of a link.
func TestAnEmailRendersAnImportedField(t *testing.T) {
	style := emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
	}
	for name, tc := range map[string]struct{ doc, html string }{
		"a variable":            {testhelper.VariableBlocks("Hi ", "stripe.custom.name"), "Ada of Stark"},
		"the address of a link": {testhelper.LinkBlocks("https://example.com/{{ stripe.custom.page }}"), "https://example.com/welcome"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			body, err := emailblocksrender.Render(json.RawMessage(tc.doc), style, "")
			require.NoError(t, err)
			req := withBody(withSubject(transactional("tx:imported", "ada@example.com"), "For {{ stripe.custom.name }}"), body)
			req.Contact = &ent.Contact{CustomFields: map[string]any{"stripe.custom.name": "Ada of Stark", "stripe.custom.page": "welcome"}}

			// test writes: the send is the operation under test, and the message it delivers is what the test checks
			res, err := newModule(env).Send(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)

			require.NoError(t, err)
			require.Equal(t, outboundmessages.Sent, res.Outcome)
			msgs := sentFor(env.CustomerMail.Messages(), res.MessageID)
			require.Equal(t, []int64{res.MessageID}, outboundIDs(msgs))
			assert.Equal(t, "For Ada of Stark", msgs[0].Subject)
			assert.Contains(t, msgs[0].HTML, tc.html)
		})
	}
}

func TestATextRendersAnImportedField(t *testing.T) {
	env := testhelper.Setup(t)
	account := connectConfirmedTexter(t, env)
	req := textTo(t, env, account, "sms:imported")
	req.Contact.CustomFields = map[string]any{"stripe.custom.name": "Tess of Stark"}
	req.Content = outboundmessages.SMSContent{Text: "Hello {{ stripe.custom.name }}"}

	res := sendText(t, env, req)

	require.Equal(t, outboundmessages.Sent, res.Outcome)
	sentText := providerIDsOf(t, env, res.MessageID)
	inbox := env.SMS.Texts()
	require.Equal(t, sentText, textIDs(inbox))
	assert.Contains(t, inbox[0].Body, "Hello Tess of Stark")
}
