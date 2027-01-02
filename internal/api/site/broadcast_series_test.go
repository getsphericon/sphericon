package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
)

// The console makes a series blank: off, and weekly until its author says otherwise.
func TestSiteSeriesIsMadeBlank(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AlmanacOwnerEmail)

	made, err := owner.SiteBroadcastSeriesCreate(t.Context(), &siteapi.SiteCreateBroadcastSeriesInput{Name: "Journal", Channel: siteapi.BroadcastChannelEmail}, siteapi.SiteBroadcastSeriesCreateParams{WorkspaceID: eid(fixtures.AlmanacID)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSeriesActivityStateInactive, made.ActivityState)
	assert.Equal(t, siteapi.BroadcastSeriesRecurrenceWeekly, made.Schedule.Recurrence)
	assert.True(t, made.FeedURL.Null)
	stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), testhelper.Key(made.ID))
	assert.Equal(t, "Journal", stored.Name)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
	draft := env.Unscoped.BroadcastSeriesVersion.Query().Where(broadcastseriesversion.BroadcastSeriesID(stored.ID)).OnlyX(t.Context())
	assert.Equal(t, definitionstate.PublicationStateDraft, draft.PublicationState)
	assert.Equal(t, seriesdef.Weekly, draft.Schedule.Recurrence)
}

// request sequence: an editor sends back the definition it read, with what its author changed.
func TestSiteSeriesIsWrittenAtItsChannelsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner, ctx := env.SiteActor(t, fixtures.AlmanacOwnerEmail), t.Context()
	workspaceID, id := eid(fixtures.AlmanacID), eid(fixtures.SeriesAlmanacDraftID)
	read, err := owner.SiteEmailBroadcastSeriesGet(ctx, siteapi.SiteEmailBroadcastSeriesGetParams{WorkspaceID: workspaceID, BroadcastSeriesID: id})
	require.NoError(t, err)
	edit := testhelper.Resend[siteapi.SiteUpdateEmailBroadcastSeriesInput](t, read)
	edit.Definition.FeedURL = siteapi.NewNilBroadcastSeriesFeedURL("https://blog.example.com/news.json")
	edit.Definition.Content.Subject = "From the press"

	saved, err := owner.SiteEmailBroadcastSeriesUpdate(ctx, &edit, siteapi.SiteEmailBroadcastSeriesUpdateParams{WorkspaceID: workspaceID, BroadcastSeriesID: id})

	require.NoError(t, err)
	assert.Equal(t, edit.Definition.FeedURL, saved.Definition.FeedURL)
	assert.Equal(t, "From the press", saved.Definition.Content.Subject)
	assert.Equal(t, read.Definition.Schedule, saved.Definition.Schedule)
	draft := env.Unscoped.BroadcastSeriesVersion.Query().Where(broadcastseriesversion.BroadcastSeriesID(fixtures.SeriesAlmanacDraftID)).OnlyX(ctx)
	assert.Equal(t, "https://blog.example.com/news.json", lo.FromPtr(draft.FeedURL))
	assert.Equal(t, "From the press", draft.Content.Subject)
}

// A Channel's address finds no series of another Channel (ADR 0210).
func TestSiteSeriesIsNotFoundAtAnotherChannelsAddress(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AlmanacOwnerEmail)

	_, err := owner.SiteSMSBroadcastSeriesGet(t.Context(), siteapi.SiteSMSBroadcastSeriesGetParams{WorkspaceID: eid(fixtures.AlmanacID), BroadcastSeriesID: eid(fixtures.SeriesAlmanacDraftID)})

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// A series' page lists what each occurrence came to, newest first: an issue with its figures, or why there
// is none. Fixture: Acme's Blog digest.
func TestSiteSeriesListsItsIssuesWithTheirFigures(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	page, err := owner.SiteBroadcastSeriesListOccurrences(t.Context(), siteapi.SiteBroadcastSeriesListOccurrencesParams{WorkspaceID: eid(fixtures.AcmeID), BroadcastSeriesID: eid(fixtures.SeriesBlogDigestID)})

	require.NoError(t, err)
	reasons := lo.Map(page.Items, func(o siteapi.SiteBroadcastSeriesOccurrence, _ int) siteapi.BroadcastSeriesSkipReason {
		return o.SkipReason.Value
	})
	assert.Equal(t, []siteapi.BroadcastSeriesSkipReason{siteapi.BroadcastSeriesSkipReasonNoNewItems, ""}, reasons)
	issue := page.Items[1].Issue.Value
	assert.Equal(t, eid(fixtures.BroadcastSentID), issue.ID)
	assert.Equal(t, int32(11), issue.Stats.SentCount)
}

// The list and a series' page say that its feed cannot be read, and since when.
func TestSiteSeriesSaysItsFeedCannotBeRead(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.AlmanacOwnerEmail)

	unreadable, err := owner.SiteBroadcastSeriesGet(t.Context(), siteapi.SiteBroadcastSeriesGetParams{WorkspaceID: eid(fixtures.AlmanacID), BroadcastSeriesID: eid(fixtures.SeriesAlmanacUnreadableID)})

	require.NoError(t, err)
	assert.Equal(t, siteapi.BroadcastSeriesActivityStateActive, unreadable.ActivityState)
	assert.False(t, unreadable.FeedUnreadableSince.Null)
}
