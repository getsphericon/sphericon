package sources_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestABatchAppliesIdentifyBeforeTrackAndKeepsValidNeighbors(t *testing.T) {
	for _, source := range []delivery{{path: segmentPath, key: segmentKey}, {path: rudderPath, key: rudderKey}} {
		platform := strings.TrimPrefix(source.path, "/sources/")
		t.Run(platform, func(t *testing.T) {
			env := setup(t)
			source.body = `{"batch":[
				{"type":"identify","userId":"user-1","anonymousId":"batch-visitor","messageId":"batch-identify"},
				null,
				{"type":"track","anonymousId":"batch-visitor","event":"Batch Viewed","messageId":"batch-track"},
				{"type":"track","anonymousId":"batch-visitor","event":"Missing ID"},
				{"type":"identify","userId":"user-1"},
				{"type":"track","anonymousId":"batch-visitor","event":"email.opened","messageId":"batch-reserved"},
				{"type":"alias","userId":"user-1"}
			]}`
			deliverOK(t, env, source)

			scope := scoped.New(env.DB, fixtures.StarkID)
			stored, err := scope.Event().Query().Where(event.VisitorID("batch-visitor")).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "Batch Viewed", stored.Action)
			assert.EqualValues(t, fixtures.ContactStarkFullID, *stored.ContactID)
			collected := testhelper.Queued[*events.CollectedEvent](t, env, events.NameCollected)
			require.NotEmpty(t, collected)
			assert.Equal(t, "Batch Viewed", collected[0].Action)
			assert.EqualValues(t, fixtures.ContactStarkFullID, collected[0].ContactID,
				"Track already knew its Contact when published")

			live, err := trackingattempts.List(t.Context(), scope, intakeNow, trackingattempts.Filter{Source: platform}, pagination.Params{})
			require.NoError(t, err)
			rows := live.Items
			slices.Reverse(rows)
			outcomes := make([]string, 0, len(rows))
			for _, row := range rows {
				outcomes = append(outcomes, string(row.Call)+":"+row.Outcome)
			}
			require.Equal(t, []string{"identify:accepted", "event:rejected", "event:accepted",
				"event:rejected", "identify:rejected", "event:rejected", "alias:ignored"}, outcomes)
			assert.Contains(t, rows[1].Reason, "not a JSON object")
			assert.Contains(t, rows[3].Reason, "messageId is required")
			assert.Contains(t, rows[4].Reason, "messageId is required")
			assert.Contains(t, rows[5].Reason, "reserved")
		})
	}
}

func TestAWhollyInvalidBatchAnswers400WithItsFirstRefusal(t *testing.T) {
	env := setup(t)
	rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: `{"batch":[
		{"type":"identify","userId":"user-1"},
		{"type":"track","userId":"user-1","messageId":"bad"}]}`})

	require.Equal(t, http.StatusBadRequest, rec.Code)
	detail := problemOf(t, rec)
	outcomes := attemptOutcomes(t, env, "segment")
	assert.Contains(t, detail, "messageId is required")
	assert.Equal(t, []string{"rejected", "rejected"}, outcomes)
}

func TestAnEventSourceBatchChecksOperationAndByteBoundaries(t *testing.T) {
	const item = `{"type":"group","userId":"user-1"}`
	const maxBytes = 1 << 20
	batchOf := func(n int) string {
		return testhelper.Document(t, map[string]any{"batch": slices.Repeat([]json.RawMessage{json.RawMessage(item)}, n)})
	}
	atCountLimit := batchOf(100)
	atByteLimit := atCountLimit + strings.Repeat(" ", maxBytes-len(atCountLimit))

	t.Run("at both limits", func(t *testing.T) {
		env := setup(t)
		deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: atByteLimit})
	})
	t.Run("over the byte limit", func(t *testing.T) {
		env := setup(t)
		rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: atByteLimit + " "})
		require.Equal(t, http.StatusRequestEntityTooLarge, rec.Code, rec.Body.String())
		detail := problemOf(t, rec)
		assert.Contains(t, detail, "1048576 bytes")
	})
	t.Run("over the operation limit", func(t *testing.T) {
		env := setup(t)
		overCountLimit := batchOf(101)
		rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: overCountLimit})
		require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
		detail := problemOf(t, rec)
		outcomes := attemptOutcomes(t, env, "segment")
		assert.Contains(t, detail, "limit of 100 messages")
		assert.Equal(t, []string{"rejected"}, outcomes)
	})
}

func TestAnEventSourceRefusesAnInvalidBatchEnvelope(t *testing.T) {
	for name, body := range map[string]string{
		"empty batch":        `{"batch":[]}`,
		"batch is an object": `{"batch":{}}`,
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t)
			rec := deliver(t, env, delivery{path: segmentPath, key: segmentKey, body: body})
			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			detail := problemOf(t, rec)
			outcomes := attemptOutcomes(t, env, "segment")
			assert.Contains(t, detail, "nonempty array")
			assert.Equal(t, []string{"rejected"}, outcomes)
		})
	}
}
