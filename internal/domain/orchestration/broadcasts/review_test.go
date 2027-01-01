package broadcasts_test

import (
	"errors"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// refusedWith is whether the review lists the refusal target among its Refusals.
func refusedWith(r broadcasts.Review, target error) bool {
	return lo.ContainsBy(r.Refusals, func(f broadcasts.Refusal) bool { return errors.Is(f.Err, target) })
}

// A draft with no audience, a From on no verified Sending domain and no postal address is reviewed
// with all three refusals at once, the ones Schedule refuses it with (ADR 0272), and has no count.
func TestTheReviewListsEveryRefusalAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*broadcasts.Module](env)

	r, err := m.Review(t.Context(), s, fixtures.BroadcastPostlessUnreadyDraftID, broadcasts.ReviewInput{})

	require.NoError(t, err)
	assert.True(t, refusedWith(r, broadcasts.ErrAudienceNotChosen), "no audience")
	assert.True(t, refusedWith(r, broadcasts.ErrFromNotVerified), "unverified From")
	assert.True(t, refusedWith(r, outboundmessages.ErrPostalAddressRequired), "no postal address")
	assert.Nil(t, r.Recipients, "no audience, no count")
}

// Schedule and Send keep their own checks: they refuse the same draft by themselves, whether or not
// the review was read.
func TestScheduleAndSendStillRefuseWhatTheReviewLists(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*broadcasts.Module](env)
	id := int64(fixtures.BroadcastPostlessUnreadyDraftID)
	revision := testhelper.BroadcastRevisionIn(t.Context(), t, s, id)

	_, scheduleErr := m.Schedule(t.Context(), s, id, broadcasts.ScheduleInput{Revision: revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})
	_, sendErr := m.Send(t.Context(), s, id, revision)

	require.ErrorIs(t, scheduleErr, broadcasts.ErrAudienceNotChosen)
	require.ErrorIs(t, sendErr, broadcasts.ErrAudienceNotChosen)
}

// A ready draft has no refusal and the count Schedule answers.
func TestAReadyDraftsReviewHasNoRefusalAndScheduleSCount(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*broadcasts.Module](env)
	id := int64(fixtures.BroadcastDraftID)

	r, err := m.Review(t.Context(), s, id, broadcasts.ReviewInput{})
	require.NoError(t, err)
	scheduled, scheduleErr := m.Schedule(t.Context(), s, id, broadcasts.ScheduleInput{Revision: r.Revision, Schedule: broadcasts.Moment{At: time.Now().Add(time.Hour)}})

	require.NoError(t, scheduleErr)
	assert.Empty(t, r.Refusals)
	require.NotNil(t, r.Recipients)
	assert.Equal(t, scheduled.Recipients, *r.Recipients)
}

// A Broadcast whose Integration cannot send is listed with Schedule's refusal, and a text its
// Channel cannot send too.
func TestTheReviewListsAnIntegrationAndATextThatCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	m := testhelper.Module[*broadcasts.Module](env)

	disabled, err := m.Review(t.Context(), s, fixtures.BroadcastDraftOnDisabledSesID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	blank, err := m.Review(t.Context(), s, fixtures.BroadcastSmsBlankDraftID, broadcasts.ReviewInput{})
	require.NoError(t, err)

	assert.True(t, refusedWith(disabled, outboundmessages.ErrRouteHeld))
	assert.True(t, refusedWith(blank, broadcasts.ErrTextBlank))
}

// An unknown Broadcast is not found: the one error the review answers.
func TestTheReviewOfAnUnknownBroadcastIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*broadcasts.Module](env).Review(t.Context(), scoped.New(env.DB, fixtures.AcmeID), 999999, broadcasts.ReviewInput{})

	require.ErrorIs(t, err, broadcasts.ErrNotFound)
}

