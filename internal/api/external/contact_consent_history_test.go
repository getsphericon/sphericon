package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/external/resources"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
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

// A Contact with no address, as one an Update cleared, still has an email entry: no Destination and no
// state, and the history of the addresses it had, the one with the latest fact first.
func TestTheConsentReadOfAContactWithoutAnAddressGivesThePastHistoryAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineClearedID)})

	require.NoError(t, err)
	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	assert.Equal(t, externalapi.ChannelStateNone, email.State)
	assert.Equal(t, externalapi.NilString{Null: true}, email.Destination)
	assert.Equal(t, externalapi.NilDestinationConfirmation{Null: true}, email.Confirmation)
	lines := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, []string{
		"cleared.before@optline.test current=false",
		"  2026-01-01 00:00:00 confirmed provenance=double_opt_in",
		"cleared.older@optline.test current=false",
		"  2025-12-01 00:00:00 confirmed provenance=double_opt_in",
	}, lines)
}

// A return the customer's server made says so in the history.
func TestTheConsentReadSaysTheServerMadeAReturn(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineReturnedID)})

	require.NoError(t, err)
	email := channelOf(t, read, externalapi.ChannelStateChannelEmail)
	lines := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, []string{
		"returned@optline.test current=true",
		"  2026-01-02 00:00:00 opted_out source=broadcasts via=api",
		"  2026-01-03 00:00:00 returned source=broadcasts via=api",
	}, lines)
}

// An Update that clears the address keeps the history recorded of it, as the address's past one.
func TestAnUpdateThatClearsTheAddressKeepsItsConsentHistory(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)

	_, err := c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Email: externalapi.OptNilEmailAddress{Set: true, Null: true},
	}, externalapi.ContactsUpdateParams{ContactID: entityIDString(fixtures.ContactOptlineReturnedID), IfMatch: testhelper.ETag(1)})

	require.NoError(t, err)
	view, err := testhelper.Module[*consentview.UseCase](env).Read(t.Context(), scoped.New(env.DB, fixtures.OptlineID), fixtures.ContactOptlineReturnedID)
	require.NoError(t, err)
	read := (&resources.ConverterImpl{}).ContactConsentToResource(view)
	email := channelOf(t, &read, externalapi.ChannelStateChannelEmail)
	assert.Equal(t, externalapi.NilString{Null: true}, email.Destination)
	lines := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, []string{
		"returned@optline.test current=false",
		"  2026-01-02 00:00:00 opted_out source=broadcasts via=api",
		"  2026-01-03 00:00:00 returned source=broadcasts via=api",
	}, lines)
}
