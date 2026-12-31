package organizationfeed_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entorganizationrole "github.com/getsphericon/sphericon/ent/organizationrole"
	"github.com/getsphericon/sphericon/ent/organizationstanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationfeed"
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
