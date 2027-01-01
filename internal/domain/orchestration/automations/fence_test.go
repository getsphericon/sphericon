package automations_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestFenceRunsTheEffectOnAnActiveEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	ran := false

	err := automations.FenceOn(env.Unscoped)(t.Context(), scoped.New(env.DB, fixtures.AcmeID), fixtures.AutomationRunJobsPendingID, func(context.Context, outboundmessages.Pause) error {
		ran = true
		return nil
	})

	require.NoError(t, err)
	assert.True(t, ran)
}

func TestFenceRunsNothingOnAnExitedEnrollment(t *testing.T) {
	env := testhelper.Setup(t)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ran := false

	err := automations.FenceOn(env.Unscoped)(t.Context(), s, fixtures.AutomationRunJobsExitedOnEmailID, func(context.Context, outboundmessages.Pause) error {
		ran = true
		return nil
	})

	require.ErrorIs(t, err, lifecycle.ErrInvalidTransition)
	assert.False(t, ran)
}
