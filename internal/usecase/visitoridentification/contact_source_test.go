package visitoridentification_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
)

func TestAContactCreatedByIdentifyCarriesTheTrackerSource(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.AcmeID), visitoridentification.Input{VisitorID: "dev-source", Email: new("source-tracker@example.com")})
	require.NoError(t, err)

	created, err := env.DB.Contact.Query().Where(contact.Email("source-tracker@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, contact.SourceTracker, created.Source)
}

func TestIdentifyOfAnExistingContactLeavesItsSource(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, env.DB.Scoped(fixtures.AcmeID), visitoridentification.Input{VisitorID: "dev-alice", Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)

	alice, err := env.DB.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, contact.SourceManual, alice.Source, "Identify keeps the source the Contact was created with")
}

// The door gives the Contact source of a Contact the Identify creates, and may declare the Identify
// proven without an Identity token (an Event source declared server-only, ADR 0236).
func TestIdentifyTakesTheContactSourceAndTheProofFromItsDoor(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	identify := testhelper.Module[*visitoridentification.UseCase](env)
	acme := env.DB.Scoped(fixtures.AcmeID)

	require.NoError(t, identify.Identify(ctx, acme, visitoridentification.Input{
		VisitorID: "dev-door", Email: new("door@example.com"), Source: contact.SourceImport, Proven: true,
	}))

	created, err := env.DB.Contact.Query().Where(contact.Email("door@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, contact.SourceImport, created.Source)
}
