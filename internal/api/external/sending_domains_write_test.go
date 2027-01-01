package external_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/sendingdomain"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// fakeExternalNewSendingDomainForm is a valid form of a new Sending domain filled from faker.
func fakeExternalNewSendingDomainForm(faker *gofakeit.Faker) *externalapi.CreateSendingDomainInput {
	return &externalapi.CreateSendingDomainInput{Domain: "mail-" + faker.Regex("[a-z]{10}") + ".example.com"}
}

// storedSendingDomain is the Sending domain with the id as stored.
func storedSendingDomain(t *testing.T, env *testhelper.TestEnv, id int64) *ent.SendingDomain {
	t.Helper()
	row, err := env.Unscoped.SendingDomain.Get(t.Context(), id)
	require.NoError(t, err)
	return row
}

// acmeSendingDomainNames are the domains Acme holds, the deleted ones too.
func acmeSendingDomainNames(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	names, err := env.Unscoped.SendingDomain.Query().
		Where(sendingdomain.WorkspaceID(fixtures.AcmeID)).Select(sendingdomain.FieldDomain).Strings(t.Context())
	require.NoError(t, err)
	return names
}

func TestExternalSendingDomainsCreateReturnsRecordsNeverTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	form := &externalapi.CreateSendingDomainInput{Domain: " Marketing.Example.COM. "}

	created, err := c.SendingDomainsCreate(t.Context(), form, externalapi.SendingDomainsCreateParams{})

	require.NoError(t, err)
	domain := created.Response
	assert.Equal(t, "marketing.example.com", domain.Domain)
	assert.Equal(t, "sphericon", domain.DkimSelector)
	assert.False(t, domain.Verified)
	assert.Equal(t, "sphericon._domainkey.marketing.example.com", domain.DkimRecord.Host)
	assert.Contains(t, domain.DkimRecord.Value, "v=DKIM1; k=rsa; p=")
	assert.Equal(t, "_dmarc.marketing.example.com", domain.DmarcRecord.Host)
	stored := storedSendingDomain(t, env, testhelper.Key(domain.ID))
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Equal(t, "marketing.example.com", stored.Domain)
	assert.Equal(t, "sphericon", stored.DkimSelector)
	assert.NotContains(t, stored.DkimPrivateKeyEncrypted, "PRIVATE KEY", "the key is sealed at rest")
	body, err := json.Marshal(domain)
	require.NoError(t, err)
	answered := string(body)
	assert.NotContains(t, answered, "PRIVATE KEY")
	assert.NotContains(t, answered, stored.DkimPrivateKeyEncrypted)
}

func TestExternalSendingDomainsGetNeverReturnsTheKey(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	params := externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}

	domain, err := c.SendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	body, err := json.Marshal(domain)
	require.NoError(t, err)
	answered := string(body)
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.NotContains(t, answered, "PRIVATE KEY")
	assert.NotContains(t, answered, stored.DkimPrivateKeyEncrypted)
}

// The list holds the Workspace's domains that are not deleted, and no key.
func TestExternalSendingDomainsListNeverReturnsAKeyOrADeletedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	params := externalapi.SendingDomainsListParams{PageSize: externalapi.NewOptInt32(100)}

	list, err := c.SendingDomainsList(t.Context(), params)

	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		fixtures.SendingDomainVerifiedDomain, fixtures.SendingDomainUnverifiedDomain, fixtures.SendingDomainCodebasicsDomain,
		fixtures.SendingDomainLaunchDomain, fixtures.SendingDomainLostDomain,
	}, lo.Map(list.Items, func(d externalapi.SendingDomainResource, _ int) string { return d.Domain }))
	body, err := json.Marshal(list)
	require.NoError(t, err)
	answered := string(body)
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.NotContains(t, answered, "PRIVATE KEY")
	assert.NotContains(t, answered, stored.DkimPrivateKeyEncrypted)
}

func TestExternalSendingDomainsCreateRefusesWhatCannotBeOne(t *testing.T) {
	for name, tc := range map[string]struct {
		domain, selector string
		status           int
	}{
		"words":                        {"not a domain", "sphericon", http.StatusBadRequest},
		"a single label":               {"localhost", "sphericon", http.StatusBadRequest},
		"an address":                   {"10.0.0.1", "sphericon", http.StatusBadRequest},
		"a selector with a space":      {"ok.example.com", "bad selector!", http.StatusBadRequest},
		"one the Workspace has, cased": {"MAIL.acme.com", "sphericon", http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
			form := &externalapi.CreateSendingDomainInput{Domain: tc.domain, DkimSelector: externalapi.NewOptString(tc.selector)}
			before := acmeSendingDomainNames(t, env)

			_, err := c.SendingDomainsCreate(t.Context(), form, externalapi.SendingDomainsCreateParams{})

			testhelper.ExternalRefusal(t, err, tc.status)
			kept := acmeSendingDomainNames(t, env)
			assert.ElementsMatch(t, before, kept)
		})
	}
}

