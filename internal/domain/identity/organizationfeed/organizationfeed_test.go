package organizationfeed_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/organization"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationstanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationfeed"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizations"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspacefeed"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

func top(t *testing.T, client *ent.Client) int64 {
	t.Helper()
	position, err := organizationfeed.NewFeed().TopPosition(t.Context(), client)
	require.NoError(t, err)
	return position
}

func positionOf(t *testing.T, client *ent.Client, id int64) int64 {
	t.Helper()
	return client.OrganizationStanding.Query().Where(organizationstanding.OrganizationID(id)).OnlyX(t.Context()).FeedPosition
}

// Each change the feed reports gives its Organization a position past every earlier one.
func TestEveryChangeToTheFeedTakesAPosition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme, outsider := int64(fixtures.AcmeOrganizationID), int64(fixtures.OutsiderOscarID)
	moves := func(what string, id int64, write func(tx *ent.Client) error) {
		t.Helper()
		before := top(t, env.DB)
		env.Feed(t, write)
		after := positionOf(t, env.DB, id)
		assert.Greater(t, after, before, what)
	}
	var made int64
	before := top(t, env.DB)
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: an Organization made in a transaction taking a position is the subject
		o, err := tx.Organization.Create().SetName("Fresh Group").Save(ctx)
		if err == nil {
			made = o.ID
		}
		return err
	})
	founded := positionOf(t, env.DB, made)
	assert.Greater(t, founded, before, "an Organization made")

	moves("a rename", acme, func(tx *ent.Client) error {
		// test writes: the rename is the subject
		return tx.Organization.UpdateOneID(acme).SetName("Acme Renamed").Exec(ctx)
	})
	moves("an Owner added", acme, func(tx *ent.Client) error {
		// test writes: the new Owner is the subject
		return tx.OrganizationRole.Create().SetOrganizationID(acme).SetUserID(outsider).SetRole(orgrole.Owner).Exec(ctx)
	})
	moves("an Owner's address", acme, func(tx *ent.Client) error {
		// test writes: an Owner's address change is the subject
		return tx.User.UpdateOneID(outsider).SetEmail("moved@feed.test").Exec(ctx)
	})
	moves("an Owner's verification", acme, func(tx *ent.Client) error {
		// test writes: an Owner's verification change is the subject
		return tx.User.UpdateOneID(outsider).ClearEmailVerifiedAt().Exec(ctx)
	})
	moves("an Owner made a Billing member", acme, func(tx *ent.Client) error {
		// test writes: an Owner who stops being one is the subject
		return tx.OrganizationRole.Update().
			Where(entorganizationrole.OrganizationID(acme), entorganizationrole.UserID(outsider)).
			SetRole(orgrole.BillingMember).Exec(ctx)
	})
	moves("a Billing member made an Owner", acme, func(tx *ent.Client) error {
		// test writes: an appointment of a Billing member is the subject
		return tx.OrganizationRole.Update().
			Where(entorganizationrole.OrganizationID(acme), entorganizationrole.UserID(outsider)).
			SetRole(orgrole.Owner).Exec(ctx)
	})
	moves("an Owner removed", acme, func(tx *ent.Client) error {
		// test writes: the removal of an Owner is the subject
		_, err := tx.OrganizationRole.Delete().
			Where(entorganizationrole.OrganizationID(acme), entorganizationrole.UserID(outsider)).Exec(ctx)
		return err
	})
	moves("an Owner's User deleted", made, func(tx *ent.Client) error {
		// test writes: a User deleted with their role is the subject; a fresh one has nothing else
		usr, err := tx.User.Create().SetName("Gone").SetEmail("gone@feed.test").Save(ctx)
		if err != nil {
			return err
		}
		// test writes: as above
		if err := tx.OrganizationRole.Create().SetOrganizationID(made).SetUserID(usr.ID).SetRole(orgrole.Owner).Exec(ctx); err != nil {
			return err
		}
		before := positionOf(t, tx, made)
		// test writes: as above
		if err := tx.User.DeleteOneID(usr.ID).Exec(ctx); err != nil {
			return err
		}
		after := positionOf(t, tx, made)
		assert.Greater(t, after, before, "the deletion takes a position of its own")
		return nil
	})
	moves("a deletion", made, func(tx *ent.Client) error {
		// test writes: the tombstone of an Organization is the subject
		return tx.Organization.UpdateOneID(made).SetName("").SetDeletedAt(time.Now()).Exec(ctx)
	})
}

