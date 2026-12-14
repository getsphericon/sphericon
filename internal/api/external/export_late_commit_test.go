package external_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// A page never passes a row whose transaction has yet to commit (ADR 0251): these tests hold such a
// transaction open from a second connection, which only a committed env has.

// emails are the addresses of the Contacts of a page, in the order served.
func (p exportPage) emails() []string {
	return lo.Map(p.rows, func(r map[string]any, _ int) string {
		email, _ := r["email"].(string)
		return email
	})
}

// createContacts is the write of a Contact per address, in the transaction it runs in.
func createContacts(ctx context.Context, ts *ent.Scoped, addresses ...string) error {
	// test writes: Contacts whose transaction the test holds open or commits, to see when the stream delivers them
	return ts.Contact().CreateBulk(lo.Map(addresses, func(a string, _ int) *ent.ContactScopedCreate {
		// test writes: a Contact per address, the rows whose delivery the test watches
		return ts.Contact().Create().SetSource(contact.SourceManual).SetEmail(emailaddress.Address(a))
	})...).Exec(ctx)
}

func TestExportContactsStopsBeforeATransactionStillOpenAndDeliversItOnceCommitted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	c := exportContactsClient(t, env, fixtures.AcmeID)
	checkpoint := readExportContacts(t, c, "", 0)

	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "late@example.com")
	})
	waiting := readExportContacts(t, c, checkpoint.cursor, 0)

	assert.Empty(t, waiting.rows, "a row of a transaction still open is not delivered")
	assert.Equal(t, checkpoint.cursor, waiting.cursor, "the page returns the cursor it was given")

	release()
	committed := readExportContacts(t, c, checkpoint.cursor, 0)

	assert.Equal(t, []string{"late@example.com"}, committed.emails(), "the row comes once its transaction commits")
}

func TestExportContactsDoesNotPassALateCommitBehindATransactionThatStartedLaterAndCommittedEarlier(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	c := exportContactsClient(t, env, fixtures.AcmeID)
	checkpoint := readExportContacts(t, c, "", 0)
	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "first@example.com")
	})
	releaseSecond := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "second@example.com")
	})
	releaseSecond()

	waiting := readExportContacts(t, c, checkpoint.cursor, 0)
	assert.Empty(t, waiting.rows, "the row that committed earlier waits behind the one still open")
	assert.Equal(t, checkpoint.cursor, waiting.cursor)

	release()
	caughtUp := readExportContacts(t, c, checkpoint.cursor, 0)

	assert.Equal(t, []string{"first@example.com", "second@example.com"}, caughtUp.emails(), "neither is passed over, in the order they wrote")
}

func TestExportContactsResumesFromItsCursorWithoutReReading(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	c := exportContactsClient(t, env, fixtures.AcmeID)
	env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "one@example.com")
	})()
	first := readExportContacts(t, c, "", 0)
	require.Contains(t, first.emails(), "one@example.com")

	env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "two@example.com")
	})()
	next := readExportContacts(t, c, first.cursor, 0)

	assert.Equal(t, []string{"two@example.com"}, next.emails(), "only what was written since, nothing it already read")
}

func TestExportContactsBulkCreatesAndUpdatesStampTheirTransaction(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	s := env.DB.Scoped(fixtures.AcmeID)
	c := exportContactsClient(t, env, fixtures.AcmeID)
	checkpoint := readExportContacts(t, c, "", 0)

	release := env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		return createContacts(t.Context(), ts, "bulk-a@example.com", "bulk-b@example.com")
	})
	whileOpen := readExportContacts(t, c, checkpoint.cursor, 0)
	assert.Empty(t, whileOpen.rows, "a bulk create stamps its open transaction")
	release()
	created := readExportContacts(t, c, checkpoint.cursor, 0)
	require.ElementsMatch(t, []string{"bulk-a@example.com", "bulk-b@example.com"}, created.emails())

	release = env.HoldOpen(t, s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: a bulk update of every Contact, which the stream must deliver again once it commits
		return ts.Contact().Update().SetFirstName("Bulk").Exec(t.Context())
	})
	updatingNow := readExportContacts(t, c, created.cursor, 0)
	assert.Empty(t, updatingNow.rows, "a bulk update stamps its open transaction")
	release()
	updated := readExportContacts(t, c, created.cursor, 0)

	assert.ElementsMatch(t, append(checkpoint.emails(), created.emails()...), updated.emails(), "every updated Contact comes again")
	assert.Equal(t, "Bulk", updated.rows[0]["firstName"])
}
