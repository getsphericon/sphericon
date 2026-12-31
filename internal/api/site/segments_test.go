package site_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	// taggedVip is the Condition of the Contacts with the Tag vip.
	taggedVip = `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]}`
	// proPlan is the stored Condition of SegmentProPlan.
	proPlan = `{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}]}`
)

func TestSiteSegmentsGet(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentActiveID)}

	segment, err := john.SiteSegmentsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "Active subscribers", segment.Name)
}

func TestSiteSegmentsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewSegmentForm(t, gofakeit.New(1))
	form.Name = "VIP customers"
	form.Condition = testhelper.ConditionInput[siteapi.SegmentConditionInput](t, taggedVip)

	created, err := john.SiteSegmentsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "VIP customers", created.Name)
	condition := testhelper.JSONOf(t, &created.Condition)
	assert.JSONEq(t, taggedVip, condition)
}

func TestSiteSegmentsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Name = siteapi.NewOptName("VIP customers")
	form.Condition = siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, taggedVip))

	updated, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "VIP customers", updated.Name)
	condition := testhelper.JSONOf(t, &updated.Condition)
	assert.JSONEq(t, taggedVip, condition)
}

// A save that names only one of the two fields leaves the other as it is.
func TestSiteSegmentsRenameKeepsTheCondition(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSegmentsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentProPlanID)}
	form := fakeSegmentForm(t, gofakeit.New(1))
	form.Name = siteapi.NewOptName("Paying customers")
	form.Condition = siteapi.OptSegmentConditionInput{}

	renamed, err := john.SiteSegmentsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "Paying customers", renamed.Name)
	condition := testhelper.JSONOf(t, &renamed.Condition)
	assert.JSONEq(t, proPlan, condition)
}

func TestSiteSegmentsOfAnotherWorkspaceAreNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	t.Run("its Segment under the caller's own Workspace", func(t *testing.T) {
		params := siteapi.SiteSegmentsGetParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentGlobexID)}

		_, err := john.SiteSegmentsGet(t.Context(), params)

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})

	t.Run("the list of a Workspace the caller is no member of", func(t *testing.T) {
		params := siteapi.SiteSegmentsListParams{WorkspaceID: eid(fixtures.GlobexID)}

		_, err := john.SiteSegmentsList(t.Context(), params)

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})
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
