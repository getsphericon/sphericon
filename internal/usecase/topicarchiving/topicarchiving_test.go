package topicarchiving_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/topicarchiving"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// A Topic with an active Automation is not archived, and the refusal names the Automation (ADR 0276).
func TestATopicOfAnActiveAutomationIsNotArchivedAndTheRefusalNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	u := testhelper.Module[*topicarchiving.UseCase](env)
	active := env.Unscoped.Automation.Query().Where(automation.WorkspaceID(fixtures.AcmeID), automation.ActivityStateEQ(definitionstate.ActivityStateActive)).FirstX(ctx)
	// test writes: the Update under test: it gives the active Automation the Topic that is archived
	_, err := testhelper.Module[*automations.Module](env).Update(ctx, s, active.ID, automations.UpdateInput{
		Revision: new(testhelper.AutomationRevisionIn(ctx, t, s, active.ID)), Topic: patch.Set[int64](fixtures.TopicPromotionsID),
	})
	require.NoError(t, err)

	_, err = u.Archive(ctx, s, fixtures.TopicPromotionsID)

	var in *liveuse.Error
	require.ErrorAs(t, err, &in)
	assert.Equal(t, liveuse.SubjectTopic, in.What)
	names := lo.Map(in.Users, func(u liveuse.User, _ int) string { return u.Name })
	assert.Equal(t, []string{active.Name}, names)
	assert.Nil(t, env.Unscoped.Topic.GetX(ctx, fixtures.TopicPromotionsID).ArchivedAt, "the Topic is kept")

	// test writes: an unused Topic is archived
	archived, err := u.Archive(ctx, s, fixtures.TopicProductUpdatesID)
	require.NoError(t, err)
	assert.NotNil(t, archived.ArchivedAt)
}

// A Topic with a scheduled or sending Broadcast is not archived, and the refusal names the Broadcast.
func TestATopicOfAScheduledBroadcastIsNotArchivedAndTheRefusalNamesIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
	// test writes: the scheduled Broadcast belongs to the Topic: the archive refusal is the behaviour under test
	env.Unscoped.Broadcast.UpdateOneID(fixtures.BroadcastScheduledID).SetTopicID(fixtures.TopicPromotionsID).ExecX(ctx)

	_, err := testhelper.Module[*topicarchiving.UseCase](env).Archive(ctx, s, fixtures.TopicPromotionsID)

	var in *liveuse.Error
	require.ErrorAs(t, err, &in)
	assert.Equal(t, liveuse.SubjectTopic, in.What)
	names := lo.Map(in.Users, func(u liveuse.User, _ int) string { return u.Name })
	assert.Equal(t, []string{env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastScheduledID).Name}, names)
	assert.Nil(t, env.Unscoped.Topic.GetX(ctx, fixtures.TopicPromotionsID).ArchivedAt, "the Topic is kept")
}

// A Topic of an active Broadcast series is not archived: every issue goes out in it (ADR 0135).
func TestATopicOfAnActiveSeriesIsNotArchivedAndTheRefusalNamesIt(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*topicarchiving.UseCase](env).Archive(t.Context(), scoped.New(env.DB, fixtures.AlmanacID), fixtures.TopicAlmanacDigestID)

	var in *liveuse.Error
	require.ErrorAs(t, err, &in)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.BroadcastSeries, ID: fixtures.SeriesAlmanacWeeklyID, Name: fixtures.SeriesAlmanacWeeklyName}}, in.Users)
}
