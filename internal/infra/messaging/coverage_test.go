package messaging_test

import (
	"context"
	"testing"

	integrationexecutor "github.com/getsphericon/integrations/executor"

	"github.com/getsphericon/sphericon/ent/scoped"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

func TestBuildMIMEInvalidAddresses(t *testing.T) {
	_, err := messaging.BuildMIME(messaging.EmailMessage{From: "not-an-address", FromName: "Acme", To: "a@b.com", Text: "x"})
	require.ErrorContains(t, err, "invalid from address")

	_, err = messaging.BuildMIME(messaging.EmailMessage{From: "a@b.com", To: "not-an-address", Text: "x"})
	assert.ErrorContains(t, err, "invalid to address")
}

func TestBuildSignedMessageRefusesInvalidFrom(t *testing.T) {
	_, err := messaging.BuildSignedMessage(messaging.EmailMessage{From: "bad", To: "a@b.com", Text: "x"})
	require.ErrorContains(t, err, "invalid from address")
}

func TestResolverErrors(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	resolver := messaging.NewResolver(env.Cipher, running(t, integrationexecutor.NewRegistry()), func(context.Context, *scoped.Scoped, int64) (messaging.AccountAuthorization, error) {
		return messaging.AccountAuthorization{}, nil
	})

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := integrations.NewRoutes().ForSend(canceled, scoped.New(env.DB, fixtures.AcmeID), channels.Email, nil)
	require.ErrorIs(t, err, context.Canceled)
	require.NotErrorIs(t, err, messaging.ErrNoProvider)

	// The default email Integration of Acme as stored, with its sealed config swapped for one that does not open.
	integ, err := integrations.NewRoutes().ForSend(ctx, scoped.New(env.DB, fixtures.AcmeID), channels.Email, nil)
	require.NoError(t, err)
	integ.ConfigEncrypted = "not-a-ciphertext"
	_, err = resolver.EmailSender(ctx, scoped.New(env.DB, fixtures.AcmeID), integ)
	assert.ErrorContains(t, err, "decrypt integration")
}
