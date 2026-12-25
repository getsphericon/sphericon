package integrations_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
)

func TestCanSendReadsTheIntegrationAndItsConnection(t *testing.T) {
	through := func(connection *ent.Connection) *ent.Integration {
		return &ent.Integration{Enabled: true, ConnectionID: new(int64(1)), Edges: ent.IntegrationEdges{Connection: connection}}
	}
	for name, tc := range map[string]struct {
		row  *ent.Integration
		want bool
	}{
		"a live Connection":      {through(&ent.Connection{}), true},
		"no Connection to need":  {&ent.Integration{Enabled: true}, true},
		"disabled":               {&ent.Integration{}, false},
		"deleted":                {&ent.Integration{Enabled: true, DiscardedAt: new(time.Now())}, false},
		"a paused Connection":    {through(&ent.Connection{Paused: true}), false},
		"a deleted Connection":   {through(&ent.Connection{DiscardedAt: new(time.Now())}), false},
		"a Connection not there": {through(nil), false},
	} {
		t.Run(name, func(t *testing.T) {
			assert.Equal(t, tc.want, integrations.CanSend(tc.row))
		})
	}
}
