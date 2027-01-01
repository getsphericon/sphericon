package visitoridentification_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/visitoridentification"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

func TestAContactCreatedByIdentifyIsCreatedViaTheTracker(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, scoped.New(env.DB, fixtures.AcmeID), visitoridentification.Input{VisitorID: "dev-via", Email: new("via-tracker@example.com")})
	require.NoError(t, err)

	created, err := env.Unscoped.Contact.Query().Where(contact.Email("via-tracker@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, createdvia.Tracker, created.CreatedVia)
}

func TestIdentifyOfAnExistingContactLeavesItsCreatedVia(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	err := testhelper.Module[*visitoridentification.UseCase](env).Identify(ctx, scoped.New(env.DB, fixtures.AcmeID), visitoridentification.Input{VisitorID: "dev-alice", Email: new(fixtures.ContactAliceEmail)})
	require.NoError(t, err)

	alice, err := env.Unscoped.Contact.Get(ctx, fixtures.ContactAliceID)
	require.NoError(t, err)
	assert.Equal(t, createdvia.Manual, alice.CreatedVia, "Identify keeps what the Contact was created through")
}
