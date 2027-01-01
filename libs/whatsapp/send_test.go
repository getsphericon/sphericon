package whatsapp_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// Meta's documented answer of the marketing messages endpoint.
const sentResponse = `{
  "messaging_product": "whatsapp",
  "contacts": [{"input": "+16505551234", "wa_id": "16505551234"}],
  "messages": [{"id": "wamid.HBgLMTY0NjcwNDM1OTUVAgARGBI1RjQyNUE3NEYxMzAzMzQ5MkEA"}]
}`

func TestSendTemplate(t *testing.T) {
	api, received := graphAPI(t, ok(sentResponse))

	sent, err := api.SendTemplate(t.Context(), "token-1", "106540352242922", whatsapp.TemplateMessage{
		To: "+16505551234", Name: "welcome_discount", Language: "en_US",
		HeaderMedia: &whatsapp.Media{Kind: whatsapp.MediaImage, Link: "https://example.com/a.png"},
		Body: []whatsapp.Parameter{
			{Name: "first_name", Text: "Jessica"},
			{Name: "discount_code", Text: "WELCOME25"},
		},
		URLButtons: []whatsapp.URLButton{{Index: 0, Suffix: whatsapp.Parameter{Text: "summer"}}},
	})

	require.NoError(t, err)
	assert.Equal(t, whatsapp.SentMessage{ID: "wamid.HBgLMTY0NjcwNDM1OTUVAgARGBI1RjQyNUE3NEYxMzAzMzQ5MkEA", WaID: "16505551234"}, sent)
	require.Equal(t, []request{{
		Method: "POST", Path: "/v27.0/106540352242922/marketing_messages",
		Authorization: "Bearer token-1", ContentType: "application/json", Body: (*received)[0].Body,
	}}, *received)
	assert.JSONEq(t, `{
	  "messaging_product": "whatsapp", "recipient_type": "individual", "to": "+16505551234", "type": "template",
	  "template": {"name": "welcome_discount", "language": {"code": "en_US"}, "components": [
	    {"type": "header", "parameters": [{"type": "image", "image": {"link": "https://example.com/a.png"}}]},
	    {"type": "body", "parameters": [
	      {"type": "text", "parameter_name": "first_name", "text": "Jessica"},
	      {"type": "text", "parameter_name": "discount_code", "text": "WELCOME25"}]},
	    {"type": "button", "sub_type": "url", "index": "0", "parameters": [{"type": "text", "text": "summer"}]}
	  ]}
	}`, (*received)[0].Body)
}

func TestSendTemplateComponents(t *testing.T) {
	cases := map[string]struct {
		message    whatsapp.TemplateMessage
		components json.RawMessage
	}{
		"text header and positional body": {
			whatsapp.TemplateMessage{HeaderText: &whatsapp.Parameter{Text: "Pablo"}, Body: []whatsapp.Parameter{{Text: "SUMMER20"}}},
			json.RawMessage(`[{"type":"header","parameters":[{"type":"text","text":"Pablo"}]},{"type":"body","parameters":[{"type":"text","text":"SUMMER20"}]}]`),
		},
		"video header": {
			whatsapp.TemplateMessage{HeaderMedia: &whatsapp.Media{Kind: whatsapp.MediaVideo, Link: "https://example.com/a.mp4"}},
			json.RawMessage(`[{"type":"header","parameters":[{"type":"video","video":{"link":"https://example.com/a.mp4"}}]}]`),
		},
		"document header": {
			whatsapp.TemplateMessage{HeaderMedia: &whatsapp.Media{Kind: whatsapp.MediaDocument, Link: "https://example.com/a.pdf"}},
			json.RawMessage(`[{"type":"header","parameters":[{"type":"document","document":{"link":"https://example.com/a.pdf"}}]}]`),
		},
		"no variables": {whatsapp.TemplateMessage{}, nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			api, received := graphAPI(t, ok(sentResponse))
			c.message.To, c.message.Name, c.message.Language = "+16505551234", "hello", "en"

			_, err := api.SendTemplate(t.Context(), "token-1", "1", c.message)

			require.NoError(t, err)
			type language struct {
				Code string `json:"code"`
			}
			type template struct {
				Name       string          `json:"name"`
				Language   language        `json:"language"`
				Components json.RawMessage `json:"components,omitempty"`
			}
			want, err := json.Marshal(struct {
				MessagingProduct string   `json:"messaging_product"`
				RecipientType    string   `json:"recipient_type"`
				To               string   `json:"to"`
				Type             string   `json:"type"`
				Template         template `json:"template"`
			}{"whatsapp", "individual", "+16505551234", "template", template{"hello", language{"en"}, c.components}})
			require.NoError(t, err)
			assert.JSONEq(t, string(want), (*received)[0].Body)
		})
	}
}
