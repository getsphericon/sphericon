package usertombstones_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/usertombstones"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// A position taken outside a transaction would be a second statement: a crash between the two
// loses the change, and two of them can commit out of order. The plain client refuses such a
// change, so every path goes through a transaction; a Consent record is refused whatever its
// item, so a writer that forgets the transaction is caught on its first record.
func TestPlainClientRefusesAChangeToTheUserFeed(t *testing.T) {
	// env.DB is the plain client; a refusal that regressed would write inside the test's
	// transaction, which rolls back.
	client := testhelper.Setup(t).DB

	// test writes: the plain client's User create is the write the user feed hook refuses outside a transaction
	_, err := client.User.Create().SetName("Plain").SetEmail("plain@plain.test").Save(t.Context())
	require.ErrorIs(t, err, usertombstones.ErrNeedsTransaction)

	// test writes: the plain client's User rename is the write the user feed hook refuses outside a transaction
	err = client.User.UpdateOneID(fixtures.OutsiderOscarID).SetName("Renamed").Exec(t.Context())
	require.ErrorIs(t, err, usertombstones.ErrNeedsTransaction)

	// test writes: the plain client's User delete is the write the user feed hook refuses outside a transaction
	err = client.User.DeleteOneID(fixtures.OutsiderOscarID).Exec(t.Context())
	require.ErrorIs(t, err, usertombstones.ErrNeedsTransaction)

	// test writes: the plain client's consent record create is the write the user feed hook refuses outside a transaction
	_, err = client.ConsentRecord.Create().
		SetUserID(fixtures.OutsiderOscarID).SetVersionID(fixtures.ServiceTermsCurrentID).
		SetDecision(consentdecision.Accepted).SetSource(consentdecision.AccountSettings).
		Save(t.Context())
	require.ErrorIs(t, err, usertombstones.ErrNeedsTransaction)

	// test writes: the plain client's change of a Sign-up item's mailings consent is the write the user feed hook refuses outside a transaction
	err = client.SignupItem.UpdateOneID(fixtures.OperatorNewsID).SetMailingsConsent(true).Exec(t.Context())
	require.ErrorIs(t, err, usertombstones.ErrNeedsTransaction)
}

// A change to the feed takes its position in whatever transaction it runs in, not only the
// bus's: the change and its position commit together.
func TestAChangeInAnyTransactionTakesAUserFeedPosition(t *testing.T) {
	client := testhelper.Setup(t).DB
	ctx := t.Context()
	before := client.User.GetX(ctx, fixtures.OutsiderOscarID).FeedPosition
	tx, err := client.Tx(ctx)
	require.NoError(t, err)

	// test writes: a change to the User in a plain transaction taking a feed position is the subject
	err = tx.User.UpdateOneID(fixtures.OutsiderOscarID).SetName("Renamed").Exec(ctx)
	require.NoError(t, err)
	err = tx.Commit()
	require.NoError(t, err)

	after := client.User.GetX(ctx, fixtures.OutsiderOscarID).FeedPosition
	assert.Greater(t, after, before)
}
