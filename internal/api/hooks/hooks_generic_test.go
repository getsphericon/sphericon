package hooks_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The hook over HTTP for an SMTP Integration on the `generic` Inbound adapter (ADR 0254), made the
// way a member makes it: through the Site API, with its secret and the declaration of what its
// sender reports. It does what the `generic` adapter does, which hooks_test.go holds.

// genericIntegration creates an SMTP Integration of Acme on the generic adapter and returns its
// ingest key.
func genericIntegration(t *testing.T, env *testhelper.TestEnv, reports ...siteapi.GenericReport) string {
	t.Helper()
	if reports == nil {
		reports = []siteapi.GenericReport{}
	}
	// test writes: the Integration on the generic adapter is the state every hook case starts from
	created, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteIntegrationsCreate(t.Context(), &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Generic relay"),
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewSiteSmtpConfigInputSiteCreateIntegrationConfigInputSum(siteapi.SiteSmtpConfigInput{
				Kind: siteapi.SiteSmtpConfigInputKindSMTP, Host: "relay.example.com", Port: 587, Username: "mailer", Password: "pw", From: "noreply@codebasics.dev",
			}),
		},
		Inbound: siteapi.NewOptNilSiteCreateInboundInput(siteapi.SiteCreateInboundInput{OneOf: siteapi.NewSiteCreateGenericInboundInputSiteCreateInboundInputSum(siteapi.SiteCreateGenericInboundInput{
			Adapter: siteapi.SiteCreateGenericInboundInputAdapterGeneric, Secret: siteapi.NewSecret(secretA), Reports: reports,
		})}),
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	return created.HookUrl[strings.LastIndex(created.HookUrl, "/")+1:]
}

func TestGenericAdapterHookSuppressesASignedHardBounce(t *testing.T) {
	env := setupHooks(t)
	key := genericIntegration(t, env)

	body := failureBody("evt_1", strings.ToUpper(fixtures.ContactAliceEmail), true)
	body = strings.TrimSuffix(body, "}") + `,"reason":"content"}`
	rec := signedPost(t, env, key, secretA, "msg_1", body)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())

	got := failuresFor(t, env, fixtures.ContactAliceEmail)
	actions := deliveryActions(got)
	require.Equal(t, []string{systemevent.EmailBounced}, actions)
	bounce := got[0]
	assert.Equal(t, systemevent.BounceKindHard, bounce.BounceKind)
	assert.EqualValues(t, fixtures.ContactAliceID, bounce.ContactID)
	assert.Equal(t, "codebasics.dev", bounce.SendingDomain)
	assert.Equal(t, "generic", bounce.Provider)
	addressSuppressed := suppressed(t, env, fixtures.ContactAliceEmail)
	assert.True(t, addressSuppressed)
}

func TestGenericAdapterHookAnswers403BeforeParsingABadlySignedBody(t *testing.T) {
	env := setupHooks(t)
	key := genericIntegration(t, env)

	otherSecret := signedPost(t, env, key, secretB, "msg_1", `not json`)
	unsigned := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/hooks/"+key, strings.NewReader(`not json`))
	unsignedRec := env.Serve(unsigned)
	signedGarbage := signedPost(t, env, key, secretA, "msg_2", `not json`)

	failures := failuresFor(t, env, fixtures.ContactAliceEmail)
	assert.Equal(t, http.StatusForbidden, otherSecret.Code, "a signature of another secret is refused before the body is read")
	assert.Equal(t, http.StatusForbidden, unsignedRec.Code)
	assert.Equal(t, http.StatusBadRequest, signedGarbage.Code, "only a verified body is parsed")
	assert.Empty(t, failures)
}

// What the Integration declared decides whether mail through it counts in the Complaint rate: a
// complaint and a delivery through an Integration that declared both are the rate's numerator and
// denominator, and through one that declared nothing they are in neither.
func TestGenericAdapterCountsInTheComplaintRateWhatItsIntegrationDeclared(t *testing.T) {
	for name, tc := range map[string]struct {
		reports     []siteapi.GenericReport
		numerator   int64
		denominator int64
	}{
		"nothing declared": {nil, 0, 0},
		"both declared":    {[]siteapi.GenericReport{siteapi.GenericReportComplaint, siteapi.GenericReportDelivery}, 1, 1},
	} {
		t.Run(name, func(t *testing.T) {
			env, clock := setupComplaintRate(t, 1)
			key := genericIntegration(t, env, tc.reports...)
			delivery := signedPost(t, env, key, secretA, "msg_dlv",
				`{"id":"evt_dlv","destination":"pat@yahoo-family.test","kind":"delivery","sending_domain":"codebasics.dev"}`)
			require.Equal(t, http.StatusOK, delivery.Code, delivery.Body.String())
			complaint := signedPost(t, env, key, secretA, "msg_cmp",
				`{"id":"evt_cmp","destination":"pat@yahoo-family.test","kind":"complaint","sending_domain":"codebasics.dev"}`)
			require.Equal(t, http.StatusOK, complaint.Code, complaint.Body.String())
			clock.Advance(60e9)
			env.LookUpMailboxProviders(t)

			rates := apiCodebasicsRates(t, env)

			complained := suppressed(t, env, "pat@yahoo-family.test")

			assert.True(t, complained, "the complaint is stored whatever is declared")
			assert.EqualValues(t, tc.numerator, rates.ComplaintRate.Numerator)
			assert.EqualValues(t, tc.denominator, rates.ComplaintRate.Denominator)
		})
	}
}
