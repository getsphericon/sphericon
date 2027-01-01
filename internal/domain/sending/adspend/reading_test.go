package adspend_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	entadspend "github.com/getsphericon/sphericon/ent/adspend"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// reads are two reads of the history of one ad account, through two Connections of its Provider. The app refuses a
// second Connection of an account that is authorized in a browser, and not one of an account opened by a key.
type reads struct {
	t   *testing.T
	env *testhelper.TestEnv
	day time.Time
	// earlier began before later.
	earlier, later adspend.Reading
}

const readAccount = "act-1"

func newReads(t *testing.T) reads {
	t.Helper()
	day := time.Date(2026, time.March, 1, 0, 0, 0, 0, time.UTC)
	of := func(connection int64, startedAt time.Time) adspend.Reading {
		return adspend.Reading{
			ConnectionID: connection, ProviderID: "shopify", AccountID: readAccount,
			StartedAt: startedAt, FirstDay: day, LastDay: day.AddDate(0, 0, 30),
		}
	}
	began := day.AddDate(0, 0, 31)
	return reads{
		t: t, env: testhelper.Setup(t), day: day,
		earlier: of(fixtures.ConnectionAcmeShopifyID, began),
		later:   of(fixtures.ConnectionAcmeSubscribedShopifyID, began.Add(time.Minute)),
	}
}

func (r reads) within(apply func(ts *scoped.Scoped, spend *adspend.Module) error) {
	r.t.Helper()
	require.NoError(r.t, r.env.Bus.WithinScopedTx(r.t.Context(), scoped.New(r.env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		return apply(ts, testhelper.Module[*adspend.Module](r.env))
	}))
}

// keep keeps a page of the read, on which each of the campaigns spent the amount.
func (r reads) keep(of adspend.Reading, amount int64, campaigns ...string) {
	r.t.Helper()
	rows := lo.Map(campaigns, func(campaign string, _ int) adspend.ReadRow {
		return adspend.ReadRow{CampaignID: campaign, Day: r.day, Currency: "USD", Spend: decimal.NewFromInt(amount), Clicks: &amount}
	})
	r.within(func(ts *scoped.Scoped, spend *adspend.Module) error {
		// test writes: the page is the operation under test
		unsettled, err := spend.KeepPage(r.t.Context(), ts, of, adspend.KeepPageInput{Rows: rows})
		require.Empty(r.t, unsettled)
		return err
	})
}

func (r reads) end(of adspend.Reading) {
	r.t.Helper()
	r.within(func(ts *scoped.Scoped, spend *adspend.Module) error {
		// test writes: the end of the read is the operation under test
		return spend.EndPeriod(r.t.Context(), ts, of)
	})
}

// spent is what each campaign of the account spent, and its clicks, which are the same number.
func (r reads) spent() map[string]int64 {
	r.t.Helper()
	rows, err := scoped.New(r.env.DB, fixtures.AcmeID).AdSpend().Query().Where(entadspend.AccountID(readAccount)).All(r.t.Context())
	require.NoError(r.t, err)
	return lo.SliceToMap(rows, func(row *ent.AdSpend) (string, int64) {
		require.Equal(r.t, row.Spend.IntPart(), lo.FromPtr(row.Clicks))
		return row.CampaignID, row.Spend.IntPart()
	})
}

func TestAReadThatEndsLeavesWhatALaterOneKept(t *testing.T) {
	r := newReads(t)
	r.keep(r.earlier, 1, "1", "2")
	r.keep(r.later, 2, "1", "2")

	r.end(r.earlier)
	assert.Equal(t, map[string]int64{"1": 2, "2": 2}, r.spent(), "the later read has not ended, and never writes the page again")

	r.end(r.later)
	assert.Equal(t, map[string]int64{"1": 2, "2": 2}, r.spent())
}

func TestAPageOfAnEarlierReadChangesNothingOfALaterOne(t *testing.T) {
	r := newReads(t)
	r.keep(r.later, 2, "1", "2")
	r.keep(r.earlier, 1, "1", "2", "3")
	assert.Equal(t, map[string]int64{"1": 2, "2": 2, "3": 1}, r.spent(), "what only the earlier has is kept until the later ends")

	r.end(r.later)
	assert.Equal(t, map[string]int64{"1": 2, "2": 2, "3": 0}, r.spent())

	r.keep(r.earlier, 1, "3")
	r.end(r.earlier)
	assert.Equal(t, map[string]int64{"1": 2, "2": 2, "3": 0}, r.spent(), "nor does it bring back what the later no longer found")
}
