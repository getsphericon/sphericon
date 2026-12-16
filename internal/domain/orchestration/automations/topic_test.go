package automations_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

// The Topic of an Automation (ADR 0276) is written at once, outside its versions, and fixed once a
// marketing message of the Automation was sent.

func setTopic(t *testing.T, env *testhelper.TestEnv, id int64, topic patch.Field[int64]) error {
	t.Helper()
	s := env.DB.Scoped(fixtures.AcmeID)
	// test writes: the Update under test: the Topic is the one field it changes
	_, err := testhelper.Module[*automations.Module](env).Update(t.Context(), s, id, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(t.Context(), t, s, id)), Topic: topic,
	})
	return err
}

func topicOf(t *testing.T, env *testhelper.TestEnv, id int64) *int64 {
	t.Helper()
	return env.Unscoped.Automation.GetX(t.Context(), id).TopicID
}

func newAutomation(t *testing.T, env *testhelper.TestEnv, topicID *int64) *ent.Automation {
	t.Helper()
	// test writes: the Create under test: a new Automation has sent nothing
	a, err := testhelper.Module[*automations.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.CreateInput{
		Name: "Topical", TopicID: topicID, Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signed_up"}},
	})
	require.NoError(t, err)
	return a
}

func TestATopicIsAddedToAnAutomationThatHasSentButNeverChangedOrRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	const sent = fixtures.AutomationWelcomeSeriesID // has a sent email: fixtures/outbound_messages

	added := setTopic(t, env, sent, patch.Set[int64](fixtures.TopicPromotionsID))
	require.NoError(t, added, "none to one is always allowed")
	stored := topicOf(t, env, sent)
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *stored)
	same := setTopic(t, env, sent, patch.Set[int64](fixtures.TopicPromotionsID))
	require.NoError(t, same, "the same Topic changes nothing")

	err := setTopic(t, env, sent, patch.Set[int64](fixtures.TopicProductUpdatesID))
	require.ErrorIs(t, err, automations.ErrTopicFixed)
	assert.Equal(t, validation.CodeTopicFixed, automations.ErrTopicFixed.Code(), "the refusal has its own code")
	err = setTopic(t, env, sent, patch.Clear[int64]())
	require.ErrorIs(t, err, automations.ErrTopicFixed)
	kept := topicOf(t, env, sent)
	assert.Equal(t, int64(fixtures.TopicPromotionsID), *kept, "a refused change leaves the Topic")
}

func TestTheTopicOfAnAutomationThatHasSentNothingIsChangedAndRemoved(t *testing.T) {
	env := testhelper.Setup(t)
	a := newAutomation(t, env, new(int64(fixtures.TopicPromotionsID)))

	changed := setTopic(t, env, a.ID, patch.Set[int64](fixtures.TopicProductUpdatesID))
	require.NoError(t, changed)
	moved := topicOf(t, env, a.ID)
	assert.Equal(t, int64(fixtures.TopicProductUpdatesID), *moved)
	removed := setTopic(t, env, a.ID, patch.Clear[int64]())
	require.NoError(t, removed)
	left := topicOf(t, env, a.ID)
	assert.Nil(t, left)
}

func TestAnArchivedOrUnknownTopicIsNotAssigned(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	s := env.DB.Scoped(fixtures.AcmeID)
	in := automations.CreateInput{Name: "Archived", TopicID: new(int64(fixtures.TopicArchivedID)), Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signed_up"}}}
	// test writes: the Create under test: it refuses an archived Topic
	_, err := m.Create(t.Context(), s, in)
	require.ErrorIs(t, err, automations.ErrTopicArchived)

	a := newAutomation(t, env, nil)
	archivedErr := setTopic(t, env, a.ID, patch.Set[int64](fixtures.TopicArchivedID))
	require.ErrorIs(t, archivedErr, automations.ErrTopicArchived)
	foreignErr := setTopic(t, env, a.ID, patch.Set[int64](fixtures.TopicGlobexID))
	require.ErrorIs(t, foreignErr, automations.ErrUnknownTopic, "another Workspace's Topic is none of ours")
	stored := topicOf(t, env, a.ID)
	assert.Nil(t, stored)
}

func TestAnAutomationOfAnArchivedTopicIsNotPublished(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	steps := automationstep.Root(emailStep(emailID))
	// test writes: the Create under test: a draft with a Topic that is archived afterwards
	a, err := testhelper.Module[*automations.Module](env).Create(t.Context(), s, automations.CreateInput{
		Name: "Of a Topic", TopicID: new(int64(fixtures.TopicPromotionsID)), Steps: &steps,
		Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "signed_up"}},
	})
	require.NoError(t, err)
	// test writes: the Topic is archived behind the Automation: a draft holds no Topic against it
	env.Unscoped.Topic.UpdateOneID(fixtures.TopicPromotionsID).SetArchivedAt(time.Now()).ExecX(t.Context())

	_, err = testhelper.Module[*automations.Module](env).Publish(t.Context(), s, a.ID, testhelper.AutomationRevisionIn(t.Context(), t, s, a.ID))
	require.ErrorIs(t, err, automations.ErrOfArchivedTopic)
	assert.Equal(t, validation.CodeTopicArchived, automations.ErrOfArchivedTopic.Code(), "the refusal has its own code, as a fixed Topic has")
}
