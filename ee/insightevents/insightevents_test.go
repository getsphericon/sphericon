package insightevents_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/insightevents"
	"github.com/getsphericon/sphericon/internal/infra/events"
)

func TestAbuseWarnedDecodesUnderItsBusName(t *testing.T) {
	data, err := json.Marshal(&insightevents.AbuseWarned{WorkspaceID: 7, Domain: "example.com", Metric: "bounce", Rate: "5.0%", Limit: "4.0%", Count: 5, Total: 100})
	require.NoError(t, err)
	r := events.NewRegistry()
	insightevents.Register(r)
	require.NoError(t, r.Validate())
	ev, err := r.Decode(events.Envelope{Name: "workspace.abuse_warned", Data: data})
	require.NoError(t, err)
	w, ok := ev.(*insightevents.AbuseWarned)
	require.True(t, ok)
	assert.Equal(t, int64(7), w.Workspace())
}
