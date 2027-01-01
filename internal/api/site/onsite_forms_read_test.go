package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestOnsiteFormReadsAreWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	collection := sitelinks.OnsiteFormsList(testhelper.ID(fixtures.AcmeID))
	detail := sitelinks.OnsiteFormsGet(testhelper.ID(fixtures.AcmeID), testhelper.ID(fixtures.OnsiteFormAcmeGraceID)).String()

	status, listed := siteGet(t, env, fixtures.MemberMaryEmail, collection.With(url.Values{"page": {"1"}, "pageSize": {"1"}, "search": {"under TEST"}}).String())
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

	otherDetail := sitelinks.OnsiteFormsGet(testhelper.ID(fixtures.GlobexID), testhelper.ID(fixtures.OnsiteFormAcmeGraceID)).String()
	status, _ = siteGet(t, env, fixtures.MemberMaryEmail, otherDetail)
	require.Equal(t, http.StatusNotFound, status)

	status, _ = siteGet(t, env, fixtures.MemberMaryEmail, sitelinks.OnsiteFormsReview(testhelper.ID(fixtures.GlobexID), testhelper.ID(fixtures.OnsiteFormAcmeGraceID)).String())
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

func TestOnsiteFormListTellsBannersFromFormsAndOrdersByPriority(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	banner := onsiteFormDocument(t, `{"type":"Heading","props":{"id":"headline","text":"Sale"}}`, "")
	signup := onsiteFormDocument(t, `{"type":"Email","props":{"id":"email","label":"Email"}},
		{"type":"Button","props":{"id":"submit","label":"Join","action":"submit"}}`,
		`{"type":"Heading","props":{"id":"thanks","text":"Thanks"}}`)
	create := func(name string, content jx.Raw, priority siteapi.SiteOnsiteFormPriority) *siteapi.SiteOnsiteFormResource {
		// test writes: the list is read over forms of both purposes and every priority.
		form, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{
			Name:   siteapi.Name(name),
			Format: siteapi.NewOptSiteOnsiteFormFormat(siteapi.SiteOnsiteFormFormatBar),
			Definition: siteapi.SiteOnsiteFormDefinition{
				Content: content, Audience: siteapi.SiteOnsiteFormAudienceEveryone,
				Priority: siteapi.NewOptSiteOnsiteFormPriority(priority),
			},
		}, siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
		require.NoError(t, err)
		return form
	}
	low := create("Listed low banner", banner, siteapi.SiteOnsiteFormPriorityLow)
	create("Listed high form", signup, siteapi.SiteOnsiteFormPriorityHigh)
	create("Listed normal form", signup, siteapi.SiteOnsiteFormPriorityNormal)
	live := create("Listed high banner", banner, siteapi.SiteOnsiteFormPriorityHigh)

	// A published form is listed as its live version, whatever its draft has become.
	// test writes: the banner goes live and its draft then turns into a low-priority form.
	published, err := owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: live.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: live.ID})
	require.NoError(t, err)
	_, err = owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: siteapi.Name(published.Name),
		Definition: siteapi.SiteOnsiteFormDefinition{
			Content: signup, Audience: siteapi.SiteOnsiteFormAudienceEveryone,
			Priority: siteapi.NewOptSiteOnsiteFormPriority(siteapi.SiteOnsiteFormPriorityLow),
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: live.ID})
	require.NoError(t, err)

	// Every page holds one form, so the filter and the order are read over all of them.
	names := func(params siteapi.SiteOnsiteFormsListParams) []string {
		params.WorkspaceID, params.Search = workspace, siteapi.NewOptString("Listed")
		params.PageSize = siteapi.NewOptInt32(1)
		var listed []string
		for page := int32(1); ; page++ {
			params.Page = siteapi.NewOptInt32(page)
			got, err := owner.SiteOnsiteFormsList(t.Context(), params)
			require.NoError(t, err)
			for _, item := range got.Items {
				listed = append(listed, item.Name)
			}
			if len(got.Items) == 0 {
				return listed
			}
		}
	}
	byPriority := siteapi.NewOptSiteOnsiteFormsSort(siteapi.SiteOnsiteFormsSortPriority)
	assert.Equal(t, []string{"Listed high banner", "Listed high form", "Listed normal form", "Listed low banner"},
		names(siteapi.SiteOnsiteFormsListParams{Sort: byPriority}))
	assert.Equal(t, []string{"Listed low banner", "Listed normal form", "Listed high banner", "Listed high form"},
		names(siteapi.SiteOnsiteFormsListParams{Sort: byPriority, Direction: siteapi.NewOptSortDirection(siteapi.SortDirectionAsc)}))
	assert.Equal(t, []string{"Listed high banner", "Listed low banner"},
		names(siteapi.SiteOnsiteFormsListParams{Purpose: []siteapi.SiteOnsiteFormPurpose{siteapi.SiteOnsiteFormPurposeNotice}}))
	assert.Equal(t, []string{"Listed normal form", "Listed high form"},
		names(siteapi.SiteOnsiteFormsListParams{Purpose: []siteapi.SiteOnsiteFormPurpose{siteapi.SiteOnsiteFormPurposeCapture}}))

	detail, err := owner.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: low.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteOnsiteFormPurposeNotice, detail.Purpose)
}

func onsiteFormDocument(t *testing.T, capture, success string) jx.Raw {
	t.Helper()
	return jx.Raw(testhelper.Document(t, map[string]any{
		"root": map[string]any{"props": map[string]any{
			"theme":   map[string]any{"background": "#ffffff", "text": "#172b4d", "accent": "#1459c7", "accentText": "#ffffff"},
			"capture": json.RawMessage("[" + capture + "]"),
			"success": json.RawMessage("[" + success + "]"),
		}},
		"content": []any{},
	}))
}
