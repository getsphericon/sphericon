package analyticsstore_test

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	insights "github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const marker = "erased-marker-5f3a9c1e7b"

// erasing is a followed store whose clock the test moves and whose rewrite threshold it sets.
type erasing struct {
	followed
	dir   string
	shift *atomic.Int64
}

func followErasing(t *testing.T, rewriteRows int) erasing {
	t.Helper()
	url := testhelper.RealDBURL(t)
	env := testhelper.Setup(t, testhelper.CommittedOn(url))
	cfg := configOn(url, t.TempDir(), licenseKey(t, licensekey.FeatureAnalyticsStore))
	cfg.Sweep = 100 * time.Millisecond
	cfg.RewriteRows = rewriteRows
	shift := new(atomic.Int64)
	cfg.Now = func() time.Time { return time.Now().Add(time.Duration(shift.Load())) }
	srv, _ := launch(t, cfg)
	awaitLoaded(t, srv, fixtures.DunderID)
	return erasing{followed: followed{env: env, client: clientOf(srv, 1000*time.Hour)}, dir: cfg.Dir, shift: shift}
}

// recordMarked writes an Event of the Contact whose properties carry the marker.
func (e erasing) recordMarked(t *testing.T, contact int64) int64 {
	t.Helper()
	var id int64
	require.NoError(t, e.env.Bus.WithinScopedTx(t.Context(), e.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: an Event with a value to look for in the file's bytes
		ev, err := ts.Event().Create().SetAction(followedAction).SetContactID(contact).SetProperties(map[string]any{"secret": marker}).Save(t.Context())
		id = ev.ID
		return err
	}))
	return id
}

// erase does what an Erasure does to the Event: anonymizes it in place, deletes the Contact and records
// the removal, in one transaction.
func (e erasing) erase(t *testing.T, contact, event int64) {
	t.Helper()
	module := insights.New(e.env.Bus, time.Now)
	require.NoError(t, e.env.Bus.WithinScopedTx(t.Context(), e.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Erasure's effects on the Event and the Contact
		if err := ts.Event().UpdateOneID(event).ClearContactID().SetProperties(map[string]any{}).Exec(t.Context()); err != nil {
			return err
		}
		if err := ts.Contact().DeleteOneID(contact).Exec(t.Context()); err != nil {
			return err
		}
		return module.RecordContact(t.Context(), ts, contact)
	}))
}

func (e erasing) markerOnDisk(t *testing.T) bool {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(e.dir, "*"))
	require.NoError(t, err)
	for _, f := range files {
		b, err := os.ReadFile(f)
		if errors.Is(err, os.ErrNotExist) {
			// A file the store swapped or checkpointed away between the listing and the read.
			continue
		}
		require.NoError(t, err)
		if bytes.Contains(b, []byte(marker)) {
			return true
		}
	}
	return false
}

func TestAnErasedContactIsInNoAnswerOnceItsRemovalIsApplied(t *testing.T) {
	e := followErasing(t, 0)
	erased, kept := e.newContact(t, "erased@example.com"), e.newContact(t, "kept@example.com")
	written := time.Now()
	event := e.recordMarked(t, erased)
	e.record(t, &kept)
	loaded := e.answeredAfter(t, written, at(1))
	require.Contains(t, loaded, erased)

	moment := time.Now()
	e.erase(t, erased, event)

	got := e.answeredAfter(t, moment, at(1))
	assert.NotContains(t, got, erased)
	assert.Contains(t, got, kept)
}

func TestTheMarkerOfAnErasedContactLeavesTheFileAfterTheWeeklyRewrite(t *testing.T) {
	e := followErasing(t, 0)
	erased := e.newContact(t, "erased@example.com")
	written := time.Now()
	event := e.recordMarked(t, erased)
	loaded := e.answeredAfter(t, written, at(1))
	require.Contains(t, loaded, erased)
	moment := time.Now()
	e.erase(t, erased, event)
	e.answeredAfter(t, moment, at(1))

	onDisk := e.markerOnDisk(t)
	require.True(t, onDisk, "a DELETE leaves the bytes in the file until it is rewritten")

	e.shift.Store(int64(8 * 24 * time.Hour))

	require.Eventually(t, func() bool { return !e.markerOnDisk(t) }, time.Minute, 100*time.Millisecond, "the marker leaves the file")
	after := e.answeredAfter(t, time.Now(), at(1))
	assert.NotContains(t, after, erased)
}

func TestTheMarkerLeavesTheFileSoonerOncePastTheDeletedRowsThreshold(t *testing.T) {
	e := followErasing(t, 1)
	erased := e.newContact(t, "erased@example.com")
	written := time.Now()
	event := e.recordMarked(t, erased)
	loaded := e.answeredAfter(t, written, at(1))
	require.Contains(t, loaded, erased)

	e.erase(t, erased, event)

	require.Eventually(t, func() bool { return !e.markerOnDisk(t) }, time.Minute, 100*time.Millisecond, "the marker leaves the file with no week passed")
}

func TestAWorkspacesFinalErasureRemovesItsFile(t *testing.T) {
	e := followErasing(t, 0)
	require.FileExists(t, filePath(e.dir, fixtures.DunderID))
	module := insights.New(e.env.Bus, time.Now)

	require.NoError(t, e.env.Bus.WithinScopedTx(t.Context(), e.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		return module.RecordWorkspace(t.Context(), ts)
	}))

	require.Eventually(t, func() bool {
		_, err := os.Stat(filePath(e.dir, fixtures.DunderID))
		return os.IsNotExist(err)
	}, time.Minute, 100*time.Millisecond, "the file is removed")
	a, err := e.client.Sets(t.Context(), fixtures.DunderID, at(1))
	require.NoError(t, err)
	assert.Nil(t, a.Sets, "the store no longer answers the Workspace")
}