// The Send cap warns of a Broadcast of more Recipients than it lets out in a day, not of one within
// a day's cap, though the bucket is empty just now; the finish counts what the sending Broadcasts
// have left, which draws from the same bucket first.
func TestTheReviewWarnsOfTheSendCapOnlyForMoreRecipientsThanADay(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.BcCap2SpentID)
	m := testhelper.Module[*broadcasts.Module](env)
	capWarnings := func(r broadcasts.Review) []broadcasts.Warning {
		return lo.Filter(r.Warnings, func(w broadcasts.Warning, _ int) bool { return w.Code == broadcasts.WarningSendCap })
	}

	within, err := m.Review(t.Context(), s, fixtures.BroadcastBcCap2SpentDraftAliceID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	over, err := m.Review(t.Context(), s, fixtures.BroadcastBcCap2SpentDraftAllID, broadcasts.ReviewInput{})
	require.NoError(t, err)

	assert.Empty(t, capWarnings(within), "one Recipient is within the two a day")
	w := capWarnings(over)
	require.Equal(t, []broadcasts.WarningCode{broadcasts.WarningSendCap}, lo.Map(w, func(x broadcasts.Warning, _ int) broadcasts.WarningCode { return x.Code }))
	assert.Equal(t, 2, *w[0].Figures.PerDay)
	assert.Equal(t, 3, *w[0].Figures.Recipients)
	// Three more Recipients after the three the sending Broadcast has left: six at two a day from an empty bucket.
	assert.True(t, w[0].Figures.FinishesAt.After(time.Now().Add(2*24*time.Hour)), "the finish counts the pending Recipients of the sending Broadcast")
}

// The review lists a missing Consent statement beside another refusal, here the missing postal
// address, and stops listing it once an Owner has stated it (ADR 0268, ADR 0272).
func TestTheReviewListsAMissingConsentStatementUntilItIsStated(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*broadcasts.Module](env)
	before, err := m.Review(t.Context(), s, fixtures.BroadcastPostlessUnreadyDraftID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	// test writes: the statement is the transition under test: the review must stop listing it once it is stated
	_, err = testhelper.Module[*workspaces.Module](env).StateConsent(t.Context(), s, fixtures.PostlessOwnerID)
	require.NoError(t, err)

	after, err := m.Review(t.Context(), s, fixtures.BroadcastPostlessUnreadyDraftID, broadcasts.ReviewInput{})

	require.NoError(t, err)
	assert.True(t, refusedWith(before, outboundmessages.ErrConsentStatementRequired), "no statement")
	assert.True(t, refusedWith(before, outboundmessages.ErrPostalAddressRequired), "beside the missing postal address")
	assert.False(t, refusedWith(after, outboundmessages.ErrConsentStatementRequired), "stated")
	assert.True(t, refusedWith(after, outboundmessages.ErrPostalAddressRequired), "the other refusal stays")
}

func TestReviewRefusesSchedulingSentAndArchivedBroadcasts(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	review, err := m.Review(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastSentID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	assert.True(t, refusedWith(review, broadcasts.ErrNotSendable))
	archived, err := m.Review(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastArchivedID, broadcasts.ReviewInput{})
	require.NoError(t, err)
	assert.True(t, refusedWith(archived, broadcasts.ErrArchived))
}

func TestScheduleRequiresATime(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	for _, schedule := range []broadcasts.Schedule{nil, (*broadcasts.Moment)(nil), (*broadcasts.LocalTime)(nil)} {
		_, err := m.Schedule(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.ScheduleInput{Schedule: schedule})
		require.ErrorIs(t, err, broadcasts.ErrScheduleRequired)
	}
}

// The account the email goes out through is paused or gone: the review has no From to check and
// still answers.
func TestTheReviewAnswersWhenTheAccountOfItsIntegrationCannotSend(t *testing.T) {
	d := newDelivery(t, time.Now)
	d.res.err = messaging.ErrNoProvider

	r, err := d.broadcasts().Review(t.Context(), d.s, fixtures.BroadcastDraftID, broadcasts.ReviewInput{})

	require.NoError(t, err)
	revision := d.env.BroadcastRevision(t.Context(), t, fixtures.BroadcastDraftID)
	assert.Equal(t, revision, r.Revision)
}
