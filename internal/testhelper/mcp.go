package testhelper

import (
	"context"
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
// an Authorization header. Its person approves whatever a tool asks (ADR 0365). The session closes
// with the test.
func (env *TestEnv) MCPClient(t *testing.T, token string) *mcp.ClientSession {
	t.Helper()
	return env.MCPClientAsking(t, token, func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "accept"}, nil
	})
}

// MCPClientAsking is an MCP session whose person answers a question by person (ADR 0365); a nil person
// is a client that can show none.
func (env *TestEnv) MCPClientAsking(t *testing.T, token string, person func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error)) *mcp.ClientSession {
	t.Helper()
	return env.mcpSession(t, token, &mcp.ClientOptions{ElicitationHandler: person})
}

// MCPClientByHand is an MCP session that hands a question to the test and does not repeat the call,
// so that the test makes the repeat it wants.
func (env *TestEnv) MCPClientByHand(t *testing.T, token string) *mcp.ClientSession {
	t.Helper()
	return env.mcpSession(t, token, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			return &mcp.ElicitResult{Action: "cancel"}, nil
		},
		MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true},
	})
}

// mcpSession connects the MCP client with opts as the token.
func (env *TestEnv) mcpSession(t *testing.T, token string, opts *mcp.ClientOptions) *mcp.ClientSession {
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
	client := mcp.NewClient(&mcp.Implementation{Name: "sphericon-test", Version: "0"}, opts)
	session, err := client.Connect(t.Context(), transport, nil)
	require.NoError(t, err, "connect MCP client")
	t.Cleanup(func() { cleanup.Report("close the MCP session", session.Close()) })
	return session
}
