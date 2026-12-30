package server_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// A door that hears an address from somebody who proved nothing creates a Contact whose address is
// not verified (ADR 0428): an Identify with the public key, a form submit and an Event of someone new.
func TestNoDoorOfAnUnprovenAddressVerifiesIt(t *testing.T) {
	for name, tc := range map[string]struct {
		via   createdvia.Via
		enter func(t *testing.T, env *testhelper.TestEnv, email string)
	}{
		"an Identify": {createdvia.Tracker, func(t *testing.T, env *testhelper.TestEnv, email string) {
			t.Helper()
			// test writes: the Identify that creates the Contact is the operation under test
			err := env.CollectAcme(t).CollectIdentifyCreate(t.Context(), &collectapi.CollectIdentifyInput{
				VisitorID: "door-visitor", Email: collectapi.NewOptNilEmailAddress(collectapi.EmailAddress(email)),
			})
			require.NoError(t, err)
		}},
		"a form submit": {createdvia.OnsiteForm, func(t *testing.T, env *testhelper.TestEnv, email string) {
			t.Helper()
			formID := testhelper.EID[siteapi.EntityID](fixtures.OnsiteFormAcmeGraceID)
			// test writes: expose the form whose submit is the operation under test
			_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteOnsiteFormsPublish(t.Context(), &siteapi.RevisionInput{Revision: 1},
				siteapi.SiteOnsiteFormsPublishParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), OnsiteFormID: formID})
			require.NoError(t, err)
			version := displayedFormVersion(t, env, fixtures.AcmeCollectKey, formID)
			submitted := submitDisplayedForm(t, env, formID, version, fixtures.AcmeCollectKey, "door-of-a-form-filling", "", email, false)
			require.Equal(t, http.StatusOK, submitted.Code, submitted.Body.String())
		}},
		"an Event": {createdvia.DataSource, func(t *testing.T, env *testhelper.TestEnv, email string) {
			t.Helper()
			// test writes: the Event that creates the Contact is the operation under test
			_, err := env.ExternalScoped(t, apitokens.ScopeEventsWrite).EventsCreate(t.Context(), &externalapi.RecordEventsInput{
				Events: []externalapi.EventInput{{Action: "signup", Email: externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(email))}},
			}, externalapi.EventsCreateParams{})
			require.NoError(t, err)
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			const email = "through-the-door@example.com"

			tc.enter(t, env, email)

			created, err := env.Unscoped.Contact.Query().
				Where(contact.WorkspaceID(fixtures.AcmeID), contact.Email(emailaddress.Address(email))).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, tc.via, created.CreatedVia)
			assert.Nil(t, contacts.VerificationOf(created))
		})
	}
}