// What the feed does not report takes no position.
func TestWhatTheFeedDoesNotReportTakesNoPosition(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme, outsider := int64(fixtures.AcmeOrganizationID), int64(fixtures.OutsiderOscarID)
	before := top(t, env.DB)

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: a Billing member added is the subject
		return tx.OrganizationRole.Create().SetOrganizationID(acme).SetUserID(outsider).SetRole(orgrole.BillingMember).Exec(ctx)
	})
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: a Billing member's address change is the subject
		return tx.User.UpdateOneID(outsider).SetEmail("moved@feed.test").Exec(ctx)
	})
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: a Billing member removed is the subject
		_, err := tx.OrganizationRole.Delete().
			Where(entorganizationrole.OrganizationID(acme), entorganizationrole.UserID(outsider)).Exec(ctx)
		return err
	})
	env.Feed(t, func(tx *ent.Client) error {
		// test writes: an Owner's name, which the feed does not report, is the subject
		return tx.User.UpdateOneID(fixtures.OwnerJohnID).SetName("Renamed John").Exec(ctx)
	})

	after := top(t, env.DB)
	assert.Equal(t, before, after)
}

// A position taken outside a transaction would be a second statement, which a crash loses and a
// concurrent change commits out of order: the plain client refuses such a change.
func TestPlainClientRefusesAChangeToTheOrganizationFeed(t *testing.T) {
	// env.DB is the plain client, as production builds it: it carries the Guards.
	client := testhelper.Setup(t).DB
	ctx := t.Context()

	// test writes: the plain client's Organization create is the write the hook refuses outside a transaction
	_, err := client.Organization.Create().SetName("Plain").Save(ctx)
	require.ErrorIs(t, err, organizationfeed.ErrNeedsTransaction)

	// test writes: the plain client's Organization deletion is the write the hook refuses outside a transaction
	err = client.Organization.UpdateOneID(fixtures.AcmeOrganizationID).SetDeletedAt(time.Now()).Exec(ctx)
	require.ErrorIs(t, err, organizationfeed.ErrNeedsTransaction)

	// test writes: the plain client's new Owner is the write the hook refuses outside a transaction
	err = client.OrganizationRole.Create().
		SetOrganizationID(fixtures.AcmeOrganizationID).SetUserID(fixtures.OutsiderOscarID).SetRole(orgrole.Owner).
		Exec(ctx)
	require.ErrorIs(t, err, organizationfeed.ErrNeedsTransaction)

	// test writes: the plain client's removal of a role is the write the hook refuses outside a transaction
	_, err = client.OrganizationRole.Delete().Where(entorganizationrole.OrganizationID(fixtures.AcmeOrganizationID)).Exec(ctx)
	require.ErrorIs(t, err, organizationfeed.ErrNeedsTransaction)
}

// Positions commit in the order they are taken: each of two changes made at once waits for the
// feed's lock, so a reader that saved a cursor before them reads both past it, the one that
// committed first below the other.
func TestAReadersCursorMissesNeitherOfTwoChangesAtOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	cursor := top(t, env.DB)
	rename := func(id int64) func() error {
		return func() error {
			return env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
				// test writes: two renames at once are the subject
				return tx.Organization.UpdateOneID(id).SetName("Renamed at once").Exec(t.Context())
			})
		}
	}

	errs := env.QueueBehindKey(t, workspacefeed.LockKey,
		testhelper.Writer{Name: "acme", Run: rename(fixtures.AcmeOrganizationID)},
		testhelper.Writer{Name: "globex", Run: rename(fixtures.GlobexOrganizationID)},
	)

	require.NoError(t, errs["acme"])
	require.NoError(t, errs["globex"])
	first, second := positionOf(t, env.DB, fixtures.AcmeOrganizationID), positionOf(t, env.DB, fixtures.GlobexOrganizationID)
	assert.Greater(t, first, cursor)
	assert.Greater(t, second, first)
}

// Two instances that start at once both find Organizations outside the feed; only one positions
// them, so none takes a second position.
func TestTwoRunsAtOncePositionTheMissingOrganizationsOnce(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	// test writes: the state before the feed, which no operation makes
	_, err := env.Unscoped.OrganizationStanding.Delete().Exec(t.Context())
	require.NoError(t, err)
	position := func() error {
		return env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
			return organizationfeed.NewFeed().PositionMissing(t.Context(), tx)
		})
	}

	errs := env.QueueBehindKey(t, workspacefeed.LockKey,
		testhelper.Writer{Name: "one", Run: position},
		testhelper.Writer{Name: "other", Run: position},
	)

	require.NoError(t, errs["one"])
	require.NoError(t, errs["other"])
	organizationsNow, err := env.DB.Organization.Query().Order(ent.Asc(organization.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	var first []int64
	err = env.DB.OrganizationStanding.Query().
		Where(organizationstanding.FeedPosition(1)).
		Order(ent.Asc(organizationstanding.FieldOrganizationID)).
		Select(organizationstanding.FieldOrganizationID).Scan(t.Context(), &first)
	require.NoError(t, err)
	assert.Equal(t, organizationsNow, first)
}

// The placing step runs on every start and on a schedule: with every Organization in the feed it
// takes no lock.
func TestPositioningWithNothingMissingTakesNoLock(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())

	err := env.RunBesideKey(t, workspacefeed.LockKey, func() error {
		// test writes: the placing step is the operation under test
		return testhelper.Module[*organizations.Module](env).PlaceWorkspaces(t.Context())
	})

	require.NoError(t, err)
}
