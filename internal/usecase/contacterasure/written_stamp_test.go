package contacterasure_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/analyticsremoval"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// The Orders of an erased person outlive them, and a Warehouse feed sends them again without the
// person only if the Erasure wrote them (ADR 0417): the foreign key alone would detach them unseen.
func TestAnErasureDetachesThePersonsOrdersWithItsOwnStamp(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	order := env.Unscoped.Order.GetX(ctx, fixtures.OrderAcmeID)

	err := erase(t, env, fixtures.AcmeID, contacterasure.Identifier{ContactID: fixtures.ContactAliceID})
	require.NoError(t, err)

	erasure := env.Unscoped.AnalyticsRemoval.Query().Where(
		analyticsremoval.KindEQ(analyticsremovalkind.Contact), analyticsremoval.SubjectID(fixtures.ContactAliceID)).OnlyX(ctx)
	after := env.Unscoped.Order.GetX(ctx, order.ID)
	assert.Nil(t, after.ContactID)
	assert.Equal(t, erasure.WrittenXid, after.WrittenXid)
	assert.Greater(t, after.WrittenXid, order.WrittenXid)
}