func TestExternalSendingDomainsAnEmptyUpdateKeepsTheVerification(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}

	domain, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{}, params)

	require.NoError(t, err)
	assert.True(t, domain.Verified)
	assert.Equal(t, externalapi.NewNilEmailAddress("help@mail.acme.com"), domain.DefaultReplyTo, "a body without it keeps it")
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	verified := sendingdomains.IsVerified(stored)
	assert.True(t, verified)
	assert.Equal(t, "sphericon", stored.DkimSelector)
	assert.Equal(t, new(emailaddress.Address("help@mail.acme.com")), stored.DefaultReplyTo)
}

func TestExternalSendingDomainsUpdateMovesTheSelectorAndUnverifies(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}
	form := &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}

	domain, err := c.SendingDomainsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, "s2", domain.DkimSelector)
	assert.Equal(t, "s2._domainkey.mail.acme.com", domain.DkimRecord.Host)
	assert.False(t, domain.Verified, "the new record is not published yet")
	assert.False(t, domain.VerificationLostAt.Null, "the loss is visible in the API")
	assert.False(t, domain.VerifiedAt.Null, "when it was verified is kept")
	assert.Equal(t, fixtures.SendingDomainVerifiedDomain, domain.Domain, "the name is immutable")
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.Equal(t, "s2", stored.DkimSelector)
	verified := sendingdomains.IsVerified(stored)
	assert.False(t, verified)
}

func TestExternalSendingDomainsUpdateRefusesABadSelector(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}
	form := &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("bad selector!")}

	_, err := c.SendingDomainsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.Equal(t, "sphericon", stored.DkimSelector)
	verified := sendingdomains.IsVerified(stored)
	assert.True(t, verified)
}

// The caller cannot set verified: the check is live, and the test DNS publishes nothing.
func TestExternalSendingDomainsVerifyRunsALiveCheckAndReportsIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsVerifyParams{SendingDomainID: entityIDString(fixtures.SendingDomainUnverifiedID)}

	domain, err := c.SendingDomainsVerify(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.Verified)
	_, checked := domain.LastCheckedAt.Get()
	assert.True(t, checked, "the live check ran and is reported")
	stored := storedSendingDomain(t, env, fixtures.SendingDomainUnverifiedID)
	assert.NotNil(t, stored.LastCheckedAt)
	verified := sendingdomains.IsVerified(stored)
	assert.False(t, verified)
}

// A Sending domain says when its DMARC record was found, the bulk-ready signal (ADR 0012).
// Fixtures: mail.acme.com has a DMARC record found; news.acme.com was never checked.
func TestExternalSendingDomainsSayWhenTheDMARCRecordWasFound(t *testing.T) {
	for name, tc := range map[string]struct {
		id    int64
		found bool
	}{
		"a record was found": {fixtures.SendingDomainVerifiedID, true},
		"never checked":      {fixtures.SendingDomainUnverifiedID, false},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
			params := externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(tc.id)}

			domain, err := c.SendingDomainsGet(t.Context(), params)

			require.NoError(t, err)
			_, found := domain.DmarcFoundAt.Get()
			assert.Equal(t, tc.found, found)
		})
	}
}

// /api deletes a Sending domain for good: it leaves the list and stays readable by id.
func TestExternalSendingDomainsDelete(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsDeleteParams{SendingDomainID: entityIDString(fixtures.SendingDomainUnverifiedID)}

	err := c.SendingDomainsDelete(t.Context(), params)

	require.NoError(t, err)
	stored := storedSendingDomain(t, env, fixtures.SendingDomainUnverifiedID)
	assert.NotNil(t, stored.DiscardedAt)
}

func TestExternalSendingDomainsADeletedOneIsStillRead(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsRead)
	params := externalapi.SendingDomainsGetParams{SendingDomainID: entityIDString(fixtures.SendingDomainArchivedID)}

	domain, err := c.SendingDomainsGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, domain.DiscardedAt.IsNull())
	assert.Equal(t, "sphericon", domain.DkimSelector)
}

func TestExternalSendingDomainsTheNameOfADeletedOneIsFree(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	form := fakeExternalNewSendingDomainForm(gofakeit.New(1))
	form.Domain = fixtures.SendingDomainArchivedDomain

	created, err := c.SendingDomainsCreate(t.Context(), form, externalapi.SendingDomainsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, fixtures.SendingDomainArchivedDomain, created.Response.Domain)
	assert.NotEqual(t, entityIDString(fixtures.SendingDomainArchivedID), created.Response.ID)
	stored := storedSendingDomain(t, env, testhelper.Key(created.Response.ID))
	assert.Nil(t, stored.DiscardedAt)
}

