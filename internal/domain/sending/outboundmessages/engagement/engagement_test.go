package engagement_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/engagement"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

const (
	personUA   = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/17.0 Safari/605.1.15"
	scannerUA  = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	personAddr = "192.0.2.10" // outside every listed range
)

func openToken(t *testing.T, env *testhelper.TestEnv, messageID int64) string {
	t.Helper()
	token, err := env.Tracker.Token(env.Tracked(t, messageID))
	require.NoError(t, err)
	return token
}

func clickToken(t *testing.T, env *testhelper.TestEnv, messageID int64, dest string) string {
	t.Helper()
	link, err := env.Tracker.ClickURL(env.Tracked(t, messageID), dest)
	require.NoError(t, err)
	return link[len(paths.ClickEndpoint.Link("").On(origin.Origin(env.Tracker.Origin()))):]
}

// engagedMessages are the Outbound messages of the engagements, in the order they were published.
func engagedMessages(got []*sendingevents.EmailEngagement) []int64 {
	return lo.Map(got, func(e *sendingevents.EmailEngagement, _ int) int64 { return e.OutboundMessageID })
}

func person(host int64) engagement.Hit {
	return engagement.Hit{UserAgent: personUA, Address: personAddr, Host: host, MayRecord: func() bool { return true }}
}

func TestAnOpenPublishesTheOpenOfItsMessage(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), openToken(t, env, fixtures.OutboundMessageTrackingSampleID), person(0))

	require.NoError(t, err)
	got := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	require.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, engagedMessages(got))
	e := got[0]
	assert.Equal(t, int64(fixtures.AcmeID), e.WorkspaceID)
	assert.False(t, e.Machine)
}

func TestAnOpenByAScannerIsAMachineOpen(t *testing.T) {
	env := testhelper.Setup(t)
	hit := person(0)
	hit.UserAgent = scannerUA

	token := openToken(t, env, fixtures.OutboundMessageTrackingSampleID)
	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), token, hit)
	require.NoError(t, err)

	got := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	require.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, engagedMessages(got))
	e := got[0]
	assert.True(t, e.Machine)
}

// A Tracking host serves its own Workspace's links only (ADR 0038).
func TestAnOpenOnAnotherWorkspacesTrackingHostIsNotFoundAndRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), openToken(t, env, fixtures.OutboundMessageTrackingSampleID), person(fixtures.GlobexID))

	require.ErrorIs(t, err, engagement.ErrNotFound)
	opened := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opened)
}

func TestAnOpenOnItsOwnWorkspacesTrackingHostIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), openToken(t, env, fixtures.OutboundMessageTrackingSampleID), person(fixtures.AcmeID))

	require.NoError(t, err)
	got := testhelper.Queued[*sendingevents.EmailEngagement](t, env, systemevent.EmailOpened)
	assert.Equal(t, []int64{fixtures.OutboundMessageTrackingSampleID}, engagedMessages(got))
}

// Over the per-IP tracking guard a hit is answered all the same and recorded nowhere (ADR 0025),
// while a Tracking host still refuses another Workspace's link.
func TestAHitOverTheTrackingBudgetRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	hit := person(fixtures.AcmeID)
	hit.MayRecord = func() bool { return false }
	off := person(fixtures.GlobexID)
	off.MayRecord = hit.MayRecord
	token := openToken(t, env, fixtures.OutboundMessageTrackingSampleID)

	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), token, hit)
	require.NoError(t, err)
	err = testhelper.Module[*engagement.Recorder](env).Open(t.Context(), token, off)
	require.ErrorIs(t, err, engagement.ErrNotFound)
	opened := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opened)
}

func TestAnOpenWithATokenThatDoesNotDecodeIsInvalid(t *testing.T) {
	env := testhelper.Setup(t)

	err := testhelper.Module[*engagement.Recorder](env).Open(t.Context(), "not-a-token", person(0))
	require.ErrorIs(t, err, engagement.ErrInvalidToken)
	opened := env.QueuedEvents(t, systemevent.EmailOpened)
	assert.Empty(t, opened)
}

func TestAClickPublishesTheClickAndReturnsTheLinkItSigns(t *testing.T) {
	env := testhelper.Setup(t)
	token := clickToken(t, env, fixtures.OutboundMessageTrackingSampleID, "https://dest.test/a")

	dest, err := testhelper.Module[*engagement.Recorder](env).Click(t.Context(), token, person(0))

	require.NoError(t, err)
	assert.Equal(t, "https://dest.test/a", dest)
	got := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	clicked := lo.Map(got, func(e *sendingevents.MessageClick, _ int) string { return e.URL })
	require.Equal(t, []string{"https://dest.test/a"}, clicked)
	assert.Equal(t, int64(fixtures.OutboundMessageTrackingSampleID), got[0].OutboundMessageID)
}

func TestAClickWithATokenThatDoesNotDecodeIsInvalid(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*engagement.Recorder](env).Click(t.Context(), "not-a-token", person(0))

	require.ErrorIs(t, err, engagement.ErrInvalidToken)
}

func TestAShortLinkPublishesTheClickOfItsMessageAndReturnsItsURL(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.Unscoped.TrackedLink.GetX(t.Context(), fixtures.TrackedLinkAcmeID).Token

	dest, err := testhelper.Module[*engagement.Recorder](env).ShortLink(t.Context(), token, person(fixtures.AcmeID))

	require.NoError(t, err)
	assert.Equal(t, fixtures.TrackedLinkAcmeURL, dest)
	got := testhelper.Queued[*sendingevents.MessageClick](t, env, systemevent.MessageClicked)
	require.Equal(t, []int64{fixtures.OutboundMessageWelcomeID}, lo.Map(got, func(e *sendingevents.MessageClick, _ int) int64 { return e.OutboundMessageID }), "the click of the link's email is published")
	e := got[0]
	assert.Equal(t, fixtures.TrackedLinkAcmeURL, e.URL)
}

func TestAShortLinkOnAnotherWorkspacesTrackingHostIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)
	token := env.Unscoped.TrackedLink.GetX(t.Context(), fixtures.TrackedLinkAcmeID).Token

	_, err := testhelper.Module[*engagement.Recorder](env).ShortLink(t.Context(), token, person(fixtures.GlobexID))

	require.ErrorIs(t, err, engagement.ErrNotFound)
}

func TestAnUnknownShortLinkIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*engagement.Recorder](env).ShortLink(t.Context(), "unknowntoken", person(0))

	require.ErrorIs(t, err, engagement.ErrNotFound)
}
