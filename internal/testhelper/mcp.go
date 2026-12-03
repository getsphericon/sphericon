package testhelper

import (
	"net/http"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
)

// MCPEndpoint is the in-memory URL of the MCP surface (the host is a placeholder;
// requests never leave the process).
const MCPEndpoint = "http://local/mcp"

// MCPClient connects the official go-sdk MCP client to /mcp over the in-memory
// app (no socket) and returns the live session. An empty token connects without
// an Authorization header. The session closes with the test.
func (env *TestEnv) MCPClient(t *testing.T, token string) *mcp.ClientSession {
	t.Helper()
	headers := map[string]string{}
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
	transport := &mcp.StreamableClientTransport{
		Endpoint:             MCPEndpoint,
		HTTPClient:           &http.Client{Transport: injectClient{handler: env.Server, headers: headers}},
		DisableStandaloneSSE: true,
		MaxRetries:           -1,
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "sphericon-test", Version: "0"}, nil)
	session, err := client.Connect(t.Context(), transport, nil)
	require.NoError(t, err, "connect MCP client")
	t.Cleanup(func() { cleanup.Report("close the MCP session", session.Close()) })
	return session
}
