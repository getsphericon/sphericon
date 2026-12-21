package site_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/samber/lo"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestSiteTopicWriteResponses(t *testing.T) {
	env := testhelper.Setup(t)
	var status int
	var body []byte
	c := env.SiteActorVia(t, fixtures.MemberMaryEmail, siteapi.WithResponseEditor(
		func(_ context.Context, res *http.Response) error {
			var err error
			status = res.StatusCode
			body, err = io.ReadAll(res.Body)
			res.Body = io.NopCloser(bytes.NewReader(body))
			return err
		},
	))

	// test writes: the create and rename are the operations under test
	created, err := createTopic(t, c, "Receipts")
	require.NoError(t, err)
	assert.Equal(t, http.StatusCreated, status)
	want, err := json.Marshal(map[string]siteapi.EntityID{"id": created.ID})
	require.NoError(t, err)
	assert.JSONEq(t, string(want), string(body))

	err = c.SiteTopicsUpdate(t.Context(),
		&siteapi.SiteUpdateTopicInput{Name: "Invoices"},
		topicParams(testhelper.Key(created.ID)))
	require.NoError(t, err)
	assert.Equal(t, http.StatusNoContent, status)
	assert.Empty(t, body)
}

func TestSiteTopicWritesRequireAName(t *testing.T) {
	env := testhelper.Setup(t)
	params := topicParams(fixtures.TopicPromotionsID)
	for _, body := range []string{`{}`, `{"name":"   "}`} {
		c := env.SiteActorVia(t, fixtures.OwnerJohnEmail, siteapi.WithRequestEditor(testhelper.RawBody(body)))

		// test writes: both writes must refuse a missing or blank name, leaving the stored name unchanged
		_, err := c.SiteTopicsCreate(t.Context(), &siteapi.SiteCreateTopicInput{Name: "Placeholder"},
			siteapi.SiteTopicsCreateParams{WorkspaceID: params.WorkspaceID})
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)

		err = c.SiteTopicsUpdate(t.Context(), &siteapi.SiteUpdateTopicInput{Name: "Placeholder"}, params)
		testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	}
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	list, err := c.SiteTopicsList(t.Context(), siteapi.SiteTopicsListParams{WorkspaceID: params.WorkspaceID})
	require.NoError(t, err)
	row, found := lo.Find(list.Items, func(row siteapi.SiteTopicResource) bool { return row.ID == params.TopicID })
	require.True(t, found)
	assert.Equal(t, fixtures.TopicPromotionsName, row.Name)
}
