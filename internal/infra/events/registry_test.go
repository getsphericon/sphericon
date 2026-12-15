package events_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/events"
)

// The registry the application builds is sound: no name repeats (an alias included) and every type
// has what the bus requires of it.
func TestEventRegistryOfTheAppIsSound(t *testing.T) {
	require.NoError(t, registry.Validate())
}

// plain is an event with no Event row, no webhook and no policy.
type plain struct{}

func (*plain) EventName() string { return "plain" }
func (*plain) EventVersion() int { return 1 }

func newPlain() events.DomainEvent { return &plain{} }

// renamed answers to another name than the one it is registered under.
type renamed struct{ plain }

func (*renamed) EventName() string { return "other_name" }

// shared answers to either of two names.
type shared struct{ plain }

func (*shared) EventNames() []string { return []string{"first", "second"} }

// projected has an Event row and no erasure policy; withPolicy declares one.
type projected struct{ plain }

func (*projected) Workspace() int64           { return 1 }
func (*projected) Project() events.Projection { return events.Projection{} }
func (*projected) WebhookShape() any          { return nil }

type withPolicy struct{ projected }

func (*withPolicy) OnErasure() events.Erasure { return events.ErasureDeleted }

// optedIn is received by a Webhook endpoint when it names it, without the shape of its data.
type optedIn struct{ plain }

func (*optedIn) WebhookOptIn() {}

func TestRegistryRefusesWhatTheBusCannotServe(t *testing.T) {
	t.Run("a name registered twice", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", newPlain)
		r.Register("plain", newPlain)
		require.ErrorContains(t, r.Validate(), `"plain" is registered twice`)
	})
	t.Run("an alias that is a registered name", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", newPlain)
		r.Register("other", newPlain)
		r.Alias("other", "plain")
		require.ErrorContains(t, r.Validate(), `"other" is registered twice`)
	})
	t.Run("an alias given twice", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", newPlain)
		r.Alias("old", "plain")
		r.Alias("old", "plain")
		require.ErrorContains(t, r.Validate(), `alias "old" is registered twice`)
	})
	t.Run("an alias of a name that is not registered", func(t *testing.T) {
		r := events.NewRegistry()
		r.Alias("old", "missing")
		require.ErrorContains(t, r.Validate(), `"missing", which is not registered`)
	})
	t.Run("a type a Webhook endpoint receives without a webhook shape", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("opted_in", func() events.DomainEvent { return &optedIn{} })
		require.ErrorContains(t, r.Validate(), "no WebhookShape")
	})
	t.Run("a name its type does not answer to", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", func() events.DomainEvent { return &renamed{} })
		require.ErrorContains(t, r.Validate(), `"plain" is registered for *events_test.renamed, which answers to "other_name"`)
	})
	t.Run("a type of several names under one it declares", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("first", func() events.DomainEvent { return &shared{} })
		r.Register("second", func() events.DomainEvent { return &shared{} })
		require.NoError(t, r.Validate())
	})
	t.Run("a type of several names under one it does not declare", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("third", func() events.DomainEvent { return &shared{} })
		require.ErrorContains(t, r.Validate(), `"third" is registered for *events_test.shared`)
	})
	t.Run("an event with a row and no erasure policy", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", func() events.DomainEvent { return &projected{} })
		require.ErrorContains(t, r.Validate(), "declares no erasure policy")
	})
	t.Run("an event with a row and its erasure policy", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", func() events.DomainEvent { return &withPolicy{} })
		require.NoError(t, r.Validate())
	})
	t.Run("a sound registry", func(t *testing.T) {
		r := events.NewRegistry()
		r.Register("plain", newPlain)
		r.Alias("old", "plain")
		require.NoError(t, r.Validate())
	})
}

func TestRegistryDecodesARenamedEventUnderItsOldName(t *testing.T) {
	r := events.NewRegistry()
	r.Register("plain", newPlain)
	r.Alias("old", "plain")

	ev, err := r.Decode(events.Envelope{Name: "old", Data: []byte("{}")})
	require.NoError(t, err)
	require.IsType(t, &plain{}, ev)

	_, err = r.Decode(events.Envelope{Name: "unknown", Data: []byte("{}")})
	require.ErrorContains(t, err, `unknown event "unknown"`)
	require.Equal(t, []string{"plain"}, r.Names(), "an alias is not a name of its own")
}
