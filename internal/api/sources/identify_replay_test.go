package sources_test

import (
	"crypto/sha256"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventsourceidentify"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/visitor"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventsources"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/visitorbounds"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Stark's fixtures keep the receipt of "replayed": its Identify was applied, and since then user-1's
// name was corrected and the device passed to another Contact.
func TestIdentifyReplayPreservesLaterAttributesAndVisitorBinding(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
		"type":"identify","messageId":"replayed","userId":"user-1","anonymousId":"replay-device",
		"timestamp":"2026-12-11T12:00:00Z","traits":{"firstName":"Original"}
	}`})

	kept := starkContact(t, env, "user-1")
	assert.Equal(t, new("Clear"), kept.FirstName)
	bound, err := scoped.New(env.DB, fixtures.StarkID).Visitor().Query().
		Where(visitor.EventSourceID(fixtures.EventSourceStarkRudderStackID), visitor.VisitorID("replay-device")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.ContactStarkManualID)), bound.ContactID)
}

func TestASuccessfulIdentifyIsRemembered(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: testhelper.Document(t, map[string]any{"type": "identify", "messageId": "remembered", "userId": "user-1"})})

	seen, err := testhelper.Module[*eventsources.Module](env).Identified(t.Context(), scoped.New(env.DB, fixtures.StarkID),
		fixtures.EventSourceStarkRudderStackDefaultID, "remembered")
	require.NoError(t, err)
	hash := sha256.Sum256([]byte("remembered"))
	receipt, err := scoped.New(env.DB, fixtures.StarkID).EventSourceIdentify().Query().Where(eventsourceidentify.MessageIDHash(hash[:])).Only(t.Context())
	require.NoError(t, err)
	assert.True(t, seen)
	assert.True(t, intakeNow.Equal(receipt.CreatedAt), "dated by the Instance's clock, not the database's: %s", receipt.CreatedAt)
}

// The receipt of "expiring" is thirty days old at intakeNow.
func TestIdentifyReplayExpiresThirtyDaysAfterSuccess(t *testing.T) {
	for name, tc := range map[string]struct {
		age  time.Duration
		name string
	}{
		"twenty days after":       {-10 * 24 * time.Hour, "Clear"},
		"a second before it ends": {-time.Second, "Clear"},
		"thirty days after":       {0, "Original"},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithClock(testhelper.NewClock(intakeNow.Add(tc.age)).Now))

			deliverOK(t, env, delivery{path: rudderPath, key: rudderKey, body: `{
				"type":"identify","messageId":"expiring","userId":"user-1","traits":{"firstName":"Original"}
			}`})

			got := starkContact(t, env, "user-1")
			assert.Equal(t, new(tc.name), got.FirstName)
		})
	}
}

// Stark's RudderStack source keeps the receipt of "shared"; its Segment source has none.
func TestIdentifyMessageIDsAreIndependentAcrossEventSources(t *testing.T) {
	env := setup(t)

	deliverOK(t, env, delivery{path: segmentPath, key: segmentKey, body: testhelper.Document(t, map[string]any{
		"type": "identify", "messageId": "shared", "userId": "source-segment",
	})})

	segment := starkContact(t, env, "source-segment")
	assert.Equal(t, new("source-segment"), segment.SubjectID)
}

func TestFailedIdentifyRollsBackItsChangesAndLeavesTheMessageIDRetryable(t *testing.T) {
	env := setup(t)
	invalid := strings.Repeat("x", visitorbounds.IDMaxLength+1)

	rec := deliver(t, env, delivery{path: rudderPath, key: rudderKey, body: testhelper.Document(t, map[string]any{
		"type": "identify", "messageId": "retryable", "userId": "user-1", "anonymousId": invalid,
		"traits": map[string]any{"firstName": "Changed"},
	})})

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	unchanged := starkContact(t, env, "user-1")
	assert.Equal(t, new("Clear"), unchanged.FirstName)
	seen, err := testhelper.Module[*eventsources.Module](env).Identified(t.Context(), scoped.New(env.DB, fixtures.StarkID),
		fixtures.EventSourceStarkRudderStackDefaultID, "retryable")
	require.NoError(t, err)
	assert.False(t, seen)
}

// identifyReceipt is a receipt by the digest of its messageId.
type identifyReceipt struct {
	hash [32]byte
	at   time.Time
}

// Of Stark's receipts in fixtures only "expiring" is thirty days old at intakeNow.
func TestIdentifyReplayCleanupRemovesExpiredReceipts(t *testing.T) {
	env := setup(t)

	args := jobs.PruneEventSourceIdentifiesArgs{}
	env.EnqueueJob(t, args)
	env.PerformEnqueuedJobs(t, args)

	receipts, err := scoped.New(env.DB, fixtures.StarkID).EventSourceIdentify().Query().
		Order(ent.Asc(eventsourceidentify.FieldID)).All(t.Context())
	require.NoError(t, err)
	kept := lo.Map(receipts, func(r *ent.EventSourceIdentify, _ int) identifyReceipt {
		return identifyReceipt{[32]byte(r.MessageIDHash), r.CreatedAt.UTC()}
	})
	of := func(messageID string, at time.Time) identifyReceipt {
		return identifyReceipt{sha256.Sum256([]byte(messageID)), at}
	}
	recent := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	assert.Equal(t, []identifyReceipt{
		of("replayed", recent),
		of("still-current", time.Date(2026, 11, 11, 13, 0, 0, 0, time.UTC)),
		of("shared", recent),
		of("lost-identify", recent),
	}, kept)
}

// SqTrackerApart's input last delivered thirty seconds before intakeNow (fixtures).
func TestAnInputsLastDeliveryIsWrittenAtMostOnceAMinute(t *testing.T) {
	last := intakeNow.Add(-30 * time.Second)
	for name, tc := range map[string]struct {
		now, recorded time.Time
	}{
		"fifty seconds later":     {last.Add(50 * time.Second), last},
		"sixty one seconds later": {last.Add(61 * time.Second), last.Add(61 * time.Second)},
	} {
		t.Run(name, func(t *testing.T) {
			env := setup(t, testhelper.WithClock(testhelper.NewClock(tc.now).Now))

			deliverOK(t, env, delivery{path: segmentPath, key: sqTrackerApartKey,
				body: `{"type":"track","event":"Seen","userId":"user-1","messageId":"last-delivery"}`})

			input, err := scoped.New(env.DB, fixtures.SqTrackerApartID).EventSourceInput().Get(t.Context(), fixtures.EventSourceSqTrackerApartSegmentDefaultID)
			require.NoError(t, err)
			require.NotNil(t, input.LastDeliveredAt)
			assert.Equal(t, tc.recorded, input.LastDeliveredAt.UTC())
		})
	}
}

func TestAnInputsFirstDeliveryIsRecorded(t *testing.T) {
	env := setup(t)

	deliverSegmentOK(t, env, "track_server")

	input, err := scoped.New(env.DB, fixtures.StarkID).EventSourceInput().Get(t.Context(), fixtures.EventSourceStarkSegmentDefaultID)
	require.NoError(t, err)
	require.NotNil(t, input.LastDeliveredAt)
	assert.Equal(t, intakeNow, input.LastDeliveredAt.UTC())
}
