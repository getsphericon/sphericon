package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func createDomain(t *testing.T, c *externalapi.Client, in externalapi.CreateSendingDomainInput) *externalapi.SendingDomainResource {
	t.Helper()
	// test writes: the Sending domain creation through /api is the operation under test: both callers assert what it returns or its audit entry
	created, err := c.SendingDomainsCreate(t.Context(), &in, externalapi.SendingDomainsCreateParams{})
	require.NoError(t, err)
	return &created.Response
}

func TestExternalSendingDomainsWritesNeedTheWriteScope(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	reader := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	id := entityIDString(fixtures.SendingDomainUnverifiedID)

	_, err := reader.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: "x.example.com"}, externalapi.SendingDomainsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = reader.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}, externalapi.SendingDomainsUpdateParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	_, err = reader.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	err = reader.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden)

	writer := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	_, err = writer.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusForbidden, "write does not imply read")
}

func TestExternalSendingDomainsCreateReturnsRecordsNeverTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)

	created := createDomain(t, c, externalapi.CreateSendingDomainInput{Domain: " Marketing.Example.COM. "})
	assert.Equal(t, "marketing.example.com", created.Domain)
	assert.Equal(t, "sphericon", created.DkimSelector)
	assert.False(t, created.Verified)
	assert.Equal(t, "sphericon._domainkey.marketing.example.com", created.DkimRecord.Host)
	assert.Contains(t, created.DkimRecord.Value, "v=DKIM1; k=rsa; p=")
	assert.Equal(t, "_dmarc.marketing.example.com", created.DmarcRecord.Host)

	row, err := env.DB.Scoped(fixtures.AcmeID).SendingDomain().Get(ctx, testhelper.Key(created.ID))
	require.NoError(t, err)
	assert.NotContains(t, row.DkimPrivateKeyEncrypted, "PRIVATE KEY", "the key is sealed at rest")

	get, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: created.ID})
	require.NoError(t, err)
	list, err := c.SendingDomainsList(ctx, externalapi.SendingDomainsListParams{})
	require.NoError(t, err)
	for name, v := range map[string]any{"create": created, "get": get, "list": list} {
		body, err := json.Marshal(v)
		require.NoError(t, err)
		assert.NotContains(t, string(body), "PRIVATE KEY", name)
		assert.NotContains(t, string(body), row.DkimPrivateKeyEncrypted, name)
	}
}

func TestExternalSendingDomainsCreateValidatesAndRefusesDuplicates(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)

	for _, in := range []externalapi.CreateSendingDomainInput{
		{Domain: "not a domain"},
		{Domain: "localhost"},
		{Domain: "10.0.0.1"},
		{Domain: "ok.example.com", DkimSelector: externalapi.NewOptString("bad selector!")},
	} {
		_, err := c.SendingDomainsCreate(ctx, &in, externalapi.SendingDomainsCreateParams{})
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "%+v", in)
	}

	_, err := c.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: "MAIL.acme.com"}, externalapi.SendingDomainsCreateParams{})
	testhelper.ExternalRefusal(t, err, http.StatusConflict)
}

func TestExternalSendingDomainsUpdateMovesTheSelectorAndUnverifies(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	id := entityIDString(fixtures.SendingDomainVerifiedID)

	same, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{}, externalapi.SendingDomainsUpdateParams{SendingDomainID: id})
	require.NoError(t, err)
	assert.True(t, same.Verified, "an empty update changes nothing")

	updated, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}, externalapi.SendingDomainsUpdateParams{SendingDomainID: id})
	require.NoError(t, err)
	assert.Equal(t, "s2", updated.DkimSelector)
	assert.Equal(t, "s2._domainkey.mail.acme.com", updated.DkimRecord.Host)
	assert.False(t, updated.Verified, "the new record is not published yet")
	assert.False(t, updated.VerificationLostAt.Null, "the loss is visible in the API")
	assert.False(t, updated.VerifiedAt.Null, "when it was verified is kept")
	assert.Equal(t, fixtures.SendingDomainVerifiedDomain, updated.Domain, "the name is immutable")

	_, err = c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("bad selector!")}, externalapi.SendingDomainsUpdateParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

func TestExternalSendingDomainsVerifyRunsALiveCheckAndReportsIt(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	id := entityIDString(fixtures.SendingDomainUnverifiedID)

	accepted, err := c.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: id})
	require.NoError(t, err)
	assert.False(t, accepted.Verified, "the test DNS publishes nothing, and the caller cannot set verified")

	got, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: id})
	require.NoError(t, err)
	_, checked := got.LastCheckedAt.Get()
	assert.True(t, checked, "the live check ran and is reported")
}

