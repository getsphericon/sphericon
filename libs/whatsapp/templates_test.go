package whatsapp_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// Meta's documented templates, shortened, split over two pages.
const firstTemplatePage = `{
  "data": [{
    "name": "reservation_confirmation", "parameter_format": "NAMED", "language": "en_US",
    "status": "APPROVED", "category": "UTILITY", "id": "1387372356726668",
    "components": [
      {"type": "HEADER", "format": "IMAGE", "example": {"header_handle": ["https://scontent.whatsapp.net/v/t61"]}},
      {"type": "BODY", "text": "Your reservation for {{number_of_guests}} on {{day}} is confirmed."},
      {"type": "FOOTER", "text": "Lucky Shrub Eatery"}
    ]
  }],
  "paging": {"cursors": {"before": "a", "after": "QVFIU"}, "next": "https://graph.facebook.com/v27.0/1/message_templates?after=QVFIU"}
}`

const lastTemplatePage = `{
  "data": [{
    "name": "coupon_expiration_reminder", "parameter_format": "POSITIONAL", "language": "en",
    "status": "PAUSED", "category": "MARKETING", "sub_category": "CUSTOM", "id": "1304694804498707",
    "components": [
      {"type": "HEADER", "format": "TEXT", "text": "Act fast, {{1}}!"},
      {"type": "BODY", "text": "Your code {{1}} expires in {{2}} days."},
      {"type": "BUTTONS", "buttons": [
        {"type": "URL", "text": "See deals", "url": "https://www.luckyshrub.com/deals?code={{1}}"},
        {"type": "PHONE_NUMBER", "text": "Call us", "phone_number": "+16467043595"},
        {"type": "QUICK_REPLY", "text": "Unsubscribe"}
      ]}
    ]
  }],
  "paging": {"cursors": {"before": "b", "after": "QVFJV"}}
}`

func TestTemplates(t *testing.T) {
	api, received := graphAPI(t, ok(firstTemplatePage), ok(lastTemplatePage))

	templates, err := api.Templates(t.Context(), "token-1", "102290129340398")

	require.NoError(t, err)
	assert.Equal(t, []whatsapp.Template{
		{
			ID: "1387372356726668", Name: "reservation_confirmation", Language: "en_US",
			Category: whatsapp.CategoryUtility, Status: whatsapp.StatusApproved, ParameterFormat: whatsapp.ParameterFormatNamed,
			Components: []whatsapp.Component{
				{Type: whatsapp.ComponentHeader, Format: whatsapp.HeaderImage},
				{Type: whatsapp.ComponentBody, Text: "Your reservation for {{number_of_guests}} on {{day}} is confirmed."},
				{Type: whatsapp.ComponentFooter, Text: "Lucky Shrub Eatery"},
			},
		},
		{
			ID: "1304694804498707", Name: "coupon_expiration_reminder", Language: "en",
			Category: whatsapp.CategoryMarketing, Status: whatsapp.StatusPaused, ParameterFormat: whatsapp.ParameterFormatPositional,
			Components: []whatsapp.Component{
				{Type: whatsapp.ComponentHeader, Format: whatsapp.HeaderText, Text: "Act fast, {{1}}!"},
				{Type: whatsapp.ComponentBody, Text: "Your code {{1}} expires in {{2}} days."},
				{Type: whatsapp.ComponentButtons, Buttons: []whatsapp.Button{
					{Type: whatsapp.ButtonURL, Text: "See deals", URL: "https://www.luckyshrub.com/deals?code={{1}}"},
					{Type: whatsapp.ButtonPhoneNumber, Text: "Call us", PhoneNumber: "+16467043595"},
					{Type: whatsapp.ButtonQuickReply, Text: "Unsubscribe"},
				}},
			},
		},
	}, templates)
	query := "fields=name%2Clanguage%2Ccategory%2Cstatus%2Ccomponents%2Cparameter_format&limit=100"
	assert.Equal(t, []request{
		{Method: "GET", Path: "/v27.0/102290129340398/message_templates", Query: query, Authorization: "Bearer token-1"},
		{Method: "GET", Path: "/v27.0/102290129340398/message_templates", Query: "after=QVFIU&" + query, Authorization: "Bearer token-1"},
	}, *received)
}

func TestTemplatesReportsARefusedPage(t *testing.T) {
	api, _ := graphAPI(t, ok(firstTemplatePage), answer{http.StatusUnauthorized, `{"error": {"code": 190, "message": "expired"}}`})

	templates, err := api.Templates(t.Context(), "token-1", "1")

	var refusal *whatsapp.APIError
	require.ErrorAs(t, err, &refusal)
	assert.Empty(t, templates)
}

func TestTemplatesStopsOnACursorThatDoesNotMove(t *testing.T) {
	api, _ := graphAPI(t, ok(firstTemplatePage), ok(firstTemplatePage))

	_, err := api.Templates(t.Context(), "token-1", "1")

	require.ErrorContains(t, err, "cursor")
}

func TestVariables(t *testing.T) {
	cases := map[string]struct {
		text string
		want []string
	}{
		"positional in the order of the numbers": {"{{2}} then {{1}}, {{10}}", []string{"1", "2", "10"}},
		"named in the order they appear":         {"{{day}} at {{time}} on {{day}}", []string{"day", "time"}},
		"none":                                   {"See you {soon}", nil},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			got := whatsapp.Variables(c.text)

			assert.Equal(t, c.want, got)
		})
	}
}

// An answer without its list says nothing of the templates, so it is no end of them.
func TestTemplatesRefusesAPageWithoutAList(t *testing.T) {
	for name, page := range map[string]string{"null": `{"data": null}`, "no list": `{}`} {
		t.Run(name, func(t *testing.T) {
			api, _ := graphAPI(t, ok(firstTemplatePage), ok(page))

			templates, err := api.Templates(t.Context(), "token-1", "1")

			var unusable *whatsapp.ResponseError
			require.ErrorAs(t, err, &unusable)
			assert.Equal(t, http.StatusOK, unusable.Status)
			assert.Empty(t, templates)
		})
	}
}

func TestTemplatesOfAnAccountWithoutAny(t *testing.T) {
	api, _ := graphAPI(t, ok(`{"data": []}`))

	templates, err := api.Templates(t.Context(), "token-1", "1")

	require.NoError(t, err)
	assert.Empty(t, templates)
}
