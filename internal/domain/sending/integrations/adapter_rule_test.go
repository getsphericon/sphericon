package integrations_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// A Telegram Integration reads its callbacks with the telegram adapter; no other Integration reads
// with it (ADR 0254).

// refusal is the refusal err is, as its field and the key of its message.
func refusal(t *testing.T, err error) (field, text string) {
	t.Helper()
	r, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok, "got %v", err)
	return r.Field(), r.Error()
}

// edit applies in to the Acme Integration id, on its current revision.
func edit(t *testing.T, env *testhelper.TestEnv, id int64, in integrations.UpdateInput) (integrations.View, error) {
	t.Helper()
	in.Revision = new(env.Unscoped.Integration.GetX(t.Context(), id).Revision)
	// test writes: Update is the operation under test: every caller asserts the adapter it stores or refuses
	return testhelper.Module[*integrations.Module](env).Update(t.Context(), scoped.New(env.DB, fixtures.AcmeID), id, in)
}

// An SMS sender reads its callbacks through its Connection's adapter, so it takes no Inbound adapter.
func TestAnSMSSenderTakesNoInboundAdapter(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := edit(t, env, fixtures.IntegrationAcmeSmsID, integrations.UpdateInput{Inbound: patch.Set[inbound.Input](inbound.Input{Adapter: inboundadapter.Adapter("sns"), Values: map[string]string{"topic": "arn:aws:sns:eu-west-1:123456789012:acme-ses-events"}})})

	field, text := refusal(t, err)
	assert.Equal(t, "inbound.adapter", field)
	assert.Equal(t, "integrations: errors.inbound_adapter_not_taken", text)
}
