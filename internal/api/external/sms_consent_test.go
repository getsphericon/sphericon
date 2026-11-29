package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func smsConsentOf(contactID int64) externalapi.SmsConsentsGetParams {
	return externalapi.SmsConsentsGetParams{ContactId: externalapi.EntityId(contactID)}
}

// An API client (and so an agent over MCP) reads a Contact's SMS consent as the Contact card does:
// the Confirmation with its provenance and evidence, then the opt-out that ends it (ADR 0077).
// Krusty has a phone of each: no consent yet, a Confirmation, and an opt-out recorded by hand.
func TestAnAPIClientReadsAContactsSMSConfirmationAndOptOut(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.KrustyID, apitokens.ScopeContactsRead))

	before, err := c.SmsConsentsGet(ctx, smsConsentOf(fixtures.ContactKrustyTexterID))
	require.NoError(t, err)
	confirmed, err := c.SmsConsentsGet(ctx, smsConsentOf(fixtures.ContactKrustyConfirmedID))
	require.NoError(t, err)
	stopped, err := c.SmsConsentsGet(ctx, smsConsentOf(fixtures.ContactKrustyOptedOutID))
	require.NoError(t, err)

	none := before
	assert.Equal(t, fixtures.ContactKrustyTexterPhone, none.Phone.Value)
	assert.True(t, none.Confirmation.Null, "no consent yet")
	assert.True(t, none.OptOut.Null, "no opt-out yet")

	consent := confirmed
	require.False(t, consent.Confirmation.Null)
	evidence := consent.Confirmation.Value
	assert.Equal(t, externalapi.ConfirmationProvenanceImported, evidence.Provenance)
	assert.Equal(t, "Yes, text me offers from Krusty. Reply STOP to opt out.", evidence.Wording.Value)
	assert.Equal(t, "checkout form", evidence.Source.Value)
	assert.Equal(t, "Krusty", evidence.Brand.Value)
	confirmedAt := time.Time(evidence.ConfirmedAt)
	assert.False(t, confirmedAt.IsZero(), "when the number consented")

	optedOut := stopped
	require.False(t, optedOut.OptOut.Null, "opted out")
	assert.Equal(t, externalapi.OptOutViaManual, optedOut.OptOut.Value.Via)
	assert.True(t, optedOut.Confirmation.Null, "the opt-out ended the consent")
}

func TestReadingSMSConsentNeedsContactsReadAndStaysInTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	_, writer := env.ExternalScoped(t, apitokens.ScopeContactsWrite).SmsConsentsGet(ctx, smsConsentOf(fixtures.ContactTexterID))
	_, foreign := env.ExternalScoped(t, apitokens.ScopeContactsRead).SmsConsentsGet(ctx, smsConsentOf(fixtures.TyrellMatrixConfirmedID))

	testhelper.ExternalRefusal(t, writer, http.StatusForbidden)
	testhelper.ExternalRefusal(t, foreign, http.StatusNotFound)
}
