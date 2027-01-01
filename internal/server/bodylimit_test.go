package server_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An oversized JSON body is cut off before the ogen decoder buffers it, on the
// public collect surface (own, smaller caps) and on the authenticated API.
func TestOversizedBodiesAreRejectedThroughTheRealServer(t *testing.T) {
	env := testhelper.Setup(t)
	pad := func(n int) string { return testhelper.Document(t, map[string]any{"pad": strings.Repeat("a", n)}) }
	post := func(path, body string, headers map[string]string) *httptest.ResponseRecorder {
		return postJSON(t, env, path, body, headers)
	}

	collect := post("/collect/events", pad(600<<10), map[string]string{"x-collect-key": fixtures.AcmeCollectKey})
	assert.Equal(t, http.StatusRequestEntityTooLarge, collect.Code)
	assert.Equal(t, "application/problem+json", collect.Header().Get("Content-Type"))

	api := post("/api/contacts", pad(1<<20), map[string]string{"Authorization": "Bearer " + env.ScopedBearer(t)})
	assert.Equal(t, http.StatusRequestEntityTooLarge, api.Code)
	assert.Equal(t, "application/problem+json", api.Header().Get("Content-Type"))

	// Within the cap the body is read normally (here it fails validation, not size).
	small := post("/collect/events", pad(1<<10), map[string]string{"x-collect-key": fixtures.AcmeCollectKey})
	assert.NotEqual(t, http.StatusRequestEntityTooLarge, small.Code)
}

// A Transactional send carries files, so its body may be larger than another JSON body's (ADR 0397).
func TestATransactionalSendTakesABodyOfFiles(t *testing.T) {
	env := testhelper.Setup(t)
	auth := map[string]string{"Authorization": "Bearer " + env.ScopedBearer(t, apitokens.ScopeEmailsSend)}
	body := func(size int) string {
		return testhelper.JSONOf(t, &externalapi.SendTransactionalEmailInput{
			TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateWithVariablesID), Destination: "a@example.com",
			Attachments: []externalapi.EmailAttachmentInput{{Filename: "a.pdf", Content: make([]byte, size)}},
		})
	}

	largest := postJSON(t, env, "/api/emails", body(2<<20), auth)
	over := postJSON(t, env, "/api/emails", body(3<<20), auth)

	assert.Equal(t, http.StatusAccepted, largest.Code, largest.Body.String())
	assert.Equal(t, http.StatusRequestEntityTooLarge, over.Code)
}

// bodyCap is a small default cap, so the boundary tests below are exact and cheap.
const bodyCap = 4 << 10

func withSmallBodyCap() testhelper.Option {
	return testhelper.WithConfig(func(c *config.Config) { c.BodyLimits.Default = bodyCap })
}

// pingFrame is a valid JSON-RPC ping request with an empty pad.
const pingFrame = `{"jsonrpc":"2.0","id":1,"method":"ping","params":{"pad":""}}`

// pingPadToCap is the pad that makes a ping exactly bodyCap bytes long.
const pingPadToCap = bodyCap - len(pingFrame)

// jsonRPCPing is pingFrame with pad bytes in its pad.
func jsonRPCPing(pad int) string {
	return strings.Replace(pingFrame, `"pad":""`, `"pad":"`+strings.Repeat("a", pad)+`"`, 1)
}

// The SES hook relies on the global cap: an oversized notification is a 413
// problem and is refused while the body is read, before any signature check.
func TestSESHookOversizedBodyIsRejected(t *testing.T) {
	env := testhelper.Setup(t, withSmallBodyCap())
	rec := postJSON(t, env, paths.HookEndpoint.Link(fixtures.IntegrationAcmeSesIngestKey).String(), testhelper.Document(t, map[string]any{"Message": strings.Repeat("a", bodyCap)}), nil)
	assert.Equal(t, http.StatusRequestEntityTooLarge, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
}

// /mcp is read by the MCP SDK, not an ogen decoder: an oversized body must still
// come back as a 413, while a body of exactly the cap is read normally.
func TestMCPOversizedBodyIsRejected(t *testing.T) {
	env := testhelper.Setup(t, withSmallBodyCap())
	post := func(body string) *httptest.ResponseRecorder {
		return postJSON(t, env, testhelper.MCPEndpoint, body, map[string]string{
			"Accept":        "application/json, text/event-stream",
			"Authorization": "Bearer " + env.ScopedBearer(t),
		})
	}

	over := post(jsonRPCPing(pingPadToCap + 1))
	assert.Equal(t, http.StatusRequestEntityTooLarge, over.Code)
	atCap := post(jsonRPCPing(pingPadToCap))
	assert.Equal(t, http.StatusOK, atCap.Code)
}
