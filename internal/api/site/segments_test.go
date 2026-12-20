package site_test

import (
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	ht "github.com/ogen-go/ogen/http"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Site segments require a valid JWT cookie, like every other site resource.
func TestSiteSegmentsRequireAuth(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)

	_, err := c.SiteSegmentsList(t.Context(), siteapi.SiteSegmentsListParams{})
	require.Error(t, err)
}

// The Acme fixture workspace owns two seeded segments. Listing, creating,
// reading, updating and deleting are all scoped to the authenticated user's
// workspace; an unknown workspaceID resolves to 404 instead of leaking data.
func TestSiteSegmentsScopedToWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()

	// A seeded segment of the owned workspace is fetchable by id (selection by key).
	seededRes, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentActiveID)})
	require.NoError(t, err)
	assert.Equal(t, "Active subscribers", seededRes.Name)

	// Create scopes the segment to the workspace and returns the resource.
	res, err := c.SiteSegmentsCreate(ctx, &siteapi.CreateSegmentInput{
		Name:      "VIP customers",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"vip"}}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	assert.Equal(t, "VIP customers", res.Name)

	// The new segment is readable by id.
	gotRes, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: res.ID})
	require.NoError(t, err)
	assert.Equal(t, res.ID, gotRes.ID)

	// Update changes mutable fields.
	updRes, err := c.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Name: siteapi.NewOptName("VIP renamed"),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: res.ID})
	require.NoError(t, err)
	assert.Equal(t, "VIP renamed", updRes.Name)

	// An unknown / non-owned workspace workspaceID resolves to 404, not a data leak.
	_, err = c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](999999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// bodyCapture records the raw response bodies so tests can assert on the wire
// format, which the typed client cannot show (it drops unknown fields), and the path of the
// request each answers.
type bodyCapture struct {
	inner interface {
		Do(req *http.Request) (*http.Response, error)
	}
	paths  []string
	bodies []string
}

func (b *bodyCapture) Do(r *http.Request) (*http.Response, error) {
	resp, err := b.inner.Do(r)
	if err != nil {
		return nil, err
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	b.paths = append(b.paths, r.URL.Path)
	b.bodies = append(b.bodies, string(raw))
	resp.Body = io.NopCloser(strings.NewReader(string(raw)))
	return resp, nil
}

// A Segment is always a rule: responses carry no type field.
func TestSiteSegmentResponsesHaveNoType(t *testing.T) {
	env := testhelper.Setup(t)
	var capture *bodyCapture
	c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, func(inner ht.Client) ht.Client {
		capture = &bodyCapture{inner: inner}
		return capture
	})
	ctx := t.Context()

	_, err := c.SiteSegmentsGet(ctx, siteapi.SiteSegmentsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SegmentId: testhelper.EID[siteapi.EntityId](1)})
	require.NoError(t, err)
	_, err = c.SiteSegmentsList(ctx, siteapi.SiteSegmentsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)

	require.Equal(t, []string{
		"/site/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/segments/" + strconv.FormatInt(1, 10),
		"/site/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/segments",
	}, capture.paths)
	for _, body := range capture.bodies {
		assert.Contains(t, body, `"name"`)
		assert.NotContains(t, body, `"type"`)
	}
}
