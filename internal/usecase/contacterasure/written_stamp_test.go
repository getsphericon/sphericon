package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// The Orders of an erased person outlive them, and a Warehouse feed sends them again without the
// person only if the Erasure wrote them (ADR 0417): the foreign key alone would detach them unseen.
func TestAnErasureDetachesThePersonsOrdersWithItsOwnStamp(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	// test writes: the Order of the person who is erased
	order, err := env.DB.Scoped(fixtures.InitechID).Order().Create().
		SetOrderID("erasure-stamp").SetCurrency("USD").SetContactID(fixtures.ContactErasableID).Save(ctx)
	require.NoError(t, err)

	eraseErasable(t, env)

	erasure := env.Unscoped.AnalyticsRemoval.Query().Where(
		analyticsremoval.KindEQ(analyticsremovalkind.Contact), analyticsremoval.SubjectID(fixtures.ContactErasableID)).OnlyX(ctx)
	after := env.Unscoped.Order.GetX(ctx, order.ID)
	assert.Nil(t, after.ContactID)
	assert.Equal(t, erasure.WrittenXid, after.WrittenXid)
	assert.Greater(t, after.WrittenXid, order.WrittenXid)
}
