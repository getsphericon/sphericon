//go:build console_contract

package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"os/exec"
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Run by check:console-contract where both Go and the console dependencies are installed.
// Replay only synthetic data. Keep the actual bytes, including an empty body, and no cookies.
func TestSiteConsoleContract(t *testing.T) {
	env := testhelper.Setup(t)
	type exchange struct {
		Method, Path, ContentType, Body string
		Status                          int
	}
	var samples []exchange
	var method, path string
	client := env.SiteActorVia(t, fixtures.MemberMaryEmail,
		siteapi.WithRequestEditor(func(_ context.Context, req *http.Request) error {
			method, path = req.Method, req.URL.RequestURI()
			return nil
		}),
		siteapi.WithResponseEditor(func(_ context.Context, res *http.Response) error {
			body, err := io.ReadAll(res.Body)
			if err != nil {
				return err
			}
			res.Body = io.NopCloser(bytes.NewReader(body))
			samples = append(samples, exchange{
				Method: method, Path: path, ContentType: res.Header.Get("Content-Type"),
				Body: string(body), Status: res.StatusCode,
			})
			return nil
		}),
	)
	created, err := createTopic(t, client, "Receipts")
	require.NoError(t, err)
	_, err = createTopic(t, client, "Receipts")
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	err = client.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: "Invoices"}, topicParams(testhelper.Key(created.ID)))
	require.NoError(t, err)

	input, err := json.Marshal(samples)
	require.NoError(t, err)
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	cmd := exec.CommandContext(t.Context(), "node", "../../../mise/scripts/check-console-responses.ts", string(workspaceID))
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}
