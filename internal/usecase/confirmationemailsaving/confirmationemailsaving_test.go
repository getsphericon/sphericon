package confirmationemailsaving_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/confirmationemailsaving"
)

func TestAnUnverifiedFromCannotBeSaved(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	u := testhelper.Module[*confirmationemailsaving.UseCase](env)
	_, err := u.Save(t.Context(), s, workspaces.SetConfirmationEmailInput{FromEmail: "sender@news.acme.com"})
	require.ErrorIs(t, err, workspaces.ErrConfirmationFromNotVerified)
}
