package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// reachableHistory is the Consent history of the reachable Vantage Contact's current address and of
// the one an Update replaced (fixtures/events.yml, fixtures/suppressions.yml).
var reachableHistory = []string{
	"  2026-01-01 00:00:00 confirmed provenance=double_opt_in",
	"  2026-01-02 00:00:00 opted_out source=everything via=manual",
	"  2026-01-02 12:00:00 opted_out changed nothing via=one_click",
	"  2026-01-03 00:00:00 returned source=everything",
	"  2026-01-04 00:00:00 suppressed reason=bounce",
	"  2026-01-05 00:00:00 suppression_lifted reason=bounce",
}

var replacedHistory = []string{
	`  2025-06-01 00:00:00 confirmed provenance=imported "Keep me posted" "vantage.test/old-signup" "Vantage"`,
	"  2025-07-01 00:00:00 opted_out source=broadcasts via=imported",
}

// The read gives, in time order, a Confirmation, an opt-out, a return and a Suppression and its
// lifting of the current address, with a stop that occurred before the return shown at its own time
// as one that changed nothing (ADR 0154); then the facts of the address an Update replaced.
func TestTheConsentReadGivesTheHistoryOfTheCurrentAddressAndAReplacedOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead))

	email := channelOf(t, consentOf(t, c, fixtures.VantageReachableID), externalapi.ChannelStateChannelEmail)

	assert.Equal(t, externalapi.ChannelStateMayReceive, email.State)
	emailLines := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, lo.Flatten([][]string{
		{"reachable@vantage.test current=true"}, reachableHistory,
		{"reachable.before@vantage.test current=false"}, replacedHistory,
	}), emailLines)
}

// A Contact whose address an Update cleared still has an email entry: no Destination and no state,
// and the history of the addresses it had, the one with the latest fact first.
func TestTheConsentReadOfAContactWithoutAnAddressGivesThePastHistoryAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	id := entityIDString(fixtures.VantageReachableID)
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ContactId: id})
	require.NoError(t, err)
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Email: externalapi.OptNilEmailAddress{Set: true, Null: true},
	}, externalapi.ContactsUpdateParams{ContactId: id, IfMatch: read.ETag})
	require.NoError(t, err)

	email := channelOf(t, consentOf(t, c, fixtures.VantageReachableID), externalapi.ChannelStateChannelEmail)

	assert.Equal(t, externalapi.ChannelStateNone, email.State)
	assert.Equal(t, externalapi.NilString{Null: true}, email.Destination)
	assert.Equal(t, externalapi.NilDestinationConfirmation{Null: true}, email.Confirmation)
	emailLines := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, lo.Flatten([][]string{
		{"reachable@vantage.test current=false"}, reachableHistory,
		{"reachable.before@vantage.test current=false"}, replacedHistory,
	}), emailLines)
}
