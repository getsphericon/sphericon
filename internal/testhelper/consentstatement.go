package testhelper

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/fixtures"
)

// PostlessWithAnAddress gives the Workspace Postless a postal address, so the next gate its email
// marketing meets is the Consent statement's (ADR 0268): the fixture Workspace has neither, and
// its tests are the postal address gate's.
func (env *TestEnv) PostlessWithAnAddress(t *testing.T) {
	t.Helper()
	// test writes: the Workspace's address is the precondition of the Consent statement gate under test, which only meets a Workspace that has one
	env.DB.Workspace.UpdateOneID(fixtures.PostlessID).SetPostalCountry("US").SetPostalLine1("100 Market Street").ExecX(t.Context())
}
