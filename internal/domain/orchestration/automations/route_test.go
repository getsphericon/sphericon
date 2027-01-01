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

// A draft's step may name a disabled Integration, but Publish arms every send step, so it is
// refused while the Send route of any of them cannot send, though the other steps' routes can: the
// live version and the status stay as they were.
func TestPublishIsRefusedWhileAnyStepsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)

	// The fixture Automation's draft names the default Integration in its first email step and the disabled one in its last.
	id := int64(fixtures.AutomationOrScenariosDisabledDraftID)
	before, err := m.Get(ctx, s, id)
	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(before)
	require.NotNil(t, draft)

	// test writes: the Publish under test: it arms every send step and is refused while one route cannot send
	_, err = m.Publish(ctx, s, id, testhelper.AutomationRevisionIn(ctx, t, s, id))

	require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
	after, err := m.Get(ctx, s, id)
	require.NoError(t, err)
	live, kept := versioneddefinition.LiveAndDraft(after)
	assert.Equal(t, int64(fixtures.AutomationOrScenariosDisabledDraftVersionID), live.ID, "the live version is untouched")
	assert.Equal(t, draft.ID, kept.ID, "the draft stays to be fixed")
}

// The review a Publish is confirmed on refuses what that Publish would (ADR 0203, the lifecycle every
// Versioned definition shares): the draft of AutomationOrScenariosDisabledDraft names a disabled
// Integration, so its review is refused as its Publish is, and the confirmation never opens.
func TestTheReviewOfADraftPublishRefusesIsRefusedTheSameWay(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.OrScenariosID)
	m := testhelper.Module[*automations.Module](env)

	_, err := m.Review(t.Context(), s, fixtures.AutomationOrScenariosDisabledDraftID)

	require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
}

// Fixtures: Resting's Automation, inactive and with no draft, sends through an Integration that was
// disabled after it was published: making it active again arms it anew, and Publish is refused.
func TestResumingAnAutomationIsRefusedOnceItsIntegrationCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.RestingID)
	m := testhelper.Module[*automations.Module](env)

	_, err := m.Publish(ctx, s, fixtures.AutomationRestingHeldID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationRestingHeldID))

	require.ErrorIs(t, err, outboundmessages.ErrRouteHeld)
	status := env.Unscoped.Automation.GetX(ctx, fixtures.AutomationRestingHeldID).ActivityState
	assert.Equal(t, definitionstate.ActivityStateInactive, status)
}

// An Automation with no send step sends through no Integration, so no route is asked and nothing
// stops its Publish: AutomationRestingWaitOnlyDraft is a draft of Resting, whose only Integration is
// disabled.
func TestPublishWithoutASendStepDoesNotAskTheRoute(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.RestingID)
	m := testhelper.Module[*automations.Module](env)

	// test writes: the Publish under test: it arms no send Step, so it asks no route
	published, err := m.Publish(ctx, s, fixtures.AutomationRestingWaitOnlyDraftID, testhelper.AutomationRevisionIn(ctx, t, s, fixtures.AutomationRestingWaitOnlyDraftID))

	require.NoError(t, err)
	_, draft := versioneddefinition.LiveAndDraft(published)
	assert.Nil(t, draft, "the draft went live")
}
