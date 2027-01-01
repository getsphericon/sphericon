package events_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertest"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/changesource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// What a request publishes carries its API token, what a subscriber publishes in the same transaction
// included, and what is published outside the request carries none.
func TestAnEventCarriesTheTokenOfItsRequest(t *testing.T) {
	const reaction = "reaction.to_a_contact"
	env := testhelper.Setup(t)
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool {
			_, ok := ev.(*contactevents.ContactCreated)
			return ok
		},
		Handle: func(ctx context.Context, s *scoped.Scoped, _ events.Envelope, _ events.DomainEvent) error {
			return env.Bus.PublishIn(ctx, s, &events.CollectedEvent{WorkspaceID: s.WorkspaceID(), Action: reaction})
		},
	})
	source := events.ChangeSource{Kind: changesource.APIToken, APITokenID: fixtures.ProductionTokenID}

	publishIn(events.WithChangeSource(t.Context(), source), t, env, "token@example.com")
	publishIn(t.Context(), t, env, "alone@example.com")

	created := lo.Map(env.QueuedEnvelopes(t, systemevent.ContactCreated), changeSource)
	reacted := lo.Map(env.QueuedEnvelopes(t, (&events.CollectedEvent{}).EventName()), changeSource)
	assert.Equal(t, []events.ChangeSource{source, {}}, created)
	assert.Equal(t, []events.ChangeSource{source, {}}, reacted)
}

func changeSource(e events.Envelope, _ int) events.ChangeSource { return e.ChangeSource }

// A job the request queued keeps the chain of the request and not its API token: what the job publishes
// is a change of the app.
func TestAJobDoesNotCarryTheTokenOfTheRequestThatQueuedIt(t *testing.T) {
	ctx := t.Context()
	env := testhelper.Setup(t, testhelper.Committed())
	sqlDB, bus := env.SQLDB, env.Bus
	cfg := &river.Config{Middleware: []rivertype.Middleware{events.JobCorrelation()}}
	inserter, err := river.NewClient(riverdatabasesql.New(sqlDB), cfg)
	require.NoError(t, err)
	tx, err := sqlDB.BeginTx(ctx, nil)
	require.NoError(t, err)
	t.Cleanup(func() { _ = tx.Rollback() })
	request := events.WithChangeSource(events.Handling(ctx, events.Envelope{ID: "01JPARENT", CorrelationID: "01JROOT"}),
		events.ChangeSource{Kind: changesource.APIToken, APITokenID: fixtures.ProductionTokenID})
	queued, err := inserter.InsertTx(request, tx, chainedArgs{}, nil)
	require.NoError(t, err)
	w := rivertest.NewWorker(t, riverdatabasesql.New(sqlDB), cfg, river.WorkFunc(func(ctx context.Context, _ *river.Job[chainedArgs]) error {
		return bus.WithinTx(ctx, func(tx *ent.Client) error {
			return bus.PublishIn(ctx, tx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "job@example.com"})
		})
	}))

	_, err = w.WorkJob(ctx, t, tx, queued.Job)

	require.NoError(t, err)
	published := lastCreated(t, env)
	assert.Equal(t, "01JROOT", published.CorrelationID)
	assert.Empty(t, published.ChangeSource)
}

// What no request marked is the app's own change, and an envelope queued before the kinds existed reads
// by what it has: nothing, or the API token alone.
func TestADeliveryOfAnEventQueuedBeforeTheKindsSaysWhatItKnows(t *testing.T) {
	for name, tc := range map[string]struct{ queued, want string }{
		"no mark":            {`{}`, `{"kind": "system", "apiTokenId": null}`},
		"an API token alone": {`{"changeSource": {"apiTokenId": 7}}`, `{"kind": "api_token", "apiTokenId": "7"}`},
	} {
		t.Run(name, func(t *testing.T) {
			var env events.Envelope
			require.NoError(t, json.Unmarshal([]byte(tc.queued), &env))
			env.ID, env.Name, env.WorkspaceID = "evt_1", systemevent.ContactCreated, fixtures.AcmeID
			env.Data = json.RawMessage(`{}`)

			d, err := registry.WebhookDeliveryOf(env)
			require.NoError(t, err)
			body, err := d.Body(t.Context())
			require.NoError(t, err)

			var delivered struct {
				ChangeSource json.RawMessage `json:"changeSource"`
			}
			require.NoError(t, json.Unmarshal(body, &delivered))
			assert.JSONEq(t, tc.want, string(delivered.ChangeSource))
		})
	}
}
