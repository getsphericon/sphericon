package jobs_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A failure the app words itself is stored as a code: the frontend reads it in the Instance's
// language and the external API in English (ADR 0381).
func TestAMessagesFailureReadsInEachSurfacesLanguage(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithLocale(t, "ru"))
	env.JtTelegram(t)
	ctx := t.Context()
	runID := standingOn(t, env, fixtures.AutomationJtTelegramOverLimitID, fixtures.ContactJtTelegramLongNameID)
	err := stepOnce(t, env, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)), runID)
	require.ErrorContains(t, err, "content_too_long")

	frontend, err := env.SiteActor(t, fixtures.JtTelegramOwnerEmail).SiteEnrollmentsGet(ctx, siteapi.SiteEnrollmentsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.JtTelegramID), EnrollmentID: testhelper.EID[siteapi.EntityID](runID),
	})
	require.NoError(t, err)
	external, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.JtTelegramID, apitokens.ScopeContactsRead, apitokens.ScopeEnrollmentsRead)).EnrollmentsTimeline(ctx, externalapi.EnrollmentsTimelineParams{
		EnrollmentID: testhelper.EID[externalapi.EntityID](runID),
	})
	require.NoError(t, err)

	said := lo.FilterMap(frontend.Timeline, func(s siteapi.EnrollmentTimelineStep, _ int) (string, bool) { return s.Failure.Get() })
	assert.Equal(t, []string{"текст сообщения длиннее, чем позволяет канал"}, said)
	answered := lo.FilterMap(external.Timeline, func(s externalapi.EnrollmentTimelineStep, _ int) (string, bool) { return s.Failure.Get() })
	assert.Equal(t, []string{"the message text is longer than the channel allows"}, answered)
}
