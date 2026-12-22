package analyticsstore_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	insights "github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderfactkind"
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

// An erased Contact's Orders leave every Order answer once the removal is applied, and another
// Contact's stay.
func TestAnErasedContactsOrdersLeaveEveryOrderAnswer(t *testing.T) {
	f := follow(t)
	erased, kept := f.newContact(t, "erased-orders@example.com"), f.newContact(t, "kept-orders@example.com")
	written := time.Now()
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		for i, c := range []int64{erased, kept} {
			// test writes: the Orders the store loads and the Erasure removes
			o, err := ts.Order().Create().SetOrderID(fmt.Sprintf("ER-%d", i)).SetContactID(c).SetCurrency("USD").Save(t.Context())
			if err != nil {
				return err
			}
			if err := ts.OrderMovement().Create().SetOrderID(o.ID).SetKind(orderfactkind.Completed).SetCurrency("USD").SetAmount(1000).
				SetOccurredAt(time.Now()).Exec(t.Context()); err != nil {
				return err
			}
		}
		return nil
	}))
	orders := []condition.SetTest{{Order: &condition.OrderSetTest{Measure: conditiontree.MeasureCount, Operator: conditiontree.AtLeast, Times: 1}}}
	revenue := []condition.SetTest{{Order: &condition.OrderSetTest{Measure: conditiontree.MeasureRevenue, Operator: conditiontree.AtLeast, Amount: 1000, Currency: "USD"}}}
	loaded := f.answeredAfter(t, written, orders)
	require.Subset(t, loaded, []int64{erased, kept})

	moment := time.Now()
	module := insights.New(f.env.Bus, time.Now)
	require.NoError(t, f.env.Bus.WithinScopedTx(t.Context(), f.env.DB.Scoped(fixtures.DunderID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Erasure's effect on the Contact, which leaves its Orders with no Contact
		if err := ts.Contact().DeleteOneID(erased).Exec(t.Context()); err != nil {
			return err
		}
		return module.RecordContact(t.Context(), ts, erased)
	}))

	for name, tests := range map[string][]condition.SetTest{"count": orders, "revenue": revenue} {
		got := f.answeredAfter(t, moment, tests)
		assert.NotContains(t, got, erased, name)
		assert.Contains(t, got, kept, name)
	}
}
