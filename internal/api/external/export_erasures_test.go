package external_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/erasure"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func readExportErasures(t *testing.T, c *externalapi.Client, cursor string) exportPage {
	t.Helper()
	return readExportStream(t, c, erasuresStream, cursor, 0)
}

// hexSHA256 is the documented hash of a key: lowercase hex of SHA-256.
func hexSHA256(s string) string {
	sum := sha256.Sum256([]byte(s))
	return hex.EncodeToString(sum[:])
}

// rowWithEmailHash finds the row that matched on an address, by its hash.
func rowWithEmailHash(p exportPage, address string) map[string]any {
	for _, r := range p.rows {
		if r["emailHash"] == hexSHA256(address) {
			return r
		}
	}
	return nil
}

func TestExportErasuresAnnouncesAnErasureByContact(t *testing.T) {
	env := testhelper.Setup(t)
	eraseErasable(t, env)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := readExportErasures(t, exportClient(t, env, fixtures.InitechID), "")

	row := rowWithEmailHash(page, fixtures.ContactErasableEmail)
	require.NotNil(t, row, "the Erasure left a row")
	assert.Equal(t, testhelper.ID(300), row["contactId"])
	assert.Equal(t, "user-erin-300", row["subjectId"])
	assert.Equal(t, []any{map[string]any{"visitorId": "vis-erasable-laptop", "namespace": "tracker"}}, row["visitors"])
	assert.Equal(t, hexSHA256("+14155550300"), row["phoneHash"])
	assert.NotEmpty(t, row["erasedAt"])
}

func TestExportErasuresNeverCarryTheAddressOrThePhone(t *testing.T) {
	env := testhelper.Setup(t)
	eraseErasable(t, env)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	rows, err := env.Unscoped.Erasure.Query().All(t.Context())
	require.NoError(t, err)
	stored, err := json.Marshal(rows)
	require.NoError(t, err)

	assert.NotContains(t, string(stored), fixtures.ContactErasableEmail)
	assert.NotContains(t, string(stored), "14155550300")
}

func TestExportErasuresAnnouncesAnErasureByAddressAlone(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	// test writes: the erasure by address alone is the operation whose announcement the test asserts
	err := olga.SiteContactsErase(t.Context(), siteapi.SiteContactsEraseParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID),
		Email:       " " + fixtures.OutboundMessageStrangerDestination + " ",
	})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := readExportErasures(t, exportClient(t, env, fixtures.InitechID), "")

	row := rowWithEmailHash(page, fixtures.OutboundMessageStrangerDestination)
	require.NotNil(t, row, "an address that matched no Contact still yields a row")
	assert.Nil(t, row["contactId"])
	assert.Nil(t, row["phoneHash"])
	assert.Empty(t, row["subjectId"], "the address is not echoed as a subject id")
	assert.Equal(t, []any{}, row["visitors"])
}

func TestExportErasuresRedeliveryWritesOneRow(t *testing.T) {
	env := testhelper.Setup(t)
	eraseErasable(t, env)

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	env.RetryJobs(t, testhelper.EditionJobs...)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	erased, err := env.Unscoped.Erasure.Query().Where(erasure.WorkspaceID(fixtures.InitechID)).All(t.Context())
	require.NoError(t, err)
	erasedContacts := lo.Map(erased, func(e *ent.Erasure, _ int) int64 { return lo.FromPtr(e.ContactID) })
	assert.Equal(t, []int64{fixtures.ContactErasableID}, erasedContacts, "the redelivered Erasure writes one row")
}

func TestExportErasuresUnlicensedStoresNothing(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	eraseErasable(t, env)

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	erased, err := env.Unscoped.Erasure.Query().Where(erasure.WorkspaceID(fixtures.InitechID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, erased)
}

func TestExportErasuresAnswers404WithoutTheLicense(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())

	_, err := exportClient(t, env, fixtures.InitechID).ExportErasures(t.Context(), externalapi.ExportErasuresParams{})

	testhelper.ExternalRefusal(t, err, http.StatusNotFound)
}

func TestExportErasuresNeedTheExportReadScope(t *testing.T) {
	env := testhelper.Setup(t)
	for _, scopes := range [][]apitokens.Scope{{}, {apitokens.ScopeContactsErase}, {apitokens.ScopeContactsRead, apitokens.ScopeEventsRead, apitokens.ScopeAuditRead}} {
		c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, scopes...))
		_, err := c.ExportErasures(t.Context(), externalapi.ExportErasuresParams{})
		testhelper.ExternalRefusal(t, err, http.StatusForbidden, "scopes %v are refused", scopes)
	}
}

func TestExportErasuresRefuseAMalformedCursor(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := exportClient(t, env, fixtures.InitechID).ExportErasures(t.Context(), externalapi.ExportErasuresParams{
		Cursor: externalapi.NewOptString("not-a-cursor"),
	})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExportErasuresNeverReadAnotherWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	acme := readExportErasures(t, exportClient(t, env, fixtures.AcmeID), "")
	globex := readExportErasures(t, exportClient(t, env, fixtures.GlobexID), "")

	globexIDs := globex.ids()
	require.Equal(t, []int64{fixtures.GlobexErasureID}, globexIDs)
	acmeRow := acme.row(fixtures.GlobexErasureID)
	assert.Nil(t, acmeRow, "Acme never sees Globex's row")
}

// The same text in two namespaces is two Visitors: the row of an Erasure names the namespace of each
// visitor id it erased, so a consumer deletes the rows of that namespace alone (ADR 0236).
func TestExportErasuresNamesTheNamespaceOfAnErasedVisitor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scoped := env.DB.Scoped(fixtures.AcmeID)
	rudder := int64(fixtures.EventSourceAcmeRudderStackID)
	const anonymousID = "rudder-anonymous-id"
	// test writes: the Event source Visitor the erasure is asserted to name the namespace of
	require.NoError(t, testhelper.Module[*eventrecording.Module](env).RecordAnonymous(ctx, scoped, eventrecording.AnonymousInput{
		EventSourceID: rudder, VisitorID: anonymousID, Action: "Platform Viewed"}))

	err := env.ExternalScoped(t, apitokens.ScopeContactsErase).ContactErasuresCreate(ctx, &externalapi.ContactErasureInput{
		VisitorId:        externalapi.NewOptString(anonymousID),
		VisitorNamespace: externalapi.NewOptVisitorNamespace(externalapi.VisitorNamespaceRudderstack),
	}, externalapi.ContactErasuresCreateParams{})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := readExportErasures(t, exportClient(t, env, fixtures.AcmeID), "")
	visitors := lo.Map(page.rows, func(r map[string]any, _ int) any { return r["visitors"] })
	assert.Contains(t, visitors, any([]any{map[string]any{"visitorId": anonymousID, "namespace": "rudderstack"}}))
}
