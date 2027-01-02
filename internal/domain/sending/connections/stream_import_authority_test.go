package connections_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// goneStream is one the Provider does not declare.
const goneStream = "gone"

// What the import of a stream takes, by what the stream brings.
var importsTake = []struct {
	stream           string
	contacts, events bool
}{
	{testhelper.ImportStoreCustomers, true, false},
	{testhelper.ImportStoreEvents, false, true},
	{testhelper.ImportStoreOrders, false, false},
	{goneStream, true, true},
	{testhelper.ImportStoreInvoices, true, true},
}

type importOperation func(context.Context, connections.ImportAuthority) error

// importOperations are every operation on the stream at target that asks for an authority.
func importOperations(t *testing.T, env *testhelper.TestEnv, target connections.ImportTarget) map[string]importOperation {
	t.Helper()
	m, s := testhelper.Module[*connections.Module](env), scoped.New(env.DB, fixtures.AcmeID)
	command := func(a connections.ImportAuthority) connections.StreamImportCommand {
		return connections.StreamImportCommand{Target: target, Authority: a}
	}
	drive := func(op func(context.Context, connections.StreamImportCommand) (connections.StreamImport, error)) importOperation {
		return func(ctx context.Context, a connections.ImportAuthority) error {
			_, err := op(ctx, command(a))
			return err
		}
	}
	return map[string]importOperation{
		"read": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			return m.ReadStreamImport(ctx, s, c)
		}),
		"save": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			// test writes: the operation under test, which asks the authority.
			return m.SaveStreamImport(ctx, s, c, importstream.Settings{SyncMode: "backfill"})
		}),
		"patch": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			// test writes: the operation under test, which asks the authority.
			return m.PatchStreamImport(ctx, s, c, connections.StreamImportPatch{SyncMode: "backfill"})
		}),
		"start": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			// test writes: the operation under test, which asks the authority.
			return m.StartStreamImport(ctx, s, c)
		}),
		"pause": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			// test writes: the operation under test, which asks the authority.
			return m.PauseStreamImport(ctx, s, c)
		}),
		"resume": drive(func(ctx context.Context, c connections.StreamImportCommand) (connections.StreamImport, error) {
			// test writes: the operation under test, which asks the authority.
			return m.ResumeStreamImport(ctx, s, c)
		}),
		"list runs": func(ctx context.Context, a connections.ImportAuthority) error {
			_, err := m.ListSyncRuns(ctx, s, command(a), pagination.Params{Page: 1, PageSize: 10})
			return err
		},
	}
}

// connectImportStore authorizes an account of testhelper.ImportStore in Acme.
func connectImportStore(t *testing.T, env *testhelper.TestEnv) int64 {
	t.Helper()
	// test writes: authorize the store whose imports are asked for.
	account, err := testhelper.Module[*connections.Module](env).Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), connections.CreateInput{
		Name: "Store", ProviderID: providers.ID(testhelper.ImportStore{}.Manifest().GetProviderId()),
		Authorization: providercatalog.Fields{Values: map[string]string{"team": "example-team"}, Secrets: map[string]string{"apiKey": "fixture-key"}},
	})
	require.NoError(t, err)
	return account.Connection.ID
}

// An answer is asked for only when the stream needs it.
func TestAnImportAsksForTheAnswersItsStreamNeeds(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithNewerImportStore())
	id := connectImportStore(t, env)

	for _, kind := range importsTake {
		t.Run(kind.stream, func(t *testing.T) {
			var contacts, events bool
			authority := connections.ImportAuthority{
				Contacts: func() error { contacts = true; return nil },
				Events:   func() error { events = true; return nil },
			}
			read := importOperations(t, env, connections.ImportTarget{ConnectionID: id, StreamID: kind.stream})["read"]

			require.NoError(t, read(t.Context(), authority))

			assert.Equal(t, kind.contacts, contacts, "Contacts")
			assert.Equal(t, kind.events, events, "Events")
		})
	}
}

var errAnswerRefused = errors.New("the caller may not")

// withheldAnswer is an authority that lacks an answer a stream needs, and the refusal it gets.
type withheldAnswer struct {
	authority connections.ImportAuthority
	refusal   func(*testing.T, error)
}

// withheldFrom are the authorities that do not reach a stream taking contacts, events or both.
func withheldFrom(contacts, events bool) map[string]withheldAnswer {
	allow := func() error { return nil }
	refuse := func() error { return errAnswerRefused }
	missing := func(t *testing.T, err error) {
		t.Helper()
		refusal, ok := errors.AsType[*validation.RefusalError](err)
		require.True(t, ok, "%v", err)
		assert.Equal(t, validation.KindDenied, refusal.Kind())
	}
	refused := func(t *testing.T, err error) { t.Helper(); assert.ErrorIs(t, err, errAnswerRefused) }
	answers := map[string]withheldAnswer{}
	if contacts {
		answers["no Contacts answer"] = withheldAnswer{connections.ImportAuthority{Events: allow}, missing}
		answers["Contacts refused"] = withheldAnswer{connections.ImportAuthority{Contacts: refuse, Events: allow}, refused}
	}
	if events {
		answers["no Events answer"] = withheldAnswer{connections.ImportAuthority{Contacts: allow}, missing}
		answers["Events refused"] = withheldAnswer{connections.ImportAuthority{Contacts: allow, Events: refuse}, refused}
	}
	return answers
}

// A refused or missing answer the stream needs refuses its import.
func TestAnImportIsRefusedWithoutAnAnswerItsStreamNeeds(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithNewerImportStore())
	id := connectImportStore(t, env)

	for _, kind := range importsTake {
		read := importOperations(t, env, connections.ImportTarget{ConnectionID: id, StreamID: kind.stream})["read"]
		for name, given := range withheldFrom(kind.contacts, kind.events) {
			t.Run(kind.stream+" "+name, func(t *testing.T) {
				err := read(t.Context(), given.authority)

				given.refusal(t, err)
			})
		}
	}
}

// No operation that takes an authority goes without asking it.
func TestEveryImportOperationAsksTheAuthority(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithNewerImportStore())
	id := connectImportStore(t, env)

	for operation, run := range importOperations(t, env, connections.ImportTarget{ConnectionID: id, StreamID: goneStream}) {
		for name, given := range withheldFrom(true, true) {
			t.Run(operation+" "+name, func(t *testing.T) {
				err := run(t.Context(), given.authority)

				given.refusal(t, err)
			})
		}
	}
}

func TestAnImportOfOrdersTakesNoAnswer(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithNewerImportStore())
	id := connectImportStore(t, env)
	operations := importOperations(t, env, connections.ImportTarget{ConnectionID: id, StreamID: testhelper.ImportStoreOrders})

	for _, operation := range []string{"read", "pause", "list runs"} {
		t.Run(operation, func(t *testing.T) {
			require.NoError(t, operations[operation](t.Context(), connections.ImportAuthority{}))
		})
	}
}
