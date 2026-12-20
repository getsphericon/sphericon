package messaging_test

import (
	"context"
	"errors"
	"testing"

	providerexec "github.com/getsphericon/integrations"

	"github.com/getsphericon/sphericon/ent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/registry"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

func TestCatalogValidate(t *testing.T) {
	boom := errors.New("boom")
	cat := messaging.NewCatalog(
		messaging.ProviderDescriptor{
			Provider: providers.ID("smtp"),
			Channel:  channels.Email,
			Validate: func([]byte) error { return boom },
		},
		messaging.ProviderDescriptor{Provider: providers.ID("ses"), Channel: channels.Email},
	)

	require.ErrorIs(t, cat.Validate(providers.ID("smtp"), nil), boom)
	require.NoError(t, cat.Validate(providers.ID("ses"), nil), "no Validate hook means nothing to check")
	assert.ErrorContains(t, cat.Validate(providers.ID("made-up"), nil), "unknown provider")
}

func TestCatalogBuildEmail(t *testing.T) {
	boom := errors.New("build failed")
	cat := messaging.NewCatalog(
		messaging.ProviderDescriptor{
			Provider: providers.ID("smtp"),
			Channel:  channels.Email,
			Build: func([]byte, messaging.Deps) (any, error) {
				return &EmailSenderMock{SendFunc: func(context.Context, messaging.EmailMessage) (messaging.Receipt, error) {
					return messaging.Receipt{MessageID: "stub"}, nil
				}}, nil
			},
		},
		messaging.ProviderDescriptor{
			Provider: providers.ID("ses"),
			Channel:  channels.Email,
			Build:    func([]byte, messaging.Deps) (any, error) { return nil, boom },
		},
		messaging.ProviderDescriptor{
			Provider: providers.ID("made-up"),
			Channel:  channels.Email,
			Build:    func([]byte, messaging.Deps) (any, error) { return "not a sender", nil },
		},
	)

	sender, err := cat.BuildEmail(providers.ID("smtp"), nil, messaging.Deps{})
	require.NoError(t, err)
	assert.NotNil(t, sender, "built sender is wrapped by the outcome counter, so assert behaviour in metrics_test.go")

	_, err = cat.BuildEmail(providers.ID("ses"), nil, messaging.Deps{})
	require.ErrorIs(t, err, boom)

	_, err = cat.BuildEmail(providers.ID("made-up"), nil, messaging.Deps{})
	require.ErrorContains(t, err, "did not build an EmailSender")

	_, err = cat.BuildEmail(providers.ID("missing"), nil, messaging.Deps{})
	assert.ErrorContains(t, err, "unknown provider")
}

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
	resolver := messaging.NewResolver(env.Cipher, registry.Default(), providerexec.NewRegistry(), func(context.Context, *ent.Scoped, int64) (messaging.AccountAuthorization, error) {
		return messaging.AccountAuthorization{}, nil
	})

	canceled, cancel := context.WithCancel(ctx)
	cancel()
	_, err := integrations.NewRoutes().ForSend(canceled, env.DB.Scoped(fixtures.AcmeID), channels.Email, nil)
	require.Error(t, err)
	require.NotErrorIs(t, err, messaging.ErrNoProvider)

	// The default email Integration of Acme as stored, with its sealed config swapped for one that does not open.
	integ, err := integrations.NewRoutes().ForSend(ctx, env.DB.Scoped(fixtures.AcmeID), channels.Email, nil)
	require.NoError(t, err)
	integ.ConfigEncrypted = "not-a-ciphertext"
	_, err = resolver.EmailSender(ctx, env.DB.Scoped(fixtures.AcmeID), integ)
	assert.ErrorContains(t, err, "decrypt integration")
}