// A Sending domain says when its DMARC record was found, the bulk-ready signal (ADR 0012).
// Fixtures: mail.acme.com has a DMARC record found; news.acme.com was never checked.
func TestExternalSendingDomainsSayWhenTheDMARCRecordWasFound(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)

	bulk, err := c.SendingDomainsGet(t.Context(), externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)})
	require.NoError(t, err)
	fresh, err := c.SendingDomainsGet(t.Context(), externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(fixtures.SendingDomainUnverifiedID)})
	require.NoError(t, err)

	_, bulkReady := bulk.DmarcFoundAt.Get()
	_, freshReady := fresh.DmarcFoundAt.Get()
	assert.True(t, bulkReady)
	assert.False(t, freshReady)
}

func listedSendingDomainIDs(t *testing.T, c *externalapi.Client) []externalapi.EntityID {
	t.Helper()
	list, err := c.SendingDomainsList(t.Context(), externalapi.SendingDomainsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	ids := make([]externalapi.EntityID, len(list.Items))
	for i := range list.Items {
		ids[i] = list.Items[i].ID
	}
	return ids
}

// /api deletes a Sending domain for good: it leaves the list, stays readable by id, and its name is
// free to add again.
func TestExternalSendingDomainsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	id := entityIDString(fixtures.SendingDomainUnverifiedID)

	err := c.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: id})
	require.NoError(t, err)
	listed := listedSendingDomainIDs(t, c)
	assert.NotContains(t, listed, id)

	deleted, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: id})
	require.NoError(t, err)
	assert.False(t, deleted.DiscardedAt.IsNull())

	_, err = c.SendingDomainsCreate(ctx, &externalapi.CreateSendingDomainInput{Domain: fixtures.SendingDomainUnverifiedDomain}, externalapi.SendingDomainsCreateParams{})
	require.NoError(t, err)
}

// A deleted Sending domain is read, never changed (ADR 0100): an edit, even an empty or an invalid
// one, and Verify answer 404, and Get still answers.
func TestExternalSendingDomainsDeletedOneIsReadOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	id := entityIDString(fixtures.SendingDomainArchivedID)

	for _, in := range []externalapi.UpdateSendingDomainInput{
		{DkimSelector: externalapi.NewOptString("s2")},
		{},
		{DkimSelector: externalapi.NewOptString("bad selector!")},
	} {
		_, err := c.SendingDomainsUpdate(ctx, &in, externalapi.SendingDomainsUpdateParams{SendingDomainID: id})
		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	}

	_, err := c.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: id})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	row, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: id})
	require.NoError(t, err)
	assert.Equal(t, "sphericon", row.DkimSelector, "the refused edit left it as it was")
	assert.True(t, row.LastCheckedAt.Null, "no check ran")
}

func TestExternalSendingDomainsStayInTheirWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)
	foreign := entityIDString(fixtures.SendingDomainGlobexID)

	_, err := c.SendingDomainsGet(ctx, externalapi.SendingDomainsGetParams{SendingDomainID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}, externalapi.SendingDomainsUpdateParams{SendingDomainID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	_, err = c.SendingDomainsVerify(ctx, externalapi.SendingDomainsVerifyParams{SendingDomainID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	err = c.SendingDomainsDelete(ctx, externalapi.SendingDomainsDeleteParams{SendingDomainID: foreign})
	testhelper.ExternalRefusal(t, err, http.StatusNotFound)

	kept, err := env.DB.Scoped(fixtures.GlobexID).SendingDomain().Query().IDs(ctx)
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.SendingDomainGlobexID}, kept, "the foreign row survives")
}

// The default Reply-To (ADR 0257) is set and read back on create and update, cleared by a null, kept
// by a body that leaves it out, refused when it is no bare address, and never moves the verification.
func TestExternalSendingDomainsDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead, apitokens.ScopeSendingDomainsWrite)

	created := createDomain(t, c, externalapi.CreateSendingDomainInput{
		Domain: "replies.example.com", DefaultReplyTo: externalapi.NewOptNilEmailAddress("Help@Example.com"),
	})
	assert.Equal(t, externalapi.NewNilEmailAddress("help@example.com"), created.DefaultReplyTo)

	id := entityIDString(fixtures.SendingDomainVerifiedID)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: id}
	set, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{
		DefaultReplyTo: externalapi.NewOptNilEmailAddress("team@example.com"),
	}, params)
	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEmailAddress("team@example.com"), set.DefaultReplyTo)
	assert.True(t, set.Verified, "a verified domain stays verified")
	assert.True(t, set.VerificationLostAt.Null)

	kept, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{}, params)
	require.NoError(t, err)
	assert.Equal(t, set.DefaultReplyTo, kept.DefaultReplyTo)

	var nullReplyTo externalapi.OptNilEmailAddress
	nullReplyTo.SetToNull()
	cleared, err := c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{DefaultReplyTo: nullReplyTo}, params)
	require.NoError(t, err)
	assert.True(t, cleared.DefaultReplyTo.IsNull())

	for _, bad := range []string{"not an address", "Help Desk <help@example.com>"} {
		_, err = c.SendingDomainsUpdate(ctx, &externalapi.UpdateSendingDomainInput{
			DefaultReplyTo: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(bad)),
		}, params)
		testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "%q", bad)
	}
}
