package botcheck_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/botcheck"
)

// A visitor who left during the check was logged as a vendor that could not be asked.
func TestACheckItsVisitorDidNotWaitForSaysSo(t *testing.T) {
	verifier := botcheck.NewTurnstile("https://challenges.example.com/siteverify", "secret", "example.com", http.DefaultClient)
	ctx, leave := context.WithCancel(t.Context())
	leave()

	err := botcheck.New(verifier, "site-key").Check(ctx, botcheck.ActionSignUp, "token")

	require.ErrorIs(t, err, botcheck.ErrUnavailable)
	require.ErrorIs(t, err, context.Canceled)
}
