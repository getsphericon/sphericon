package sphericon_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	sphericon "github.com/getsphericon/sphericon/sdks/go"
	"github.com/getsphericon/sphericon/sdks/go/generated"
)

// seenHeaders serves the API and keeps the headers of the last request.
func seenHeaders(t *testing.T) (*httptest.Server, func() http.Header) {
	t.Helper()
	var seen http.Header
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Clone()
		w.WriteHeader(http.StatusInternalServerError) // the answer is no matter: only the request is read
	}))
	t.Cleanup(srv.Close)
	return srv, func() http.Header { return seen }
}

func latest() string {
	versions := generated.APIVersion("").AllValues()
	return string(versions[len(versions)-1])
}

// connect is NewClient, which must not fail.
func connect(t *testing.T, url string, options ...generated.ClientOption) *generated.Client {
	t.Helper()
	client, err := sphericon.NewClient(url, "token", options...)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

// expect fails the test when got is not want.
func expect(t *testing.T, what, got, want string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s = %q, want %q", what, got, want)
	}
}

func TestEveryRequestNamesTheVersionTheSDKWasGeneratedAgainst(t *testing.T) {
	srv, seen := seenHeaders(t)
	client := connect(t, srv.URL)

	_, _ = client.AuthMeGet(context.Background())

	expect(t, "Sphericon-Version", seen().Get("Sphericon-Version"), latest())
	expect(t, "Authorization", seen().Get("Authorization"), "Bearer token")
}

func TestACallersOwnHTTPClientStillSendsTheVersion(t *testing.T) {
	srv, seen := seenHeaders(t)
	own := &http.Client{Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
		r.Header.Set("X-Own", "yes")
		return http.DefaultTransport.RoundTrip(r)
	})}
	client := connect(t, srv.URL, generated.WithClient(own))

	_, _ = client.AuthMeGet(context.Background())

	expect(t, "Sphericon-Version", seen().Get("Sphericon-Version"), latest())
	expect(t, "X-Own", seen().Get("X-Own"), "yes")
}

func TestACallersEditorCannotReplaceTheVersion(t *testing.T) {
	srv, seen := seenHeaders(t)
	client := connect(t, srv.URL, generated.WithRequestEditor(func(_ context.Context, r *http.Request) error {
		r.Header.Set("Sphericon-Version", "1999-01-01")
		return nil
	}))

	_, _ = client.AuthMeGet(context.Background())

	expect(t, "Sphericon-Version", seen().Get("Sphericon-Version"), latest())
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
