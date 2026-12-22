package site_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Acme fixture workspace owns two seeded segments. Listing, creating,
// reading, updating and deleting are all scoped to the authenticated user's
// workspace; an unknown workspaceID resolves to 404 instead of leaking data.
func TestSiteSegmentsScopedToWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// A seeded segment of the owned workspace is fetchable by id (selection by key).
	seededRes, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentActiveID)})
	require.NoError(t, err)
	assert.Equal(t, "Active subscribers", seededRes.Name)

	// Create scopes the segment to the workspace and returns the resource.
	res, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "VIP customers",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"vip"}}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "VIP customers", res.Name)

	// The new segment is readable by id.
	gotRes, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Update changes mutable fields.
	updRes, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Name: siteapi.NewOptName("VIP renamed"),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SegmentID: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "VIP renamed", updRes.Name)

	// An unknown / non-owned workspace workspaceID resolves to 404, not a data leak.
	_, err = c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// bodyCapture records the raw response bodies so tests can assert on the wire
// format, which the typed client cannot show (it drops unknown fields), and the path of the
// request each answers. Its two editors are passed together (options).
type bodyCapture struct {
	paths  []string
	bodies []string
}

func (b *bodyCapture) options() []siteapi.ClientOption {
	return []siteapi.ClientOption{
		siteapi.WithRequestEditor(func(_ context.Context, r *http.Request) error {
			b.paths = append(b.paths, r.URL.Path)
			return nil
		}),
		siteapi.WithResponseEditor(func(_ context.Context, resp *http.Response) error {
			raw, err := io.ReadAll(resp.Body)
			if err != nil {
				return err
			}
			b.bodies = append(b.bodies, string(raw))
			resp.Body = io.NopCloser(bytes.NewReader(raw))
			return nil
		}),
	}
}
