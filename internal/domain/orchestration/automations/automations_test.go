package automations_test

import (
	"context"
	"encoding/json"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations/automationsuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep/steptest"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// A step is stored with its id, its kind and its kind's fields, a tag name and a Telegram step's
// image trimmed, an SMS step's link tracking only when it is off and an email step's document only
// when one is written.
func TestStoredStepsKeepTheIDAndTheFieldsOfEachStepKind(t *testing.T) {
	def := automations.StoredSteps(automationstep.Path{ID: steptest.ID("p"), Steps: []automationstep.Step{
		{ID: steptest.ID("a"), Payload: automationstep.Email{Subject: "Hi", Body: "b", Doc: json.RawMessage{}}},
		{ID: steptest.ID("b"), Payload: automationstep.Wait{Seconds: 30}},
		{ID: steptest.ID("c"), Payload: automationstep.ApplyTag{Tag: "  vip "}},
		{ID: steptest.ID("d"), Payload: automationstep.RemoveTag{Tag: "old"}},
		{ID: steptest.ID("e"), Payload: automationstep.SMS{Text: "Hi", LinkTracking: new(true)}},
		{ID: steptest.ID("f"), Payload: automationstep.HTTP{Name: "notify", Body: "{}", URL: "sealed", ClearSecret: true}},
	}})
	stored := testhelper.Document(t, def)
	assert.JSONEq(t, steptest.Doc(`{"id":"p","steps":[
		{"id":"a","type":"email","subject":"Hi","body":"b"},
		{"id":"b","type":"wait","seconds":30},
		{"id":"c","type":"apply_tag","tag":"vip"},
		{"id":"d","type":"remove_tag","tag":"old"},
		{"id":"e","type":"sms","text":"Hi"},
		{"id":"f","type":"http","name":"notify","url":"sealed","body":"{}"}
	]}`), stored)

	none := automations.StoredSteps(automationstep.Path{ID: steptest.ID("p")})
	assert.Equal(t, []automationstep.Step{}, none.Steps, "no steps are an empty list, never null")
}

// An email step's body is stored byte for byte, never sanitized (ADR 0118).
func TestStoredStepsKeepAnEmailStepBodyAsWritten(t *testing.T) {
	def := automations.StoredSteps(automationstep.Path{ID: steptest.ID("p"), Steps: []automationstep.Step{
		{ID: steptest.ID("a"), Payload: automationstep.Email{Subject: "Hi", Body: `<p onclick="track()">Hi {{ first_name }}</p><form action="https://example.com/s"></form>`}},
	}})
	stored := testhelper.Document(t, def)
	assert.JSONEq(t, steptest.Doc(`{"id":"p","steps":[{"id":"a","type":"email","subject":"Hi","body":"<p onclick=\"track()\">Hi {{ first_name }}</p><form action=\"https://example.com/s\"></form>"}]}`), stored)
}

func TestCreateStoresAnInactiveAutomationWithEncodedSteps(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()

	// test writes: the Create under test: the draft it stores, its steps encoded and its status
	a, err := m.Create(ctx, scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{
		Name: "Onboarding", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signup"}},
		Steps: steps(automationstep.ApplyTag{Tag: " new "}, automationstep.Wait{Seconds: 5}),
	})
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateInactive, a.ActivityState)
	assert.EqualValues(t, fixtures.AcmeID, a.WorkspaceID)
	createdSteps := draftSteps(t, a)
	assert.Equal(t, []automationstep.Payload{automationstep.ApplyTag{Tag: "new"}, automationstep.Wait{Seconds: 5}}, createdSteps)
	live, draft := versioneddefinition.LiveAndDraft(a)
	assert.Nil(t, live, "nothing is live until it is published")
	assert.Equal(t, "signup", draft.TriggerAction)

	// test writes: the Create under test: a draft with no steps
	bare, err := m.Create(ctx, scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{Name: "No steps", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "x"}}})
	require.NoError(t, err)
	bareSteps := draftSteps(t, bare)
	assert.Empty(t, bareSteps)
}

