package outboundmessages_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestNarrowingPreferenceLinkAcceptsRawAddressesWithoutAHolder(t *testing.T) {
	env := testhelper.Setup(t)
	out := testhelper.Module[*outboundmessages.Module](env)
	s := scoped.New(env.DB, fixtures.AcmeID)
	ctx := t.Context()
	link, err := out.NarrowingLink(ctx, s, "  Missing-Person@Example.Com  ")
	require.NoError(t, err)
	assert.Contains(t, link.URL, "/e/u/")
	assert.NotContains(t, link.URL, "example.com")
	assert.False(t, link.ExpiresAt.IsZero())

	_, err = out.NarrowingLink(ctx, s, "not an address")
	require.ErrorIs(t, err, unsubscribes.ErrDestinationInvalid)
}
