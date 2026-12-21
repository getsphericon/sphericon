package workspaceview_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
)

func TestAnUnverifiedConfirmationFromCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	u := testhelper.Module[*workspaceview.UseCase](env)
	_, err := u.SetConfirmedOptIn(t.Context(), s, memberships.Caller{}, workspaceview.SetConfirmedOptInInput{
		ConfirmationEmail: &workspaces.SetConfirmationEmailInput{FromEmail: "sender@news.acme.com"},
	})
	require.ErrorIs(t, err, workspaces.ErrConfirmationFromNotVerified)
}
