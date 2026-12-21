package sendingdomains_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/domainname"
)

// Acme keeps launch.acme.com: adding it again breaks the index that keeps a domain once per
// Workspace.
func TestCreateRefusesADomainTheWorkspaceKeeps(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the refused Create is the operation under test
	_, err := sendingdomains.New(env.Unscoped, env.Bus, env.Cipher, nil, testhelper.Module[domainname.MXLookup](env), testhelper.Module[*integrations.EmailProvider](env), time.Now).
		Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), sendingdomains.CreateInput{Domain: fixtures.SendingDomainLaunchDomain})

	require.ErrorIs(t, err, sendingdomains.ErrAlreadyExists)
}
