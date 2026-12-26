package whatsapp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func TestBusinessPortfolioID(t *testing.T) {
	// Meta's documented answer.
	api, received := graphAPI(t, ok(`{
	  "owner_business_info": {"name": "Wind & Wool", "id": "2729063490586005"},
	  "id": "102290129340398"}`))

	portfolio, err := api.BusinessPortfolioID(t.Context(), "token-1", "102290129340398")

	require.NoError(t, err)
	assert.Equal(t, "2729063490586005", portfolio)
	assert.Equal(t, []request{{
		Method: "GET", Path: "/v27.0/102290129340398", Query: "fields=owner_business_info", Authorization: "Bearer token-1",
	}}, *received)
}

func TestBusinessPortfolioIDOfAnAnswerWithoutAnOwner(t *testing.T) {
	cases := map[string]string{
		"no owner":     `{"id": "102290129340398"}`,
		"a null owner": `{"owner_business_info": null, "id": "102290129340398"}`,
		"an empty id":  `{"owner_business_info": {"name": "Wind & Wool"}, "id": "102290129340398"}`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			api, _ := graphAPI(t, ok(body))

			portfolio, err := api.BusinessPortfolioID(t.Context(), "token-1", "102290129340398")

			require.ErrorIs(t, err, whatsapp.ErrNoBusinessPortfolio)
			assert.Empty(t, portfolio)
		})
	}
}
