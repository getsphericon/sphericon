package external_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// ADR 0428: an Event says nothing of an address, so the Contact it creates has no Verified one.
func TestAnEventThatCreatesAContactVerifiesNothing(t *testing.T) {
	env := testhelper.Setup(t)

	c := env.ExternalScoped(t, apitokens.ScopeEventsWrite)
	in := subjectEvents("event-created")
	in.Events[0].Email = externalapi.NewOptNilEmailAddress("event-created@example.com")
	send := sendEvents(t, c, in)
	err := send()
	require.NoError(t, err)

	created, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.SubjectID("event-created")).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, created.EmailVerifiedAt)
}