// automationNames are the names of Acme's Automations.
func automationNames(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	names, err := scoped.New(env.DB, fixtures.AcmeID).Automation().Query().Select(automation.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return names
}

func TestInvalidStepsAreRefusedAndNothingIsStored(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	before := automationNames(t, env)
	welcomeBefore, err := m.Get(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	stepsBefore := draftSteps(t, welcomeBefore)

	id := automationstep.MustParseID("0f6b8d1e-6c2a-4a55-8f7e-3c1d2b4a5e61")
	one := func(p automationstep.Payload) *automationstep.Path {
		path := automationstep.Root(automationstep.Step{ID: id, Payload: p})
		return &path
	}
	// Each refusal names the Step by its id and kind (ADR 0122).
	for name, c := range map[string]struct {
		refused *automationstep.Path
		names   string
	}{
		"no kind":             {refused: &automationstep.Path{Steps: []automationstep.Step{{}}}},
		"negative wait":       {one(automationstep.Wait{Seconds: -1}), "step " + id.String() + " (wait)"},
		"apply_tag blank tag": {one(automationstep.ApplyTag{Tag: "  "}), "step " + id.String() + " (apply_tag)"},
		"remove_tag no tag":   {one(automationstep.RemoveTag{}), "step " + id.String() + " (remove_tag)"},
		"duplicate id": {
			&automationstep.Path{Steps: []automationstep.Step{{ID: id, Payload: automationstep.Wait{}}, {ID: id, Payload: automationstep.ApplyTag{Tag: "vip"}}}},
			"step " + id.String() + " (apply_tag)",
		},
	} {
		// test writes: the Create under test: it refuses an invalid step and stores nothing
		_, err := m.Create(ctx, scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{Name: "x", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "y"}}, Steps: c.refused})
		require.ErrorIs(t, err, automations.ErrInvalidStep, name)
		require.ErrorContains(t, err, c.names, name)

		_, err = m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)), Steps: c.refused})
		require.ErrorIs(t, err, automations.ErrInvalidStep, "update: "+name)
	}

	after := automationNames(t, env)
	assert.ElementsMatch(t, before, after, "nothing was stored")
	welcome, err := m.Get(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	stepsAfter := draftSteps(t, welcome)
	assert.Equal(t, stepsBefore, stepsAfter, "a refused update leaves the steps as they were")
}

func TestListIsAscendingByIDWithinTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	page, err := testhelper.Module[*automations.Module](env).List(t.Context(), scoped.New(env.DB, fixtures.AcmeID), pagination.Params{Page: 1, PageSize: 100}, automations.ListFilter{})
	require.NoError(t, err)
	// weak assert: Acme is shared, so its total is not pinned (rule 11); two items are what the order is checked over
	require.Greater(t, page.TotalItems, 1)
	for _, a := range page.Items {
		assert.EqualValues(t, fixtures.AcmeID, a.Automation.WorkspaceID, "another tenant's automation leaked")
	}
	ids := lo.Map(page.Items, func(a automations.Listed, _ int) int64 { return a.Automation.ID })
	assert.IsIncreasing(t, ids, "ascending by id")
}

func TestUpdateChangesOnlyWhatIsGivenAndKeepsTheStatus(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	before, err := m.Get(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)

	renamed, err := m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), before.ID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), before.ID)), Name: new("Renamed"), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "new.trigger"}}})
	require.NoError(t, err)
	assert.Equal(t, "Renamed", renamed.Name)
	_, draft := versioneddefinition.LiveAndDraft(renamed)
	assert.Equal(t, "new.trigger", draft.TriggerAction)
	stepsBefore := draftSteps(t, before)
	stepsAfter := draftSteps(t, renamed)
	assert.Equal(t, stepsBefore, stepsAfter, "steps untouched when not given")
	assert.Equal(t, before.ActivityState, renamed.ActivityState)

	resteps, err := m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), before.ID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), before.ID)), Steps: steps(automationstep.Wait{Seconds: 1})})
	require.NoError(t, err)
	restepped := draftSteps(t, resteps)
	assert.Equal(t, []automationstep.Payload{automationstep.Wait{Seconds: 1}}, restepped)
}

func TestPublishAndDeactivateFlipTheStatus(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()

	off, err := m.Deactivate(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateInactive, off.Automation.ActivityState)
	on, err := m.Publish(ctx, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID, testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationWelcomeSeriesID))
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, on.ActivityState)

	stored, err := env.Unscoped.Automation.Get(ctx, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, stored.ActivityState)
}

// An Automation is archived, never deleted (ADR 0100): a never-published one too. It is still read
// by id, and archiving it again changes nothing.
func TestArchiveKeepsANeverPublishedAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)

	archived, err := m.Archive(ctx, s, fixtures.AutomationWinBackID)
	require.NoError(t, err)
	again, err := m.Archive(ctx, s, fixtures.AutomationWinBackID)
	require.NoError(t, err)
	kept, err := m.Get(ctx, s, fixtures.AutomationWinBackID)
	require.NoError(t, err)

	assert.NotNil(t, archived.ArchivedAt)
	assert.Equal(t, archived.ArchivedAt, again.ArchivedAt, "archiving twice")
	assert.Equal(t, archived.ArchivedAt, kept.ArchivedAt)
}

