package integrations_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

// Why an account cannot send, in the words the sender resolver and its callers act on.
func TestSendAuthorizationWordsWhyAnAccountCannotSend(t *testing.T) {
	for name, tc := range map[string]struct {
		refusal error
		want    []error
	}{
		"settings that do not open": {connections.ErrSettingsUnopened, []error{messaging.ErrSettingsUnusable, connections.ErrSettingsUnopened}},
		// The connections module answers settings of a version it does not read with both.
		"settings of a version that is not read": {
			fmt.Errorf("%w: %w", connections.ErrNotFound, connections.ErrSettingsUnopened),
			[]error{messaging.ErrSettingsUnusable, connections.ErrSettingsUnopened},
		},
		"an account that is gone":      {fmt.Errorf("account: %w", connections.ErrNotFound), []error{messaging.ErrNoProvider}},
		"a Provider that is not known": {fmt.Errorf("setup: %w", providercatalog.ErrSetupUnsupported), []error{messaging.ErrNoProvider}},
	} {
		t.Run(name, func(t *testing.T) {
			authorize := integrations.SendAuthorization(func(context.Context, *scoped.Scoped, int64) (connections.OpenedAccount, error) {
				return connections.OpenedAccount{}, tc.refusal
			})

			auth, err := authorize(t.Context(), nil, 1)

			for _, want := range tc.want {
				require.ErrorIs(t, err, want)
			}
			assert.Empty(t, auth)
		})
	}
}

// Any other failure is not a word about the account: it is passed on as it is.
func TestSendAuthorizationPassesAFailureOn(t *testing.T) {
	broken := errors.New("the database is away")
	authorize := integrations.SendAuthorization(func(context.Context, *scoped.Scoped, int64) (connections.OpenedAccount, error) {
		return connections.OpenedAccount{}, broken
	})

	auth, err := authorize(t.Context(), nil, 1)

	assert.Equal(t, broken, err)
	assert.Empty(t, auth)
}

// An account that opens is what AuthorizationOf makes of it.
func TestSendAuthorizationOfAnOpenedAccount(t *testing.T) {
	account := connections.OpenedAccount{Provider: "fixture", Version: 2, AccountID: "acct"}
	authorize := integrations.SendAuthorization(func(context.Context, *scoped.Scoped, int64) (connections.OpenedAccount, error) {
		return account, nil
	})

	auth, err := authorize(t.Context(), nil, 1)

	require.NoError(t, err)
	assert.Equal(t, integrations.AuthorizationOf(account), auth)
}
