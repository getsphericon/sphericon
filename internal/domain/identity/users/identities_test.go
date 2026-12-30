package users_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ADR 0176: every link tells the owner, as a link at sign-in does: the notice with the link that
// undoes it.
func TestLinkingAProviderAccountMailsTheOwnerTheNotice(t *testing.T) {
	env := testhelper.Setup(t)

	link, err := testhelper.Module[*users.Module](env).LinkIdentity(t.Context(), users.LinkIdentityInput{UserID: fixtures.MemberMaryID, Provider: "google", Subject: "google-subject-of-mary-at-work"})

	require.NoError(t, err)
	assert.True(t, link.Added)
	sent := env.SystemMail.Messages()
	recipients := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.MemberMaryEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "sign-in provider was linked")
	assert.Contains(t, sent[0].Text, "/sign-in-not-me?token=")
}

// A provider account the User holds already is no new way to sign in: nobody is told.
func TestLinkingAProviderAccountTheUserHoldsMailsNothing(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := testhelper.Module[*users.Module](env).LinkIdentity(t.Context(), users.LinkIdentityInput{UserID: fixtures.MemberMaryID, Provider: fixtures.MaryGoogleIdentityProvider, Subject: fixtures.MaryGoogleIdentitySubject})

	require.NoError(t, err)
	assert.Empty(t, env.SystemMail.Messages())
}

// An unlink lands only while the User's row still is the User the request proved.
func TestAProviderAccountIsNotUnlinkedForASessionEndedSinceTheUserWasRead(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	mary, err := acc.User(t.Context(), fixtures.MemberMaryID)
	require.NoError(t, err)
	// test writes: the sessions end between the read of the User and the unlink
	require.NoError(t, acc.EndSessions(t.Context(), mary.ID))

	// test writes: the unlink on the outdated User is the operation under test: its refusal is asserted
	_, err = testhelper.Module[*users.Profile](env).UnlinkIdentity(t.Context(), mary, users.UnlinkInput{
		ID: fixtures.MaryGoogleIdentityID, Proof: users.IdentityProof{Password: fixtures.MemberMaryPassword},
	})

	require.ErrorIs(t, err, users.ErrSessionEnded)
	held, err := acc.Identities(t.Context(), mary.ID)
	require.NoError(t, err)
	subjects := lo.Map(held, func(i *ent.UserIdentity, _ int) string { return i.Subject })
	assert.Equal(t, []string{fixtures.MaryGoogleIdentitySubject}, subjects)
}

// A link lands only while the User has the session epoch of the session that asked for it.
func TestAProviderAccountIsNotLinkedForASessionEndedSinceItAsked(t *testing.T) {
	env := testhelper.Setup(t)
	acc := testhelper.Module[*users.Module](env)
	mary, err := acc.User(t.Context(), fixtures.MemberMaryID)
	require.NoError(t, err)
	// test writes: ending every session is what the link below must notice
	require.NoError(t, acc.EndSessions(t.Context(), mary.ID))

	_, err = acc.LinkIdentity(t.Context(), users.LinkIdentityInput{UserID: mary.ID, Provider: "google", Subject: "google-subject-of-mary-at-work", SessionEpoch: mary.SessionEpoch})

	require.ErrorIs(t, err, users.ErrSessionEnded)
	held, err := acc.Identities(t.Context(), mary.ID)
	require.NoError(t, err)
	subjects := lo.Map(held, func(i *ent.UserIdentity, _ int) string { return i.Subject })
	assert.Equal(t, []string{fixtures.MaryGoogleIdentitySubject}, subjects)
}

// The undo of a link and an unlink of the same account take the User's row first, so they take turns:
// the undo commits, and the unlink behind it finds its session ended.
func TestAnUndoneLinkAndAnUnlinkOfOneAccountTakeTurns(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	acc := testhelper.Module[*users.Module](env)
	mary, err := acc.User(t.Context(), fixtures.MemberMaryID)
	require.NoError(t, err)
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped) error {
		u, err := env.Bus.UnscopedIn(ts)
		if err != nil {
			return err
		}
		_, err = u.UserIdentity.Query().Where(useridentity.ID(fixtures.MaryGoogleIdentityID)).ForUpdate().Only(t.Context())
		return err
	})
	removed := false

	errs := env.QueueBehind(t, release,
		testhelper.Writer{Name: "undo", Run: func() error {
			var err error
			// test writes: the undo is one of the two operations that race
			removed, err = acc.UndoLink(t.Context(), mary.ID, fixtures.MaryGoogleIdentityID)
			return err
		}},
		testhelper.Writer{Name: "unlink", Run: func() error {
			// test writes: the unlink is the other
			_, err := testhelper.Module[*users.Profile](env).UnlinkIdentity(t.Context(), mary, users.UnlinkInput{
				ID: fixtures.MaryGoogleIdentityID, Proof: users.IdentityProof{Password: fixtures.MemberMaryPassword},
			})
			return err
		}},
	)

	require.NoError(t, errs["undo"])
	assert.True(t, removed)
	require.ErrorIs(t, errs["unlink"], users.ErrSessionEnded)
	held, err := acc.Identities(t.Context(), mary.ID)
	require.NoError(t, err)
	assert.Empty(t, held)
}
