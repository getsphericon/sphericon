package resources_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
)

// The Data export shows whose id a visitor id is (ADR 0236): a row read without the Event source it
// names is never shown as the tracker's.
func TestExportedVisitorNamespace(t *testing.T) {
	m := resources.ExportMapper{Converter: &resources.ConverterImpl{}}
	read := func(v json.Marshaler, field string) any {
		raw, err := v.MarshalJSON()
		require.NoError(t, err)
		var out map[string]any
		require.NoError(t, json.Unmarshal(raw, &out))
		return out[field]
	}

	assert.Equal(t, "tracker", read(m.Visitor(&ent.Visitor{VisitorID: "v1"}), "namespace"))
	assert.Equal(t, "tracker", read(m.Event(&ent.Event{VisitorID: new("v1")}), "visitorNamespace"))
	assert.Panics(t, func() { m.Visitor(&ent.Visitor{VisitorID: "v1", EventSourceID: new(int64(1))}) })
	assert.Panics(t, func() { m.Event(&ent.Event{VisitorID: new("v1"), EventSourceID: new(int64(1))}) })

	source := &ent.EventSource{ID: 1, Platform: "segment"}
	assert.Equal(t, "segment", read(m.Visitor(&ent.Visitor{VisitorID: "v1", EventSourceID: new(int64(1)), Edges: ent.VisitorEdges{EventSource: source}}), "namespace"))
	assert.Equal(t, "segment", read(m.Event(&ent.Event{VisitorID: new("v1"), EventSourceID: new(int64(1)), Edges: ent.EventEdges{EventSource: source}}), "visitorNamespace"))
}
