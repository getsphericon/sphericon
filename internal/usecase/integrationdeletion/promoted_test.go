package integrationdeletion_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/liveuse"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/integrationdeletion"
)

// Acme has live email sends through the default. The promotion moves those sends
// onto the promoted Integration before the deletion checks for them.
func TestDeletingAPromotedIntegrationSeesTheLiveSendsItTookOver(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t)
	scope := scoped.New(env.DB, fixtures.AcmeID)
	revision := testhelper.IntegrationRevisionIn(ctx, t, scope, fixtures.IntegrationAcmeSesID)
	// test writes: the promotion moves live sends to the Integration being deleted.
	_, err := testhelper.Module[*integrations.Module](env).Update(ctx, scope, fixtures.IntegrationAcmeSesID, integrations.UpdateInput{Revision: &revision, IsDefault: patch.Set(true)})
	require.NoError(t, err)

	err = testhelper.Module[*integrationdeletion.UseCase](env).Delete(ctx, scope, fixtures.IntegrationAcmeSesID)

	var used *liveuse.Error
	require.ErrorAs(t, err, &used)
	require.Contains(t, used.Users, liveuse.User{Kind: liveuse.Automation, ID: fixtures.AutomationWelcomeSeriesID, Name: fixtures.AutomationWelcomeSeriesName})
}