// Every operation is workspace-scoped: another tenant's id is "not found" and the
// row is untouched.
func TestOperationsNeverReachAnotherWorkspacesAutomation(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	foreign := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationGlobexID)

	_, err := m.Get(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID)
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Update(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), foreign.ID)), Name: new("hijacked")})
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Publish(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID, testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), foreign.ID))
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Deactivate(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID)
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Revert(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID, new(testhelper.AutomationRevisionIn(ctx, t, scoped.New(env.DB, fixtures.AcmeID), foreign.ID)))
	require.ErrorIs(t, err, automations.ErrNotFound)
	_, err = m.Archive(ctx, scoped.New(env.DB, fixtures.AcmeID), foreign.ID)
	require.ErrorIs(t, err, automations.ErrNotFound)

	_, err = m.Get(ctx, scoped.New(env.DB, fixtures.AcmeID), 999999)
	require.ErrorIs(t, err, automations.ErrNotFound, "an unknown id")

	stored, err := env.Unscoped.Automation.Get(ctx, foreign.ID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.AutomationGlobexName, stored.Name)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

// An archived Automation is read-only until it is unarchived (ADR 0100): Publish and Deactivate
// are refused as archived (409), and change nothing.
func TestAnArchivedAutomationIsNeitherPublishedNorDeactivated(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	_, err := m.Archive(ctx, acme, fixtures.AutomationNotifySlackID)
	require.NoError(t, err)
	before, err := m.Get(ctx, acme, fixtures.AutomationNotifySlackID)
	require.NoError(t, err)

	_, err = m.Publish(ctx, acme, fixtures.AutomationNotifySlackID, testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationNotifySlackID))
	require.ErrorIs(t, err, automations.ErrArchived)
	_, err = m.Deactivate(ctx, acme, fixtures.AutomationNotifySlackID)
	require.ErrorIs(t, err, automations.ErrArchived)

	after, err := m.Get(ctx, acme, fixtures.AutomationNotifySlackID)
	require.NoError(t, err)
	assert.Equal(t, before.ActivityState, after.ActivityState)
}

// UsingTag names the kept Automations whose live version or draft applies or removes the Tag
// (spec #767, "In use"): a draft that names it keeps it, an archived Automation does not.
func TestUsingTagCountsTheLiveVersionAndTheDraftOfKeptAutomations(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	using := func() []string {
		t.Helper()
		got, err := testhelper.UnderWorkspaceLock(t, env.Bus, acme, func(l *scoped.WorkspaceLocked) ([]*ent.Automation, error) {
			return automationsuse.New().UsingTag(ctx, l, fixtures.TagVipName)
		})
		require.NoError(t, err)
		return lo.Map(got, func(a *ent.Automation, _ int) string { return a.Name })
	}

	live := using()
	assert.Equal(t, []string{fixtures.AutomationTagOnEngagementName}, live, "its live version removes the Tag")

	tagging := steps(automationstep.ApplyTag{Tag: fixtures.TagVipName})
	_, err := m.Update(ctx, acme, fixtures.AutomationWinBackID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationWinBackID)), Steps: tagging})
	require.NoError(t, err)
	drafted := using()
	assert.ElementsMatch(t, []string{fixtures.AutomationWinBackName, fixtures.AutomationTagOnEngagementName}, drafted, "a draft names it too")

	require.NoError(t, acme.Automation().Archive(ctx, fixtures.AutomationTagOnEngagementID, time.Now()))
	archived := using()
	assert.Equal(t, []string{fixtures.AutomationWinBackName}, archived, "an archived Automation uses nothing")
}

// emailVia is an email step sending through the Integration id names, nil for the default.
func emailVia(id *int64) automationstep.Email {
	return automationstep.Email{Subject: "Hi", Doc: paragraph("Hello"), IntegrationID: id}
}

// paragraph is an email document of one paragraph holding text: what a step is written as
// (ADR 0040), its body rendered by the save.
func paragraph(text string) json.RawMessage {
	return json.RawMessage(testhelper.ParagraphBlocks(text))
}

