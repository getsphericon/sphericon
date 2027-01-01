package server_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Collect reports a foreign reference as a 400 problem (ADR 0017) without exposing
// the scoped client's entity name or the error it wrapped.
func TestAReferenceToAnotherWorkspaceIsA400(t *testing.T) {
	env := testhelper.Setup(t)
	failVisitorWrites(env, fmt.Errorf("Segment: %w", scoped.ErrNotInWorkspace))

	rec := postCollect(t, env, collectReq{key: fixtures.AcmeCollectKey})

	assert.Equal(t, http.StatusBadRequest, rec.Code)
	assert.Equal(t, "application/problem+json", rec.Header().Get("Content-Type"))
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.InDelta(t, http.StatusBadRequest, body["status"], 0)
	assert.Equal(t, "A referenced resource is unavailable in this Workspace.", body["detail"])
}
