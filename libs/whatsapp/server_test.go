package whatsapp_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/libs/whatsapp"
)

// request is what the fake Graph API received.
type request struct {
	Method, Path, Query, Authorization, ContentType, Body string
}

type answer struct {
	status int
	body   string
}

// graphAPI serves the answers in order and records every request. A request past the last answer
// fails the test.
func graphAPI(t *testing.T, answers ...answer) (*whatsapp.Client, *[]request) {
	t.Helper()
	received := &[]request{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		assert.NoError(t, err)
		*received = append(*received, request{
			Method: r.Method, Path: r.URL.Path, Query: r.URL.RawQuery, Body: string(body),
			Authorization: r.Header.Get("Authorization"), ContentType: r.Header.Get("Content-Type"),
		})
		if len(*received) > len(answers) {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
			w.WriteHeader(http.StatusTeapot)
			return
		}
		next := answers[len(*received)-1]
		w.WriteHeader(next.status)
		_, err = io.WriteString(w, next.body)
		assert.NoError(t, err)
	}))
	t.Cleanup(server.Close)
	return whatsapp.New(server.Client(), server.URL), received
}

func ok(body string) answer { return answer{status: http.StatusOK, body: body} }
