package mcpserver_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The batch tools stop by the time of the /mcp request, as the operations on /api do: with no more
// than the time kept for the answer, no item is started.
func TestABatchToolSaysWhichItemsToSendAgain(t *testing.T) {
	env := testhelper.Setup(t)
	call := func(token, params string) string {
		// Less than batch.Reserve, so the items have no time at all.
		ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
		defer cancel()
		req := httptest.NewRequestWithContext(ctx, http.MethodPost, "/mcp", strings.NewReader(testhelper.Document(t, map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": json.RawMessage(params)})))
		req.Header.Set("Authorization", "Bearer "+token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json, text/event-stream")
		return env.Serve(req).Body.String()
	}

	contacts := call(env.ScopedBearer(t, apitokens.ScopeContactsWrite), `{"name":"contacts_upsert_batch","arguments":{"contacts":[{"subjectId":"mcp-1"}]}}`)
	recorded := call(env.ScopedBearer(t, apitokens.ScopeEventsWrite), `{"name":"events_record","arguments":{"events":[{"subjectId":"mcp-2","action":"signed_up"}]}}`)

	assert.Contains(t, contacts, "not_processed")
	assert.Contains(t, recorded, "not_processed")
}
