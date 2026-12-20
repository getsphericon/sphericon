package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/hook"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestInstanceActivityRecordsAutomationCreatedWithAnUnpublishedDraft(t *testing.T) {
	env := testhelper.Setup(t)
	author := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const action = "instance_activity.automation_created"

	input := &siteapi.CreateAutomationInput{Name: "First draft", Trigger: testhelper.SiteTrigger("order.placed")}
	params := siteapi.SiteAutomationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	failDraft := true
	env.DB.Use(hook.If(hook.FixedError(errors.New("failed to write the initial draft")), func(_ context.Context, m ent.Mutation) bool {
		return failDraft && m.Type() == ent.TypeAutomationVersion && m.Op().Is(ent.OpCreate)
	}))
	_, err := author.SiteAutomationsCreate(t.Context(), input, params)
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	afterRollback := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, action)
	assert.Empty(t, afterRollback)

	failDraft = false
	draft, err := author.SiteAutomationsCreate(t.Context(), input, params)
	require.NoError(t, err)
	require.True(t, draft.Live.IsNull())

	record := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, action)
	requireInternalContact(t, reader, fixtures.ActivityDestinationID, &record)
	assert.True(t, record.Email.IsNull())
	assert.Equal(t, draft.CreatedAt, record.OccurredAt)
	assert.Equal(t, strconv.Quote(strconv.FormatInt(testhelper.Key(draft.ID), 10)), string(record.Properties.Value["automationId"]))
	source := activitySourceWorkspace(t, &record)
	assert.Equal(t, strconv.FormatInt(fixtures.AcmeID, 10), source)

	selection := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"instanceActivity","action":"instance_activity.automation_created"},"operator":"atLeast","times":1}]}`)
	count, err := reader.SiteSegmentsPreview(t.Context(), &siteapi.SitePreviewSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(selection),
	}, siteapi.SiteSegmentsPreviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.ActivityDestinationID)})
	require.NoError(t, err)
	assert.Equal(t, int32(1), count.Count)

	inSource := env.ActivityEvents(t, author, fixtures.AcmeID, action)
	assert.Empty(t, inSource)
}

func TestInstanceActivityRecordsEachSuccessfulAutomationPublish(t *testing.T) {
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	author := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const action = "instance_activity.automation_published"

	draft, err := author.SiteAutomationsCreate(t.Context(), &siteapi.CreateAutomationInput{
		Name: "Order workflow", Trigger: testhelper.SiteTrigger("order.placed"),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	publish := func(revision siteapi.Revision) *siteapi.SiteAutomationResource {
		t.Helper()
		res, err := author.SiteAutomationsPublish(t.Context(), &siteapi.RevisionInput{Revision: revision},
			siteapi.SiteAutomationsPublishParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: draft.ID})
		require.NoError(t, err)
		return res
	}

	firstAt := clock.Now()
	first := publish(draft.Revision)
	require.Equal(t, draft.Draft.Value, first.Live.Value)
	off, err := author.SiteAutomationsDeactivate(t.Context(), siteapi.SiteAutomationsDeactivateParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: draft.ID,
	})
	require.NoError(t, err)
	clock.Advance(time.Minute)
	resumedAt := clock.Now()
	resumed := publish(off.Revision)
	assert.Equal(t, siteapi.AutomationActivityStateActive, resumed.ActivityState)
	assert.Equal(t, first.Live.Value, resumed.Live.Value)

	clock.Advance(time.Minute)
	unchanged := publish(resumed.Revision)
	assert.Equal(t, resumed.Revision, unchanged.Revision)

	edited, err := author.SiteAutomationsUpdate(t.Context(), &siteapi.SiteUpdateAutomationInput{
		Trigger: siteapi.NewOptAutomationTriggerInput(testhelper.SiteTrigger("order.completed")),
	}, siteapi.SiteAutomationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), AutomationId: draft.ID})
	require.NoError(t, err)
	clock.Advance(time.Minute)
	newestAt := clock.Now()
	newest := publish(edited.Revision)
	assert.Equal(t, edited.Draft.Value, newest.Live.Value)

	type occurrence struct {
		at        time.Time
		wasActive bool
	}
	records := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, action)
	occurrences := make([]occurrence, 0, len(records))
	automationID := strconv.Quote(strconv.FormatInt(testhelper.Key(draft.ID), 10))
	workspaceID := strconv.FormatInt(fixtures.AcmeID, 10)
	for _, record := range records {
		var wasActive *bool
		err := json.Unmarshal(record.Properties.Value["wasActive"], &wasActive)
		require.NoError(t, err)
		require.NotNil(t, wasActive)
		source := activitySourceWorkspace(t, &record)
		assert.Equal(t, workspaceID, source)
		assert.Equal(t, automationID, string(record.Properties.Value["automationId"]))
		assert.Empty(t, record.SubjectId)
		at := time.Time(record.OccurredAt).UTC()
		occurrences = append(occurrences, occurrence{at, *wasActive})
	}
	assert.ElementsMatch(t, []occurrence{
		{firstAt, false},
		{resumedAt, false},
		{newestAt, true},
	}, occurrences)
}
