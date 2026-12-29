package integrations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

// The URL a provider asks to be fetched holds the token of the confirmation, so the error of a failed
// fetch says what failed without it.
func TestAFailedConfirmationLeavesTheURLOutOfItsError(t *testing.T) {
	err := integrations.NewWebConfirmer().Confirm(t.Context(), "https://127.0.0.1/?Action=ConfirmSubscription&Token=confirmation-secret")

	require.ErrorContains(t, err, "ip: 127.0.0.1 not found in allowlist")
	text := err.Error()
	assert.NotContains(t, text, "secret")
	assert.NotContains(t, text, "Action")
}
