package scopedclient_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditcredential"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
)

// An actor of a kind the Authors do not know records no Author silently: its writes fail
// (ADR 0132, rule 19).
func TestAnUnknownActorKindGivesNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.Bus.Act(scoped.New(env.DB, acme), events.Actor{Kind: "robot", ID: testhelper.ID(fixtures.OwnerJohnID)})

	_, err := s.Author()

	require.ErrorContains(t, err, "robot")
}

// A User acting with a credential kind the Authors do not know is no User in the app: the write
// fails rather than record one.
func TestAnUnknownCredentialKindGivesNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	actor := johnActor
	actor.Credential = events.Credential{Kind: auditcredential.Kind("carrier_pigeon")}
	s := env.Bus.Act(scoped.New(env.DB, acme), actor)

	_, err := s.Author()

	require.ErrorContains(t, err, "carrier_pigeon")
}

// The Workspace's API token acts only as itself: a User actor carrying it is a fault.
func TestAUserWithTheWorkspaceAPITokenGivesNoAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	actor := johnActor
	actor.Credential = events.Credential{Kind: events.CredentialAPIToken, TokenID: testhelper.ID(fixtures.AnchorTokenID), TokenName: fixtures.AnchorTokenName}
	s := env.Bus.Act(scoped.New(env.DB, acme), actor)

	_, err := s.Author()

	require.ErrorContains(t, err, "acts only as itself")
}

// A job acting for a User, with no credential, records the User.
func TestAUserWithNoCredentialIsTheAuthor(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.Bus.Act(scoped.New(env.DB, acme), johnActor)

	got, err := s.Author()

	require.NoError(t, err)
	assert.Equal(t, authorkind.User, got.Kind)
	assert.Equal(t, "John", got.UserName)
}
