package testhelper_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.opentelemetry.io/otel"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A test that installs the trace context propagator leaves none behind: the first propagator a
// process sets stays the delegate of OTel's default one for good, so restoring the default is not
// enough, and a later test's outgoing requests would carry a traceparent no recording expects.
func TestIsolateOtelLeavesNoPropagatorBehind(t *testing.T) {
	t.Run("a test that records spans", func(t *testing.T) {
		testhelper.RecordSpans(t)
		assert.NotEmpty(t, otel.GetTextMapPropagator().Fields())
	})

	assert.Empty(t, otel.GetTextMapPropagator().Fields())
}
