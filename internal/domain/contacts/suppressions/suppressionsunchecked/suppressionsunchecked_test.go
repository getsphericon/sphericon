package suppressionsunchecked_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions/suppressionsunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

func TestEraseContactKeepsTheSuppressionRefusingTheAddress(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.InitechID)

	require.NoError(t, suppressionsunchecked.New().EraseContact(ctx, s, int64(fixtures.ContactErasableID), ""))

	row, err := s.Suppression().Get(ctx, fixtures.SuppressionErasableID)
	require.NoError(t, err)
	assert.Nil(t, row.LiftedAt)
	verdict, err := eligibility.New().Check(ctx, s, eligibility.CheckInput{Channel: channels.Email, Destination: row.Destination, Mode: eligibility.Marketing(sendingsource.Broadcasts())})
	require.NoError(t, err)
	assert.False(t, verdict.Eligible)
}
