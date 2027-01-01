package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailchangerecovery"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The former mailbox can undo a confirmed change of the login email (ADR 0198). Sam changed his twice: each change
// left a recovery (fixtures/email_change_recoveries.yml), whose link went to the mailbox he left.

// samsFormerEmail is the mailbox Sam's undone change moved him from.
const samsFormerEmail = "sam.before@example.com"

// undoLinkOf is the token of the link mailed to the former mailbox, former, of Sam's change recoveryID. Its lifetime
// begins now, when it is minted.
func undoLinkOf(t *testing.T, env *testhelper.TestEnv, recoveryID int64, former string) string {
	t.Helper()
	// test writes: a credential minted by the test itself, which no row can hold: the link signs the moment it is issued
	token, err := testhelper.Module[*users.Links](env).EmailRecoveryLink(t.Context(),
		&identityevents.EmailChanged{UserID: fixtures.SecondFactorSamID, RecoveryID: recoveryID, Email: former})
	require.NoError(t, err)
	return token
}

// undoableChanges are the ids of the User's changes a former mailbox can still undo.
func undoableChanges(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.DB.EmailChangeRecovery.Query().Where(emailchangerecovery.UserID(userID)).Order(ent.Asc(emailchangerecovery.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// assertSamKeepsHisEmail checks that a refused undo left Sam's account and its two recoveries as they were.
func assertSamKeepsHisEmail(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	sam := env.User(t, fixtures.SecondFactorSamID)
	assert.Equal(t, fixtures.SecondFactorSamEmail, sam.Email.String())
	assert.NotEmpty(t, sam.PasswordHash)
	assert.Equal(t, int64(0), sam.SessionEpoch)
	undoable := undoableChanges(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, []int64{fixtures.SamEmailChangeBeforeWaysInID, fixtures.SamEmailChangeAfterWaysInID}, undoable)
}

// The Notice to the former mailbox masks the new address, which may be a thief's or the owner's own.
func TestSiteAuthEmailChangeConfirmationsCreateMailsTheFormerMailboxALinkThatUndoesIt(t *testing.T) {
	now := time.Date(2026, 3, 14, 12, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	hal := env.User(t, fixtures.HalcyonOwnerHalID)
	token, err := testhelper.Module[*users.Links](env).EmailChangeLink(hal, "first@middle.example.com")
	require.NoError(t, err)
	form := &siteapi.SiteConfirmEmailChangeInput{Token: token}

	_, err = env.SiteAnonymous(t).SiteAuthEmailChangeConfirmationsCreate(t.Context(), form, siteapi.SiteAuthEmailChangeConfirmationsCreateParams{})

	require.NoError(t, err)
	moved := env.User(t, fixtures.HalcyonOwnerHalID)
	assert.Equal(t, "first@middle.example.com", moved.Email.String())
	mail := env.SystemMail.Messages()
	headers := noticeHeaders(mail)
	require.Equal(t, []noticeHeader{{fixtures.HalcyonOwnerHalEmail, "Your Sphericon login email changed"}}, headers)
	assert.Contains(t, mail[0].Text, "f***@m***.com")
	assert.NotContains(t, mail[0].Text, "first@middle.example.com")
	link := testhelper.TextLinkTo(t, mail[0].Text, pagelinks.UndoEmailChange())
	mailed, err := testhelper.Module[*users.Links](env).EmailRecovery(link.Query().Get("token"))
	require.NoError(t, err, "the mailed link stands")
	assert.Equal(t, int64(fixtures.HalcyonOwnerHalID), mailed.UserID)
	recovery, err := env.DB.EmailChangeRecovery.Query().Where(emailchangerecovery.UserID(fixtures.HalcyonOwnerHalID)).Only(t.Context())
	require.NoError(t, err)
	require.NotNil(t, recovery.ExpiresAt, "the mail starts the lifetime of its link")
	assert.Equal(t, now.Add(14*24*time.Hour), recovery.ExpiresAt.UTC())
}

// The undo returns the address without a password and ends every session. It spends its own recovery and the later
// ones: an earlier mailbox keeps its own, and can recover after a second change.
func TestSiteAuthEmailChangeReversalsCreateReturnsTheFormerEmail(t *testing.T) {
	for name, tc := range map[string]struct {
		recoveryID int64
		epoch      int64
		undoable   []int64
	}{
		"of the last change":   {fixtures.SamEmailChangeAfterWaysInID, 1, []int64{fixtures.SamEmailChangeBeforeWaysInID}},
		"of the one before it": {fixtures.SamEmailChangeBeforeWaysInID, 2, nil},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := &siteapi.SiteUndoEmailChangeInput{Token: undoLinkOf(t, env, tc.recoveryID, samsFormerEmail)}

			err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), form)

			require.NoError(t, err)
			sam := env.User(t, fixtures.SecondFactorSamID)
			assert.Equal(t, samsFormerEmail, sam.Email.String())
			assert.Empty(t, sam.PasswordHash)
			assert.Equal(t, tc.epoch, sam.SessionEpoch)
			undoable := undoableChanges(t, env, fixtures.SecondFactorSamID)
			assert.Equal(t, tc.undoable, undoable)
		})
	}
}