func TestEachEmailStepSavesTheIntegrationItSendsThrough(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	mailgun, smtp := int64(fixtures.IntegrationAcmeMailgunID), int64(fixtures.IntegrationAcmeDefaultID)

	// test writes: the Create under test: each email step saves the Integration it sends through
	a, err := m.Create(ctx, acme, automations.CreateInput{
		Name: "Onboarding", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signup"}},
		Steps: steps(emailVia(&mailgun), automationstep.Wait{Seconds: 60}, emailVia(nil)),
	})
	require.NoError(t, err)
	created := draftIntegrations(t, a)

	renamed, err := m.Update(ctx, acme, a.ID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, a.ID)), Name: new("Renamed")})
	require.NoError(t, err)
	kept := draftIntegrations(t, renamed)

	moved, err := m.Update(ctx, acme, a.ID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, a.ID)), Steps: steps(emailVia(nil), emailVia(&smtp))})
	require.NoError(t, err)
	rewritten := draftIntegrations(t, moved)

	assert.Equal(t, []*int64{&mailgun, nil, nil}, created, "each email step keeps its own; the wait names none")
	assert.Equal(t, created, kept, "an update that leaves the steps alone keeps them")
	assert.Equal(t, []*int64{nil, &smtp}, rewritten)
}

func TestAnAutomationRefusesAStepIntegrationThatIsMissingOrArchived(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	before := automationNames(t, env)

	for name, id := range map[string]int64{"unknown": 999999, "archived": fixtures.IntegrationAcmeArchivedID} {
		sending := steps(emailVia(nil), emailVia(&id))
		// test writes: the Create under test: it refuses a step whose Integration is missing or archived
		_, err := m.Create(ctx, acme, automations.CreateInput{Name: "X", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signup"}}, Steps: sending})
		require.ErrorIs(t, err, automations.ErrIntegrationNotFound, name)

		_, err = m.Update(ctx, acme, fixtures.AutomationWelcomeSeriesID, automations.UpdateInput{Revision: new(testhelper.AutomationRevisionIn(ctx, t, acme, fixtures.AutomationWelcomeSeriesID)), Steps: sending})
		require.ErrorIs(t, err, automations.ErrIntegrationNotFound, name)
	}
	after := automationNames(t, env)
	assert.Equal(t, before, after, "a refused save stores nothing")
}

// stepIntegrations is the Integration each step of the version names, nil for none.
func stepIntegrations(v *ent.AutomationVersion) []*int64 {
	out := []*int64{}
	for _, st := range automationstep.All(v.Steps) {
		out = append(out, st.Integration())
	}
	return out
}

// draftIntegrations is the Integration each step of the Automation's draft names, nil for none.
func draftIntegrations(t *testing.T, a *ent.Automation) []*int64 {
	t.Helper()
	_, draft := versioneddefinition.LiveAndDraft(a)
	require.NotNil(t, draft)
	return stepIntegrations(draft)
}

// Saving an Automation reads the Brand kit only for an email step with no style of its own.
func TestSavingAnAutomationReadsTheBrandKitOnlyForAStepWithoutStyle(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	var mu sync.Mutex
	kitReads := 0
	env.DB.Intercept(ent.InterceptFunc(func(next ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(ctx context.Context, q ent.Query) (ent.Value, error) {
			if _, ok := q.(*ent.BrandKitQuery); ok {
				mu.Lock()
				kitReads++
				mu.Unlock()
			}
			return next.Query(ctx, q)
		})
	}))
	save := func(email automationstep.Email) int {
		mu.Lock()
		kitReads = 0
		mu.Unlock()
		acme := scoped.New(env.DB, fixtures.AcmeID)
		_, err := m.Update(t.Context(), acme, fixtures.AutomationWelcomeSeriesID, automations.UpdateInput{
			Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, acme, fixtures.AutomationWelcomeSeriesID)), Steps: steps(email),
		})
		require.NoError(t, err)
		mu.Lock()
		defer mu.Unlock()
		return kitReads
	}

	own := emailVia(nil)
	own.Style = &emailblocks.Style{
		BackgroundColor: "#ffffff", TextColor: "#111111", AccentColor: "#0055ff", ButtonTextColor: "#ffffff",
		HeadingFont: "Arial, sans-serif", BodyFont: "Arial, sans-serif", ButtonRadius: 4,
	}
	// First the step without a style: once saved, a step keeps the style it stored.
	assert.Positive(t, save(emailVia(nil)), "a step without one takes the Brand kit's")
	assert.Zero(t, save(own), "a step with its own style needs no Brand kit")
}
