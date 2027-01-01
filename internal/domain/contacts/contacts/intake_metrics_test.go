package contacts_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// contactWrites reads the counter of contact writes from a scrape taken now.
func contactWrites(t *testing.T) func(op, origin string) float64 {
	t.Helper()
	value := metricstest.ScrapeMetrics(t).Reader(t)
	return func(op, origin string) float64 {
		return value("contacts_writes_total", map[string]string{"op": op, "origin": origin})
	}
}

// A Contact made and edited from the frontend is counted under the manual origin: created once,
// updated once, and an enrichment that changes nothing is no write.
func TestContactWritesFromTheFrontendAreCountedUnderTheManualOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	m := testhelper.Module[*contacts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()

	// test writes: the Contact's creation and edit are the operations under test
	created, err := m.Create(ctx, acme, createdvia.Manual, contacts.CreateInput{Email: new("manual-person@example.com")})
	require.NoError(t, err)
	_, err = m.Update(ctx, acme, created.Contact.ID, contacts.UpdateInput{Origin: createdvia.Manual, Revision: &created.Contact.Revision, FirstName: patch.Set("Renamed")})
	require.NoError(t, err)
	_, err = m.Upsert(ctx, acme, createdvia.API, contacts.UpsertInput{Email: new("manual-person@example.com")})
	require.NoError(t, err)

	writes := contactWrites(t)
	assert.InDelta(t, 1, writes("created", "manual"), 0)
	assert.InDelta(t, 1, writes("updated", "manual"), 0)
	assert.Zero(t, writes("updated", "api"), "an upsert that adds nothing writes nothing")
}

// A Contact import counts the Contacts it creates and the ones it updates under the import origin.
func TestAnImportCountsItsContactWritesUnderTheImportOrigin(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	m := testhelper.Module[*contacts.Intake](env)

	out, err := m.Import(t.Context(), scoped.New(env.DB, fixtures.AcmeID), contacts.ImportInput{
		Cause: events.Import(7),
		Rows: []contacts.IntakeInput{
			{Email: new("imported-one@example.com")},
			{Email: new(fixtures.ContactAliceEmail), FirstName: patch.Set("Imported")},
		},
	})
	require.NoError(t, err)
	require.NoError(t, out.Items[0].Err)
	require.NoError(t, out.Items[1].Err)

	writes := contactWrites(t)
	assert.InDelta(t, 1, writes("created", "import"), 0)
	assert.InDelta(t, 1, writes("updated", "import"), 0)
}

// The Contact of a User, which the Instance writes to record what the User did, is counted as a
// write of the Instance, though its Created via is a Data source's.
func TestAUsersContactIsCountedCreatedByTheInstance(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)

	var written contacts.Result
	err := env.Bus.WithinScopedTx(t.Context(), scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) (err error) {
		written, err = testhelper.Module[*contacts.Module](env).UpsertUserIn(t.Context(), ts,
			contacts.UserContact{UserID: fixtures.OwnerJohnID, Name: fixtures.OwnerJohnName})
		return err
	})
	require.NoError(t, err)

	assert.Equal(t, createdvia.DataSource, written.Contact.CreatedVia)
	writes := contactWrites(t)
	assert.InDelta(t, 1, writes("created", "instance"), 0)
}

// An edit whose tag step fails is rolled back whole, so it counts no write: a Contact write is
// counted once its transaction committed, never inside it.
func TestAnEditThatIsRolledBackCountsNoContactWrite(t *testing.T) {
	env := testhelper.Setup(t)
	metricstest.StartMetrics(t)
	m := testhelper.Module[*contacts.Module](env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()

	// test writes: the edit that fails after the Contact's row is written is the operation under test
	_, err := m.Update(ctx, acme, fixtures.ContactAliceID, contacts.UpdateInput{
		Origin: createdvia.Manual, Revision: new(testhelper.ContactRevisionIn(ctx, t, acme, fixtures.ContactAliceID)),
		FirstName: patch.Set("Renamed"), Tags: patch.Set([]string{strings.Repeat("t", 1000)}),
	})
	require.ErrorContains(t, err, "name is too long")

	writes := contactWrites(t)
	assert.Zero(t, writes("updated", "manual"))
}

// Every edit says where it came from: one that names no origin is refused before it writes.
func TestAnEditWithoutAnOriginIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*contacts.Module](env)

	_, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.ContactAliceID, contacts.UpdateInput{FirstName: patch.Set("Renamed")})

	require.ErrorContains(t, err, "names the origin it came through")
}
