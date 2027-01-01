package server_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A form with a Segment audience pins the Segment's latest version at Publish (ADR 0316): an edit
// of the Segment afterwards changes nobody's view of the form, publishing again adopts it, and a
// Tag only the pinned version names stays held.
func TestOnsiteFormHoldsTheSegmentVersionItPinnedAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: the Segment's first version admits every Contact, since nobody has the Tag it names, and only it names the Tag.
	segment, err := owner.SiteSegmentsCreate(t.Context(), &siteapi.CreateSegmentInput{
		Name:      "Pinned audience",
		Condition: testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"unused","operator":"doesNotHave"}]}`),
	}, siteapi.SiteSegmentsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	editSegment := func(def string) {
		t.Helper()
		// test writes: the Segment's Condition changes after the form was published.
		_, err := owner.SiteSegmentsUpdate(t.Context(), &siteapi.SiteUpdateSegmentInput{
			Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, def)),
		}, siteapi.SiteSegmentsUpdateParams{WorkspaceID: workspace, SegmentID: segment.ID})
		require.NoError(t, err)
	}

	definition := siteapi.SiteOnsiteFormDefinition{
		Content:   signupFormDocument(false, ""),
		Audience:  siteapi.SiteOnsiteFormAudienceInSegment,
		SegmentID: siteapi.NewOptEntityID(segment.ID),
	}
	// test writes: the form is created and published against the Segment's first version.
	form, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{Name: "Members", Definition: definition},
		siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	// test writes: Publish is the moment the form pins the Segment's version.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: form.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: form.ID})
	require.NoError(t, err)

	const device = "form-pinned-device"
	// test writes: Identify binds the Visitor to a Contact the Segment's first version admits.
	err = env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
		VisitorID: device, Email: collectapi.NewOptNilEmailAddress(fixtures.ContactAliceEmail),
	})
	require.NoError(t, err)
	sees := func() bool {
		t.Helper()
		version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, form.ID)
		require.NotEmpty(t, version)
		payload, err := json.Marshal(map[string]any{"key": fixtures.AcmeCollectKey, "visitorId": device, "versions": []string{version}})
		require.NoError(t, err)
		request := httptest.NewRequestWithContext(t.Context(), http.MethodPost, applink.At(paths.Forms, "audience-grants").On(origin.Origin(env.AppURL)), bytes.NewReader(payload))
		request.Header.Set("Content-Type", "application/json")
		response := env.Serve(request)
		require.Equal(t, http.StatusOK, response.Code)
		var ids []string
		require.NoError(t, json.Unmarshal(response.Body.Bytes(), &ids))
		return len(ids) == 1 && ids[0] == string(form.ID)
	}
	deleteTag := func() error {
		// test writes: the removal the pin must hold back is the operation under test.
		return owner.SiteTagsDelete(t.Context(), siteapi.SiteTagsDeleteParams{WorkspaceID: workspace, TagID: testhelper.EID[siteapi.EntityID](fixtures.TagUnusedID)})
	}
	assert.True(t, sees(), "the first version admits the Contact")

	detail, err := owner.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: form.ID})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilVersionNumber(1), detail.Definition.Value.SegmentVersion, "the live form shows the version it pinned")

	// The Segment moves on to version 2, which names no Tag and admits nobody.
	editSegment(`{"kind":"group","combinator":"and","entries":[{"kind":"customField","key":"plan","test":{"kind":"text","operator":"eq","value":"no-such-plan"}}]}`)
	assert.True(t, sees(), "an edit of the Segment after Publish does not change who sees the form")
	refused := testhelper.SiteRefusal(t, deleteTag(), http.StatusConflict)
	// Only the form's pinned version names the Tag: the Segment's latest version does not.
	assert.Equal(t, []siteapi.SiteErrorUsedBy{{Kind: siteapi.SiteErrorUsedByKindOnsiteForm, ID: form.ID}},
		lo.Map(refused.UsedBy, func(u siteapi.SiteErrorUsedBy, _ int) siteapi.SiteErrorUsedBy {
			return siteapi.SiteErrorUsedBy{Kind: u.Kind, ID: u.ID}
		}))

	// test writes: a changed draft published again adopts the Segment's latest version.
	draft, err := owner.SiteOnsiteFormsUpdate(t.Context(), &siteapi.SiteOnsiteFormInput{
		Name: "Members", Definition: siteapi.SiteOnsiteFormDefinition{
			Content: signupFormDocument(true, ""), Audience: definition.Audience, SegmentID: definition.SegmentID,
		},
	}, siteapi.SiteOnsiteFormsUpdateParams{WorkspaceID: workspace, OnsiteFormID: form.ID})
	require.NoError(t, err)
	draftDetail, err := owner.SiteOnsiteFormsGet(t.Context(), siteapi.SiteOnsiteFormsGetParams{WorkspaceID: workspace, OnsiteFormID: form.ID})
	require.NoError(t, err)
	assert.True(t, draftDetail.Definition.Value.SegmentVersion.IsNull(), "a draft pins nothing")
	live, ok := draftDetail.LiveSegment.Get()
	require.True(t, ok, "the live version's pin is read beside the draft")
	assert.EqualValues(t, 1, live.SegmentVersion)
	// test writes: publishing the changed draft again is the operation that adopts the latest version.
	_, err = owner.SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: draft.Revision},
		siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: workspace, OnsiteFormID: form.ID})
	require.NoError(t, err)

	assert.False(t, sees(), "publishing again adopts the latest version, which admits nobody")
	require.NoError(t, deleteTag(), "the adopted version names no Tag")
}

// A form draft that names a Segment of another Workspace or one that does not exist is refused at
// the Segment field when it is saved (ADR 0316), not with a not-found at Publish.
func TestOnsiteFormDraftRefusesASegmentTheWorkspaceDoesNotHave(t *testing.T) {
	env := testhelper.Setup(t)
	workspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for name, segmentID := range map[string]int64{"another Workspace's": fixtures.SegmentGlobexID, "a missing": 999999} {
		definition := siteapi.SiteOnsiteFormDefinition{
			Content:   signupFormDocument(false, ""),
			Audience:  siteapi.SiteOnsiteFormAudienceInSegment,
			SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](segmentID)),
		}
		// test writes: saving the draft is the operation under test.
		_, err := owner.SiteOnsiteFormsCreate(t.Context(), &siteapi.SiteOnsiteFormCreateInput{Name: "Members", Definition: definition},
			siteapi.SiteOnsiteFormsCreateParams{WorkspaceID: workspace})
		refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest, name)
		assert.NotEmpty(t, refused.Fields["definition.segmentId"], name)
	}
}
