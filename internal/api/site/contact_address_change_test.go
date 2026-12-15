package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A member who changes a Contact's email in the editor leaves the new address with the opt-outs of
// the old one, which the Contact's consent read names as the old address's were made (ADR 0265, ADR 0270).
func TestChangingAContactsEmailInTheEditorCarriesItsOptOutsToTheNewAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	ctx := t.Context()
	id := int64(fixtures.VantageOptedOutBroadcastsID)
	form := testhelper.SiteContactEdit(ctx, t, c, fixtures.VantageID, id, func(in *siteapi.SiteUpdateContactInput) {
		in.Email = "moved@vantage.test"
	})

	_, err := c.SiteContactsUpdate(ctx, form, siteapi.SiteContactsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.VantageID), ID: idStr(id)})
	require.NoError(t, err)

	email := siteChannelOf(t, c, vantageConsentParams(id), siteapi.ChannelStateChannelEmail)
	assert.Equal(t, siteapi.ChannelStateOptedOut, email.State)
	vias := lo.Map(email.OptOuts, func(o siteapi.StandingOptOut, _ int) siteapi.NilOptOutVia { return o.Via })
	assert.Equal(t, []siteapi.NilOptOutVia{siteapi.NewNilOptOutVia(siteapi.OptOutViaManual)}, vias)
}
