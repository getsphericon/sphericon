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

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	insights "github.com/getsphericon/sphericon/internal/domain/insights/analyticsstore"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
)

// marker is the value of the fixture Event of fixtures.DunderStatuslessBuyerID, which the files must not
// hold once the Contact is erased.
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
	env := eetest.Setup(t, testhelper.CommittedOn(url))
	cfg := configOn(url, t.TempDir(), licenseKey(t, licensekey.FeatureAnalyticsStore))
	cfg.Sweep = 100 * time.Millisecond
	cfg.RewriteRows = rewriteRows
	shift := new(atomic.Int64)
	cfg.Now = func() time.Time { return time.Now().Add(time.Duration(shift.Load())) }
	srv, _ := launch(t, cfg)
	awaitLoaded(t, srv, fixtures.DunderID)
	return erasing{followed: followed{env: env, client: clientOf(srv, 1000*time.Hour), ws: fixtures.DunderID}, dir: cfg.Dir, shift: shift}
}

// erase runs the Erasure of the Contact, as its request does.
func (f followed) erase(t *testing.T, contact int64) {
	t.Helper()
	// test writes: Erase is the operation under test: the store follows what it removes
	require.NoError(t, testhelper.Module[*contacterasure.UseCase](f.env).Erase(t.Context(), f.env.DB.Scoped(f.ws),
		contacterasure.Identifier{ContactID: contact}, contacterasure.Requester{Kind: contactevents.RequestedByAPIToken, ID: 1}))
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
	erased, kept := int64(fixtures.DunderStatuslessBuyerID), int64(fixtures.DunderPendingBuyerID)
	loaded := e.answeredAfter(t, time.Time{}, at(1))
	require.Contains(t, loaded, erased)

	moment := time.Now()
	e.erase(t, erased)

	got := e.answeredAfter(t, moment, at(1))
	assert.NotContains(t, got, erased)
	assert.Contains(t, got, kept)
}

func TestTheMarkerOfAnErasedContactLeavesTheFileAfterTheWeeklyRewrite(t *testing.T) {
	e := followErasing(t, 0)
	erased := int64(fixtures.DunderStatuslessBuyerID)
	loaded := e.answeredAfter(t, time.Time{}, at(1))
	require.Contains(t, loaded, erased)
	moment := time.Now()
	e.erase(t, erased)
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
	erased := int64(fixtures.DunderStatuslessBuyerID)
	loaded := e.answeredAfter(t, time.Time{}, at(1))
	require.Contains(t, loaded, erased)

	e.erase(t, erased)

	require.Eventually(t, func() bool { return !e.markerOnDisk(t) }, time.Minute, 100*time.Millisecond, "the marker leaves the file with no week passed")
}

// A row that changed in Postgres is replaced in the file, and what it held before counts toward the
// rewrite as a removed row does.
func TestTheOldValueOfAReplacedRowLeavesTheFileOncePastTheDeletedRowsThreshold(t *testing.T) {
	e := followErasing(t, 1)
	e.answeredAfter(t, time.Time{}, at(1))
	onDisk := e.markerOnDisk(t)
	require.True(t, onDisk)

	// test writes: the change of the row the store must follow
	require.NoError(t, e.env.DB.Scoped(e.ws).Event().Update().Where(event.ContactID(fixtures.DunderStatuslessBuyerID)).
		SetProperties(map[string]any{"secret": "gone"}).Exec(t.Context()))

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
	f := followIn(t, fixtures.SegOrdersLapsedID)
	erased, kept := int64(fixtures.ContactSegOrdersLapsedAliceID), int64(fixtures.ContactSegOrdersLapsedBobID)
	orders := []condition.SetTest{{Order: &condition.OrderSetTest{Measure: conditiontree.MeasureCount, Operator: conditiontree.AtLeast, Times: 1}}}
	revenue := []condition.SetTest{{Order: &condition.OrderSetTest{Measure: conditiontree.MeasureRevenue, Operator: conditiontree.AtLeast, Amount: 1, Currency: "USD"}}}
	loaded := f.answeredAfter(t, time.Time{}, orders)
	require.Subset(t, loaded, []int64{erased, kept})

	moment := time.Now()
	f.erase(t, erased)

	for name, tests := range map[string][]condition.SetTest{"count": orders, "revenue": revenue} {
		got := f.answeredAfter(t, moment, tests)
		assert.NotContains(t, got, erased, name)
		assert.Contains(t, got, kept, name)
	}
}
