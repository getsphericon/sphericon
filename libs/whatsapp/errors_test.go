package whatsapp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

func sendHello(t *testing.T, api *whatsapp.Client) error {
	t.Helper()
	_, err := api.SendTemplate(t.Context(), "token-1", "1", whatsapp.TemplateMessage{To: "+16505551234", Name: "hello", Language: "en"})
	return err
}

// Meta's documented error bodies.
func TestMetaErrorBodies(t *testing.T) {
	cases := map[string]struct {
		answer answer
		want   whatsapp.APIError
	}{
		"rate limit with a subcode": {
			answer{http.StatusBadRequest, `{"error": {
			  "message": "(#130429) Rate limit hit", "type": "OAuthException", "code": 130429,
			  "error_data": {"messaging_product": "whatsapp", "details": "Cloud API message throughput has been reached."},
			  "error_subcode": 2494055, "fbtrace_id": "Az8or2yhqkZfEZ-_4Qn_Bam"}}`},
			whatsapp.APIError{
				Status: http.StatusBadRequest, Code: 130429, Subcode: 2494055, Type: "OAuthException",
				Message: "(#130429) Rate limit hit", Details: "Cloud API message throughput has been reached.",
				TraceID: "Az8or2yhqkZfEZ-_4Qn_Bam",
			},
		},
		"code zero": {
			answer{http.StatusUnauthorized, `{"error": {"code": 0, "message": "AuthException"}}`},
			whatsapp.APIError{Status: http.StatusUnauthorized, Code: 0, Message: "AuthException"},
		},
		"server error": {
			answer{http.StatusInternalServerError, `{"error": {"code": 131000, "message": "Something went wrong"}}`},
			whatsapp.APIError{Status: http.StatusInternalServerError, Code: 131000, Message: "Something went wrong"},
		},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			api, _ := graphAPI(t, c.answer)

			err := sendHello(t, api)

			var refusal *whatsapp.APIError
			require.ErrorAs(t, err, &refusal)
			assert.Equal(t, c.want, *refusal)
		})
	}
}

func TestUnusableAnswers(t *testing.T) {
	cases := map[string]answer{
		"not Meta's error body": {http.StatusBadGateway, `<html>bad gateway</html>`},
		"an error with no code": {http.StatusBadRequest, `{"error": {"message": "no"}}`},
		"a redirect":            {http.StatusFound, ``},
		"not JSON":              {http.StatusOK, `ok`},
		"no message id":         {http.StatusOK, `{"messaging_product": "whatsapp", "messages": []}`},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			api, _ := graphAPI(t, c)

			err := sendHello(t, api)

			var unusable *whatsapp.ResponseError
			require.ErrorAs(t, err, &unusable)
			assert.Equal(t, c.status, unusable.Status)
		})
	}
}

func TestTransportFailures(t *testing.T) {
	t.Run("the connection closes before an answer", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			panic(http.ErrAbortHandler)
		}))
		t.Cleanup(server.Close)

		err := sendHello(t, whatsapp.New(server.Client(), server.URL))

		var lost *whatsapp.TransportError
		require.ErrorAs(t, err, &lost)
	})
	t.Run("the answer is cut short", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Length", "100")
			_, err := w.Write([]byte(`{`))
			assert.NoError(t, err)
		}))
		t.Cleanup(server.Close)

		err := sendHello(t, whatsapp.New(server.Client(), server.URL))

		var lost *whatsapp.TransportError
		require.ErrorAs(t, err, &lost)
	})
	t.Run("the context ends", func(t *testing.T) {
		api, _ := graphAPI(t)
		ctx, cancel := context.WithCancel(t.Context())
		cancel()

		_, err := api.SendTemplate(ctx, "token-1", "1", whatsapp.TemplateMessage{})

		require.ErrorIs(t, err, context.Canceled)
	})
}

// A call that names no object, or two headers, sends nothing: graphAPI fails on any request.
func TestRefusedBeforeAnyRequest(t *testing.T) {
	t.Run("an id that is not one", func(t *testing.T) {
		api, _ := graphAPI(t)

		_, err := api.SendTemplate(t.Context(), "token-1", "../me", whatsapp.TemplateMessage{})

		require.ErrorContains(t, err, "not an object id")
	})
	t.Run("two headers", func(t *testing.T) {
		api, _ := graphAPI(t)

		_, err := api.SendTemplate(t.Context(), "token-1", "1", whatsapp.TemplateMessage{
			HeaderText:  &whatsapp.Parameter{Text: "a"},
			HeaderMedia: &whatsapp.Media{Kind: whatsapp.MediaImage, Link: "https://example.com/a.png"},
		})

		require.ErrorContains(t, err, "one header")
	})
}
