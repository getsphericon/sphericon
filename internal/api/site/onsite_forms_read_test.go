package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestOnsiteFormReadsAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	collection := fmt.Sprintf("/site/workspaces/%d/onsite-forms", fixtures.AcmeID)
	detail := fmt.Sprintf("%s/%d", collection, fixtures.OnsiteFormAcmeGraceID)

	status, listed := siteGet(t, env, fixtures.MemberMaryEmail, collection+"?page=1&pageSize=1&search=under+TEST")
	require.Equal(t, http.StatusOK, status, string(listed))
	assert.Contains(t, string(listed), "Form under test")
	assert.NotContains(t, string(listed), "Acme newsletter")
	status, record := siteGet(t, env, fixtures.MemberMaryEmail, detail)
	require.Equal(t, http.StatusOK, status, string(record))
	var form siteapi.SiteOnsiteFormDetail
	require.NoError(t, json.Unmarshal(record, &form))
	assert.Equal(t, testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID), form.ID)
	assert.Equal(t, "Form under test", form.Name)
	assert.Equal(t, siteapi.SiteOnsiteFormFormatPopup, form.Format)
	assert.Equal(t, siteapi.SiteOnsiteFormActivityStateInactive, form.ActivityState)
	assert.True(t, form.ArchivedAt.Null)
	assert.True(t, form.LiveVersion.Null)
	assert.EqualValues(t, 1, form.DraftVersion.Value)
	assert.True(t, form.Definition.Set)

	otherDetail := fmt.Sprintf("/site/workspaces/%d/onsite-forms/%d", fixtures.GlobexID, fixtures.OnsiteFormAcmeGraceID)
	status, _ = siteGet(t, env, fixtures.MemberMaryEmail, otherDetail)
	require.Equal(t, http.StatusNotFound, status)

	status, _ = siteGet(t, env, fixtures.MemberMaryEmail, otherDetail+"/review")
	require.Equal(t, http.StatusNotFound, status)
}

func TestOnsiteFormArchiveAndRestoreMoveBetweenLists(t *testing.T) {
	env := testhelper.Setup(t)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	id := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
	params := siteapi.SiteOnsiteFormsListParams{
		WorkspaceID: workspace,
		Search:      siteapi.NewOptString("Form under test"),
	}

	// test writes: archiving moves the form from the kept list while preserving its draft.
	_, err := member.SiteOnsiteFormsArchive(t.Context(), siteapi.SiteOnsiteFormsArchiveParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	kept, err := member.SiteOnsiteFormsList(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, kept.Items)

	params.Archived = siteapi.NewOptBool(true)
	archived, err := member.SiteOnsiteFormsList(t.Context(), params)
	require.NoError(t, err)
	form, found := lo.Find(archived.Items, func(form siteapi.SiteOnsiteFormListItem) bool { return form.ID == id })
	require.True(t, found)
	assert.False(t, form.ArchivedAt.Null)
	assert.EqualValues(t, 1, form.DraftVersion.Value)

	// test writes: restoring moves it back and leaves it inactive.
	_, err = member.SiteOnsiteFormsUnarchive(t.Context(), siteapi.SiteOnsiteFormsUnarchiveParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	restored, err := member.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: id})
	require.NoError(t, err)
	assert.True(t, restored.ArchivedAt.Null)
	assert.Equal(t, siteapi.SiteOnsiteFormActivityStateInactive, restored.ActivityState)
	archived, err = member.SiteOnsiteFormsList(t.Context(), params)
	require.NoError(t, err)
	assert.Empty(t, archived.Items)
}
