package automations_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/versioneddefinition"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// Publish arms an email send step, whose footer carries the Workspace's postal address (ADR 0156):
// without one the Automation stays inactive with its draft. AutomationPostlessWinBack is inactive, its
// draft waits a week and then sends an email.
func TestPublishOfAnEmailStepIsRefusedWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*automations.Module](env)

	_, err := m.Publish(t.Context(), s, fixtures.AutomationPostlessWinBackID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationPostlessWinBackID))

	require.ErrorIs(t, err, outboundmessages.ErrPostalAddressRequired)
	after, err := m.Get(t.Context(), s, fixtures.AutomationPostlessWinBackID)
	require.NoError(t, err)
	live, draft := versioneddefinition.LiveAndDraft(after)
	assert.Equal(t, definitionstate.ActivityStateInactive, after.ActivityState)
	assert.Nil(t, live, "nothing went live")
	assert.Equal(t, int64(fixtures.AutomationPostlessWinBackVersionID), draft.ID, "the draft stays")
}

// Making an inactive Automation active again arms its email step anew: without an address the
// resume is refused as well. AutomationPostlessInactive is inactive, with no draft, and its live version has one email step.
func TestResumingAnEmailAutomationIsRefusedWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessID)
	m := testhelper.Module[*automations.Module](env)

	_, err := m.Publish(t.Context(), s, fixtures.AutomationPostlessInactiveID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationPostlessInactiveID))

	require.ErrorIs(t, err, outboundmessages.ErrPostalAddressRequired)
	status := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationPostlessInactiveID).ActivityState
	assert.Equal(t, definitionstate.ActivityStateInactive, status)
}

// The address is the marketing email footer's: an Automation whose only send step is a text is
// published without it.
func TestAnSMSOnlyAutomationIsPublishedWithoutAPostalAddress(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.PostlessSmsID)
	m := testhelper.Module[*automations.Module](env)

	published, err := m.Publish(t.Context(), s, fixtures.AutomationPostlessSmsOnlyID, testhelper.AutomationRevisionIn(t.Context(), t, s, fixtures.AutomationPostlessSmsOnlyID))

	require.NoError(t, err)
	assert.Equal(t, definitionstate.ActivityStateActive, published.ActivityState)
}