// A link works once, and an undo ends the links of the changes after its own.
//
// request sequence: the first undo is what ends the second link.
func TestSiteAuthEmailChangeReversalsCreateIsRefusedOnceTheChangeWasUndone(t *testing.T) {
	for name, recoveryID := range map[string]int64{
		"by the same link":      fixtures.SamEmailChangeBeforeWaysInID,
		"by an earlier mailbox": fixtures.SamEmailChangeAfterWaysInID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			spent := undoLinkOf(t, env, recoveryID, "sam.between@example.com")
			undo := undoLinkOf(t, env, fixtures.SamEmailChangeBeforeWaysInID, samsFormerEmail)
			// test writes: the earlier undo is part of the rule under test: it is what ends the link sent after it
			err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: undo})
			require.NoError(t, err)
			undone := env.User(t, fixtures.SecondFactorSamID)

			err = env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), &siteapi.SiteUndoEmailChangeInput{Token: spent})

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			sam := env.User(t, fixtures.SecondFactorSamID)
			assert.Equal(t, samsFormerEmail, sam.Email.String())
			assert.Equal(t, undone.SessionEpoch, sam.SessionEpoch)
		})
	}
}

// Another User holds the former address by now, Mary's here.
func TestSiteAuthEmailChangeReversalsCreateIsRefusedForAReassignedMailbox(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteUndoEmailChangeInput{Token: undoLinkOf(t, env, fixtures.SamEmailChangeAfterWaysInID, fixtures.MemberMaryEmail)}

	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assertSamKeepsHisEmail(t, env)
}

// The link lives fourteen days from its issue, not from the change, which waits in the queue as long as the mail
// does: Sam's changes are older than that.
func TestSiteAuthEmailChangeReversalsCreateTakesTheLinkForFourteenDaysOfItsIssue(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	form := &siteapi.SiteUndoEmailChangeInput{Token: undoLinkOf(t, env, fixtures.SamEmailChangeAfterWaysInID, samsFormerEmail)}
	clock.Advance(13 * 24 * time.Hour)

	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), form)

	require.NoError(t, err)
	sam := env.User(t, fixtures.SecondFactorSamID)
	assert.Equal(t, samsFormerEmail, sam.Email.String())
}

func TestSiteAuthEmailChangeReversalsCreateIsRefusedAfterFourteenDays(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	form := &siteapi.SiteUndoEmailChangeInput{Token: undoLinkOf(t, env, fixtures.SamEmailChangeAfterWaysInID, samsFormerEmail)}
	clock.Advance(14 * 24 * time.Hour)

	err := env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assertSamKeepsHisEmail(t, env)
}

// What was asked for the address the undo takes away, and is still in the mail queue then, issues no link to it.
//
// request sequence: the undo overtakes the mail of the request before it.
func TestSiteAuthEmailChangeReversalsCreateStopsTheLinksStillQueued(t *testing.T) {
	for name, ask := range map[string]func(ctx context.Context, anonymous, sam *siteapi.Client) error{
		"to reset the password": func(ctx context.Context, anonymous, _ *siteapi.Client) error {
			return anonymous.SiteAuthPasswordResetsCreate(ctx, &siteapi.SiteForgotPasswordInput{Email: fixtures.SecondFactorSamEmail})
		},
		"to change the address again": func(ctx context.Context, _, sam *siteapi.Client) error {
			return sam.SiteUserEmailChangesCreate(ctx, &siteapi.SiteEmailChangeInput{NewEmail: "pending@example.com", CurrentPassword: fixtures.SecondFactorSamPassword})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := &siteapi.SiteUndoEmailChangeInput{Token: undoLinkOf(t, env, fixtures.SamEmailChangeAfterWaysInID, samsFormerEmail)}
			// test writes: the request still queued is part of the rule under test: the undo overtakes its mail
			err := ask(t.Context(), env.SiteAnonymous(t), env.SiteActor(t, fixtures.SecondFactorSamEmail))
			require.NoError(t, err)

			err = env.SiteAnonymous(t).SiteAuthEmailChangeReversalsCreate(t.Context(), form)

			require.NoError(t, err)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}
