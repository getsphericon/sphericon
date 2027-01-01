package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Whether a sender is a Built-in provider's is its Provider's manifest (ADR 0327): the Test inbox is
// Built-in and has nothing to flag, and a sender of any other Provider with no Connection is a fault
// that is held, says why and shows no Built-in treatment.
func TestSiteIntegrationsBuiltInIsTheManifestsNotTheMissingConnection(t *testing.T) {
	for name, tc := range map[string]struct {
		id             int64
		builtIn        bool
		hold           siteapi.NilHoldReason
		needsAttention bool
	}{
		"the Test inbox has no account to hold it": {fixtures.IntegrationStrandedInboxID, true, siteapi.NilHoldReason{Null: true}, false},
		"a relay has lost its account":             {fixtures.IntegrationStrandedDefaultID, false, siteapi.NewNilHoldReason(siteapi.HoldReasonNoConnection), true},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			una := env.SiteActor(t, fixtures.StrandedOwnerUnaEmail)
			params := siteapi.SiteIntegrationsGetParams{WorkspaceID: eid(fixtures.StrandedID), IntegrationID: eid(tc.id)}

			sender, err := una.SiteIntegrationsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.builtIn, sender.BuiltIn)
			assert.Equal(t, tc.hold, sender.ConnectionHold)
			assert.Equal(t, tc.needsAttention, sender.NeedsAttention)
		})
	}
}
