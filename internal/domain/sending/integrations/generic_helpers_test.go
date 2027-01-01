package integrations_test

import (
	"context"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// emailSender is the config of a generic email sender of the Provider provider, sending through
// the Connection connection with the from address and the extra values of the use schema.
func emailSender(provider providers.ID, connection int64, from string, extra ...string) integrations.ConfigInput {
	values := map[string]string{"from": from}
	for i := 0; i+1 < len(extra); i += 2 {
		values[extra[i]] = extra[i+1]
	}
	return integrations.ConfigInput{Generic: &integrations.GenericConfig{
		ProviderID: provider, ConnectionID: &connection, Channel: channels.Email, Values: values,
	}}
}

// editConfig saves the config c of the Integration id of the Workspace ws, on its current revision.
func editConfig(env *testhelper.TestEnv, ws, id int64, c integrations.ConfigInput) error {
	// test writes: Update is the operation under test: every caller asserts what the new config changed
	_, err := testhelper.Module[*integrations.Module](env).Update(context.Background(), scoped.New(env.DB, ws), id,
		integrations.UpdateInput{Revision: new(env.Unscoped.Integration.GetX(context.Background(), id).Revision), Config: patch.Set(c)})
	return err
}
