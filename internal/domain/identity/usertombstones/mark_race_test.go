package usertombstones_test

import (
	"testing"

	"entgo.io/ent/dialect/sql"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/domain/identity/signupitems"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Mary answered OperatorNews. Her profile queues at her row first. If the mark takes the
// feed lock before it queues there too, the profile cannot get its position after the release.
func TestMovingTheMailingsConsentMarkWaitsForAnAnswerersProfileChange(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	mary, err := env.DB.User.Get(ctx, fixtures.MemberMaryID)
	require.NoError(t, err)
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		u, err := env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		_, err = u.User.Query().Where(user.ID(mary.ID)).ForUpdate().OnlyID(ctx)
		return err
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "profile", Run: func() error {
		// test writes: a new name takes a feed position.
		_, err := testhelper.Module[*users.Profile](env).ChangeProfile(ctx, mary, users.ProfileChange{Name: patch.Set("Mary Renamed")})
		return err
	}}, testhelper.Writer{Name: "mark", Run: func() error {
		// test writes: removing the mark gives Mary another position.
		_, err := testhelper.Module[*signupitems.Module](env).Update(ctx, fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(false)})
		return err
	}})
	require.NoError(t, errs["profile"])
	require.NoError(t, errs["mark"])
}

// The hold lets the answer insert its foreign key. Before the fix it could then
// take the feed lock while the mark waited to update the same User.
func TestMovingTheMailingsMarkAndAnsweringUseTheSameLockOrder(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		u, err := env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		_, err = u.User.Query().Where(user.ID(fixtures.MemberMaryID)).
			ForUpdate(func(o *sql.LockOptions) { o.Strength = sql.LockNoKeyUpdate }).OnlyID(ctx)
		return err
	})
	errs := env.QueueBehind(t, release, testhelper.Writer{Name: "mark", Run: func() error {
		// test writes: a mark change must wait for its answering Users before the feed.
		_, err := testhelper.Module[*signupitems.Module](env).Update(ctx, fixtures.StaffEnrolledID, signupitems.UpdateInput{ID: fixtures.OperatorNewsID, MailingsConsent: new(false)})
		return err
	}}, testhelper.Writer{Name: "answer", Run: func() error {
		// test writes: Mary changes her answer while the mark moves.
		_, err := testhelper.Module[*consentrecords.Module](env).SetOptionalConsent(ctx, fixtures.MemberMaryID, consentrecords.SetOptionalConsentInput{
			Key: fixtures.OperatorNewsKey, Version: fixtures.OperatorNewsCurrentNumber, Accepted: true,
		})
		return err
	}})
	require.NoError(t, errs["mark"])
	require.NoError(t, errs["answer"])
}
