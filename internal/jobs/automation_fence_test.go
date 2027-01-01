package jobs_test

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/notifies"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// noFence is the Fencer of the ordinary tests, whose database is one transaction on one
// connection: no second writer exists there, and a lock held on that connection would starve
// the effect's own queries.
func noFence(ctx context.Context, _ *scoped.Scoped, _ int64, effect automations.Effect) error {
	return effect(ctx, nil)
}

// realEnv is the step executor of a committed env, behind the production fence.
type realEnv struct {
	env    *testhelper.TestEnv
	client *ent.Client
	scoped *scoped.Scoped
	fence  automations.Fencer
}

func newRealEnv(t *testing.T) *realEnv {
	t.Helper()
	env := testhelper.Setup(t, testhelper.Committed())
	return &realEnv{env: env, client: env.DB, scoped: scoped.New(env.DB, fixtures.AcmeID), fence: automations.FenceOn(env.Unscoped)}
}

// bus is the env's bus.
func (e *realEnv) bus(*testing.T) *events.Bus { return e.env.Bus }

// stepper is the Step execution over a provider that sends through sender.
func (e *realEnv) stepper(t *testing.T, sender messaging.EmailSender) *automations.StepExecution {
	t.Helper()
	bus := e.bus(t)
	mod := outboundmessages.New(
		outboundmessages.NewRouting(resolvingTo(sender), nil, nil, testhelper.Module[*integrations.Module](e.env), testhelper.Module[*sendingdomains.Module](e.env), testhelper.Module[*integrations.Standing](e.env)),
		outboundmessages.NewLinks(messagetoken.New(e.env.Cipher, "test-secret", "http://local", time.Now), testhelper.Module[*trackingdomains.Module](e.env), testhelper.Module[*integrations.StartLinks](e.env)),
		outboundmessages.NewClaims(bus, testhelper.Module[*frequencycap.Module](e.env), testhelper.Module[*providerlimit.Module](e.env), outboundmessages.Config{}, time.Now),
		testhelper.Module[*outboundmessages.Recipients](e.env),
		outboundmessages.NewTestDelivery(nil, nil, testhelper.Module[*users.Module](e.env), time.Now),
		outboundmessages.NewWorkspacePolicy(holds.New(nil, nil, nil, func() bool { return true }, time.Now), testhelper.Module[*workspaces.Module](e.env), false, false),
	)
	return automations.NewStepExecution(bus, mod, automations.NewStepEffects(testhelper.Module[*contacts.Module](e.env), testhelper.Module[*notifies.Module](e.env), nil), e.fence, time.Now)
}