// A deleted Sending domain is read, never changed (ADR 0100): an edit, even an empty or an invalid
// one, and Verify answer 404.
func TestExternalSendingDomainsDeletedOneIsReadOnly(t *testing.T) {
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainArchivedID)}
	for name, write := range map[string]func(*testing.T, *externalapi.Client) error{
		"an edit": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")}, params)
			return err
		},
		"an empty edit": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{}, params)
			return err
		},
		"an invalid edit": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("bad selector!")}, params)
			return err
		},
		"a verification": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsVerify(t.Context(), externalapi.SendingDomainsVerifyParams{SendingDomainID: params.SendingDomainID})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)

			err := write(t, c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			stored := storedSendingDomain(t, env, fixtures.SendingDomainArchivedID)
			assert.Equal(t, "sphericon", stored.DkimSelector)
			assert.Nil(t, stored.LastCheckedAt, "no check ran")
		})
	}
}

func TestExternalSendingDomainsStayInTheirWorkspace(t *testing.T) {
	foreign := entityIDString(fixtures.SendingDomainGlobexID)
	for name, call := range map[string]func(*testing.T, *externalapi.Client) error{
		"reading": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsGet(t.Context(), externalapi.SendingDomainsGetParams{SendingDomainID: foreign})
			return err
		},
		"editing": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{DkimSelector: externalapi.NewOptString("s2")},
				externalapi.SendingDomainsUpdateParams{SendingDomainID: foreign})
			return err
		},
		"verifying": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			_, err := c.SendingDomainsVerify(t.Context(), externalapi.SendingDomainsVerifyParams{SendingDomainID: foreign})
			return err
		},
		"deleting": func(t *testing.T, c *externalapi.Client) error {
			t.Helper()
			return c.SendingDomainsDelete(t.Context(), externalapi.SendingDomainsDeleteParams{SendingDomainID: foreign})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite, apitokens.ScopeSendingDomainsRead)
			before := storedSendingDomain(t, env, fixtures.SendingDomainGlobexID)

			err := call(t, c)

			testhelper.ExternalRefusal(t, err, http.StatusNotFound)
			kept := storedSendingDomain(t, env, fixtures.SendingDomainGlobexID)
			assert.Equal(t, before.DkimSelector, kept.DkimSelector)
			assert.Equal(t, before.LastCheckedAt, kept.LastCheckedAt)
			assert.Nil(t, kept.DiscardedAt)
		})
	}
}

// The default Reply-To (ADR 0257) is stored lowercased on create.
func TestExternalSendingDomainsCreateTakesADefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	form := fakeExternalNewSendingDomainForm(gofakeit.New(1))
	form.DefaultReplyTo = externalapi.NewOptNilEmailAddress("Help@Example.com")

	created, err := c.SendingDomainsCreate(t.Context(), form, externalapi.SendingDomainsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEmailAddress("help@example.com"), created.Response.DefaultReplyTo)
	stored := storedSendingDomain(t, env, testhelper.Key(created.Response.ID))
	assert.Equal(t, form.Domain, stored.Domain)
	assert.Equal(t, new(emailaddress.Address("help@example.com")), stored.DefaultReplyTo)
}

// A new default Reply-To never moves the verification.
func TestExternalSendingDomainsUpdateSetsTheDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}
	form := &externalapi.UpdateSendingDomainInput{DefaultReplyTo: externalapi.NewOptNilEmailAddress("team@example.com")}

	domain, err := c.SendingDomainsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewNilEmailAddress("team@example.com"), domain.DefaultReplyTo)
	assert.True(t, domain.Verified, "a verified domain stays verified")
	assert.True(t, domain.VerificationLostAt.Null)
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.Equal(t, new(emailaddress.Address("team@example.com")), stored.DefaultReplyTo)
	verified := sendingdomains.IsVerified(stored)
	assert.True(t, verified)
}

func TestExternalSendingDomainsUpdateClearsTheDefaultReplyTo(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
	params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}
	var null externalapi.OptNilEmailAddress
	null.SetToNull()

	domain, err := c.SendingDomainsUpdate(t.Context(), &externalapi.UpdateSendingDomainInput{DefaultReplyTo: null}, params)

	require.NoError(t, err)
	assert.True(t, domain.DefaultReplyTo.IsNull())
	stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
	assert.Nil(t, stored.DefaultReplyTo)
}

func TestExternalSendingDomainsUpdateRefusesAReplyToThatIsNoBareAddress(t *testing.T) {
	for name, address := range map[string]externalapi.EmailAddress{
		"words":          "not an address",
		"a display name": "Help Desk <help@example.com>",
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, apitokens.ScopeSendingDomainsWrite)
			params := externalapi.SendingDomainsUpdateParams{SendingDomainID: entityIDString(fixtures.SendingDomainVerifiedID)}
			form := &externalapi.UpdateSendingDomainInput{DefaultReplyTo: externalapi.NewOptNilEmailAddress(address)}

			_, err := c.SendingDomainsUpdate(t.Context(), form, params)

			testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			stored := storedSendingDomain(t, env, fixtures.SendingDomainVerifiedID)
			assert.Equal(t, new(emailaddress.Address("help@mail.acme.com")), stored.DefaultReplyTo)
		})
	}
}
