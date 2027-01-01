package contacterasure_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A User's Contact is erased as any other, so what is named by its subject_id is the subject's too
// (ADR 0231).
func TestTheErasureOfAUsersContactNamesItByItsSubjectID(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return testhelper.Module[*contacterasure.UseCase](env).EraseOfUsersIn(t.Context(), tx, fixtures.ActivityPerryID)
	})
	require.NoError(t, err)

	msgs := env.QueuedMessages(t, systemevent.ContactErased)
	subjects := lo.Map(msgs, func(m testhelper.QueuedMessage, _ int) any { return m.Data["subjectId"] })
	assert.Equal(t, []any{"user:" + strconv.Itoa(fixtures.ActivityPerryID)}, subjects)
}
