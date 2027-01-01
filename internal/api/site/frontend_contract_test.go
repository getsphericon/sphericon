//go:build frontend_contract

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

// Run by check:frontend-contract where both Go and the frontend dependencies are installed.
// Replay only synthetic data. Keep the actual bytes, including an empty body, and no cookies.
func TestSiteFrontendContract(t *testing.T) {
	env := testhelper.Setup(t)
	type exchange struct {
		Method, Path, Body string
		Headers            map[string]string
		Status             int
	}
	var samples []exchange
	var method, path string
	client := env.SiteActorVia(t, fixtures.AdminAliceEmail,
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
			headers := make(map[string]string)
			for _, key := range []string{"Content-Type", "Content-Disposition"} {
				if value := res.Header.Get(key); value != "" {
					headers[key] = value
				}
			}
			samples = append(samples, exchange{
				Method: method, Path: path, Headers: headers, Body: string(body), Status: res.StatusCode,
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

	// The first Segment by ID has an attribute Condition with a nested presence test.
	workspaceID := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	_, err = client.SiteSegmentsList(t.Context(), siteapi.SiteSegmentsListParams{
		WorkspaceID: workspaceID, PageSize: siteapi.NewOptInt32(1),
	})
	require.NoError(t, err)

	contactID := testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)
	_, err = client.SiteContactDataExportsCreate(t.Context(), siteapi.SiteContactDataExportsCreateParams{
		WorkspaceID: workspaceID, ContactID: contactID,
	})
	require.NoError(t, err)

	input, err := json.Marshal(samples)
	require.NoError(t, err)
	cmd := exec.CommandContext(t.Context(), "node", "../../../mise/scripts/check-frontend-responses.ts", string(workspaceID), string(contactID))
	cmd.Stdin = bytes.NewReader(input)
	output, err := cmd.CombinedOutput()
	require.NoError(t, err, "%s", output)
}

func createTopic(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteCreatedTopic, error) {
	t.Helper()
	// test writes: the callers check the Topic this creates, or the refusal of its name
	return c.SiteTopicsCreate(t.Context(), &siteapi.SiteCreateTopicInput{Name: siteapi.Name(name)},
		siteapi.SiteTopicsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}
