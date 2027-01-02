package scopedclient_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

var errAfterWrite = errors.New("the transaction fails after the write")

// failAfterWrite opens the bus's transaction for an audited write and fails it once the write and
// its entry are done, so the transaction rolls back.
type failAfterWrite struct{ bus *events.Bus }

func (o failAfterWrite) WithinAuditTx(ctx context.Context, s *scoped.Scoped, fn func(*scoped.Scoped) error) error {
	return o.bus.WithinAuditTx(ctx, s, func(ts *scoped.Scoped) error {
		if err := fn(ts); err != nil {
			return err
		}
		return errAfterWrite
	})
}

// An audited write through a scope bound to no transaction runs in the one its opener opens, on
// that transaction's client: when the transaction fails after the write, neither the row nor an
// entry is left, for every write the registry makes of every audited entity. Under Setup every
// connection rides the test's one transaction, and a write that escaped to the scope's own client
// would be rolled back with the audit transaction's savepoint, so the test runs on a committed env.
func TestAnAuditedWriteRunsInTheTransactionItsOpenerOpens(t *testing.T) {
	ctx := t.Context()
	testEnv := testhelper.Setup(t, testhelper.Committed())
	c, bus := testEnv.DB, testEnv.Bus
	failing := scoped.New(c, acme).As(johnActor, failAfterWrite{bus: bus})
	// actions lists the actions of the entity's queued Audit entries, of the row with the target id
	// when one is given.
	actions := func(e *scoped.ScopedEntity, target ...string) []auditaction.Action {
		var out []auditaction.Action
		for _, env := range testEnv.QueuedEnvelopes(t, events.NameAuditEntry) {
			var entry events.AuditEntry
			require.NoError(t, json.Unmarshal(env.Data, &entry))
			if slices.Contains(e.AuditActions, entry.Action) && (len(target) == 0 || slices.Contains(target, entry.TargetID)) {
				out = append(out, entry.Action)
			}
		}
		return out
	}

	entities := scoped.ScopedEntities()
	audited := lo.Filter(entities, func(e *scoped.ScopedEntity, _ int) bool { return len(e.AuditActions) > 0 })
	require.NotEmpty(t, audited)
	// A singleton's create is refused while its Workspace holds the row, so the legs of BrandKit and
	// IdentitySecret run in Kramerica, which holds none of them; the other entities' legs run in Acme.
	createIn := map[string]int64{
		"AdSpendEntry": acme, "APIToken": acme, "Automation": acme, "BrandKit": fixtures.KramericaID, "Broadcast": acme, "BroadcastSeries": acme, "Connection": acme, "Contact": acme,
		"CustomField": acme, "EmailTemplate": acme, "EventSource": acme, "EventSourceInput": acme, "EventSourceKey": acme, "Hold": acme, "IdentitySecret": fixtures.KramericaID,
		"Integration": acme, "IntegrationKeyRotation": acme, "JoinDomain": acme, "OnsiteForm": acme, "Rule": acme, "Segment": acme, "SendingDomain": acme,
		"Tag": acme, "Topic": acme, "TrackingDomain": acme, "WebhookEndpoint": acme, "WorkspaceResult": acme,
	}
	for _, e := range audited {
		t.Run(e.Name+" create", func(t *testing.T) {
			ws := createIn[e.Name]
			require.NotZero(t, ws, "name the Workspace of the %s create leg", e.Name)
			own := scoped.New(c, ws).As(johnActor, failAfterWrite{bus: bus})
			ids, err := e.IDs(ctx, c, ws)
			require.NoError(t, err)
			foreign, err := e.IDs(ctx, c, globex)
			require.NoError(t, err)
			require.NotEmpty(t, foreign, "add a %s fixture row to Globex", e.Name)
			remap := remapInto(ctx, t, c, entities, ws)

			_, err = e.Replant(ctx, own, foreign[0], scoped.ReplantCreate, remap)
			require.ErrorIs(t, err, errAfterWrite, "create")
			after, err := e.IDs(ctx, c, ws)
			require.NoError(t, err)
			assert.Equal(t, ids, after, "a rolled-back create leaves no row")
			created := lo.Filter(actions(e), func(a auditaction.Action, _ int) bool { return strings.HasSuffix(string(a), ".create") })
			assert.Empty(t, created, "a rolled-back create leaves no entry")
		})
	}
	for _, e := range audited {
		t.Run(e.Name, func(t *testing.T) {
			ids, err := e.IDs(ctx, c, acme)
			require.NoError(t, err)
			require.NotEmpty(t, ids, "add a %s fixture row to Acme", e.Name)

			// The row the writes aim at is one a delete can reach: not one other rows restrict.
			id, ok := lo.Find(ids, func(id int64) bool { return errors.Is(e.Delete(ctx, failing, id), errAfterWrite) })
			require.True(t, ok, "add a %s fixture row to Acme that no other row references", e.Name)
			// A row is compared by its JSON: the entity holds its client's config, which no two reads share.
			read := func() string {
				row, err := e.Get(ctx, scoped.New(c, acme), id)
				require.NoError(t, err)
				b, err := json.Marshal(row)
				require.NoError(t, err)
				return string(b)
			}
			row := read()

			for name, write := range map[string]func() error{
				"update by id": func() error { return e.Touch(ctx, failing, id) },
				"update":       func() error { _, err := e.BulkTouch(ctx, failing, id); return err },
				"delete by id": func() error { return e.Delete(ctx, failing, id) },
				"delete":       func() error { _, err := e.BulkDelete(ctx, failing, id); return err },
			} {
				err := write()
				require.ErrorIs(t, err, errAfterWrite, name)
				// An update that moves only updated_at records no entry anyway: the row shows its escape.
				now := read()
				assert.JSONEq(t, row, now, "a rolled-back %s leaves the row as it was", name)
			}
			assert.Empty(t, actions(e, testhelper.ID(id)), "a rolled-back update or delete leaves no entry")
		})
	}
}
