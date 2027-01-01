package sendingdomaindeletion_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
	"github.com/getsphericon/sphericon/internal/usecase/sendingdomaindeletion"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// seriesEnv is a committed Instance where a Broadcast series' Publish and a removal of a row it needs run
// one after the other, each in a transaction of its own (ADR 0140).
func seriesEnv(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	clock := testhelper.NewClock(time.Date(2026, time.October, 26, 12, 30, 0, 0, time.UTC))
	blog := testhelper.NewBlog(t)
	return testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(blog.URL))
}

func publishSeries(t *testing.T, env *testhelper.TestEnv, id int64) error {
	t.Helper()
	// test writes: the Publish comes before or after the removal under test
	_, err := testhelper.Module[*series.Module](env).Publish(t.Context(), scoped.New(env.DB, fixtures.AlmanacID), series.Address{ID: id}, 1)
	return err
}

func removeDomain(t *testing.T, env *testhelper.TestEnv, id int64) error {
	t.Helper()
	return testhelper.Module[*sendingdomaindeletion.UseCase](env).Delete(t.Context(), scoped.New(env.DB, fixtures.AlmanacID), id)
}

func removeIntegration(t *testing.T, env *testhelper.TestEnv) error {
	t.Helper()
	return testhelper.Module[*integrationdeletion.UseCase](env).Delete(t.Context(), scoped.New(env.DB, fixtures.AlmanacID), fixtures.IntegrationAlmanacSecondID)
}

func TestASeriesIsNotPublishedFromARemovedSendingDomain(t *testing.T) {
	env := seriesEnv(t)
	removed := removeDomain(t, env, fixtures.SendingDomainAlmanacPressID)
	require.NoError(t, removed)

	err := publishSeries(t, env, fixtures.SeriesAlmanacDraftID)

	require.ErrorIs(t, err, broadcasts.ErrFromNotVerified)
}

func TestASeriesIsNotPublishedThroughARemovedIntegration(t *testing.T) {
	env := seriesEnv(t)
	removed := removeIntegration(t, env)
	require.NoError(t, removed)

	err := publishSeries(t, env, fixtures.SeriesAlmanacRoutedID)

	require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
}

func TestTheSendingDomainOfAnActiveSeriesIsNotRemoved(t *testing.T) {
	env := seriesEnv(t)
	published := publishSeries(t, env, fixtures.SeriesAlmanacDraftID)
	require.NoError(t, published)

	err := removeDomain(t, env, fixtures.SendingDomainAlmanacPressID)

	var used *liveuse.Error
	require.ErrorAs(t, err, &used)
	assert.Equal(t, []liveuse.User{{Kind: liveuse.BroadcastSeries, ID: fixtures.SeriesAlmanacDraftID, Name: fixtures.SeriesAlmanacDraftName}}, used.Users)
}

func TestTheIntegrationOfAnActiveSeriesIsNotRemoved(t *testing.T) {
	env := seriesEnv(t)
	published := publishSeries(t, env, fixtures.SeriesAlmanacRoutedID)
	require.NoError(t, published)

	err := removeIntegration(t, env)

	var used *liveuse.Error
	require.ErrorAs(t, err, &used)
	assert.Contains(t, used.Users, liveuse.User{Kind: liveuse.BroadcastSeries, ID: fixtures.SeriesAlmanacRoutedID, Name: fixtures.SeriesAlmanacRoutedName})
}

// The occurrence and the removal take the same lock. The issue that was made first keeps its Sending
// domain until it is sent, also when its series is off by then.
func TestTheSendingDomainOfAnIssueThatIsSendingIsNotRemoved(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.October, 26, 12, 30, 0, 0, time.UTC))
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(blog.URL))
	owner, scope := testhelper.Module[*series.Module](env), scoped.New(env.DB, fixtures.AlmanacID)
	published := publishSeries(t, env, fixtures.SeriesAlmanacDraftID)
	require.NoError(t, published)
	blog.Post("new")
	clock.Set(time.Date(2026, time.October, 26, 13, 0, 0, 0, time.UTC))
	// test writes: the issue comes before the removal under test
	decided := owner.DecideOccurrences(t.Context(), scope, fixtures.SeriesAlmanacDraftID)
	require.NoError(t, decided)
	// test writes: the end of the series comes before the removal under test
	_, err := owner.Deactivate(t.Context(), scope, series.Address{ID: fixtures.SeriesAlmanacDraftID})
	require.NoError(t, err)

	err = removeDomain(t, env, fixtures.SendingDomainAlmanacPressID)

	var used *liveuse.Error
	require.ErrorAs(t, err, &used)
	users := lo.Map(used.Users, func(u liveuse.User, _ int) string { return string(u.Kind) + " " + u.Name })
	assert.Equal(t, []string{string(liveuse.Broadcast) + " " + fixtures.SeriesAlmanacDraftName + " (2026-10-26)"}, users)
}

// The removal that came first leaves the occurrence nothing to send from.
func TestNoIssueIsMadeFromARemovedSendingDomain(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.October, 26, 12, 30, 0, 0, time.UTC))
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(blog.URL))
	published := publishSeries(t, env, fixtures.SeriesAlmanacDraftID)
	require.NoError(t, published)
	blog.Post("new")
	blog.WhileRead(func() {
		// test writes: the removal a live use refuses, as if it had been committed while the feed was read
		err := env.Unscoped.SendingDomain.DeleteOneID(fixtures.SendingDomainAlmanacPressID).Exec(t.Context())
		assert.NoError(t, err)
	})
	clock.Set(time.Date(2026, time.October, 26, 13, 0, 0, 0, time.UTC))

	// test writes: the decision of the occurrence is the operation under test
	err := testhelper.Module[*series.Module](env).DecideOccurrences(t.Context(), scoped.New(env.DB, fixtures.AlmanacID), fixtures.SeriesAlmanacDraftID)

	require.NoError(t, err)
	decided := env.Unscoped.BroadcastSeriesOccurrence.Query().Where(broadcastseriesoccurrence.BroadcastSeriesID(fixtures.SeriesAlmanacDraftID)).OnlyX(t.Context())
	assert.Nil(t, decided.BroadcastID)
	assert.Equal(t, new(seriesdef.SkipHeld), decided.SkipReason)
}
