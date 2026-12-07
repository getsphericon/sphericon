package external_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// historyLines is a Channel's Consent history as lines a reader compares: each Destination, past ones
// marked, then each of its facts with the time it occurred and what it says.
func historyLines(entry externalapi.ChannelConsent) []string {
	var out []string
	for _, h := range entry.History {
		out = append(out, fmt.Sprintf("%s current=%t", lo.FromPtr(h.Destination.Ptr()), h.Current))
		for i := range h.Entries {
			e := &h.Entries[i]
			parts := []string{time.Time(e.OccurredAt).UTC().Format(time.DateTime), string(e.Kind)}
			if e.ChangedNothing {
				parts = append(parts, "changed nothing")
			}
			if v, ok := e.Provenance.Get(); ok {
				parts = append(parts, "provenance="+string(v))
			}
			for _, ev := range []externalapi.NilString{e.Wording, e.Source, e.Brand} {
				if v, ok := ev.Get(); ok {
					parts = append(parts, fmt.Sprintf("%q", v))
				}
			}
			if v, ok := e.SendingSource.Get(); ok {
				parts = append(parts, "source="+string(v.Kind))
			}
			if v, ok := e.Via.Get(); ok {
				parts = append(parts, "via="+string(v))
			}
			if v, ok := e.SuppressionReason.Get(); ok {
				parts = append(parts, "reason="+string(v))
			}
			out = append(out, "  "+strings.Join(parts, " "))
		}
	}
	return out
}

// reachableHistory is the Consent history of the reachable Vantage Contact's current address and of
// the one an Update replaced (fixtures/events.yml, fixtures/suppressions.yml).
var reachableHistory = []string{
	"  2026-01-01 00:00:00 confirmed provenance=double_opt_in",
	"  2026-01-02 00:00:00 opted_out source=everything via=manual",
	"  2026-01-02 12:00:00 opted_out changed nothing source=everything via=one_click",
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
	assert.Equal(t, lo.Flatten([][]string{
		{"reachable@vantage.test current=true"}, reachableHistory,
		{"reachable.before@vantage.test current=false"}, replacedHistory,
	}), historyLines(email))
}

// A Contact whose address an Update cleared still has an email entry: no Destination and no state,
// and the history of the addresses it had, the one with the latest fact first.
func TestTheConsentReadOfAContactWithoutAnAddressGivesThePastHistoryAlone(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.VantageID, apitokens.ScopeContactsRead, apitokens.ScopeContactsWrite))
	id := externalapi.EntityId(fixtures.VantageReachableID)
	read, err := c.ContactsGet(t.Context(), externalapi.ContactsGetParams{ID: id})
	require.NoError(t, err)
	_, err = c.ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{
		Revision: read.Revision, Email: externalapi.OptNilEmailAddress{Set: true, Null: true},
	}, externalapi.ContactsUpdateParams{ID: id})
	require.NoError(t, err)

	email := channelOf(t, consentOf(t, c, fixtures.VantageReachableID), externalapi.ChannelStateChannelEmail)

	assert.Equal(t, externalapi.ChannelStateNone, email.State)
	assert.Equal(t, externalapi.NilString{Null: true}, email.Destination)
	assert.Equal(t, externalapi.NilDestinationConfirmation{Null: true}, email.Confirmation)
	assert.Equal(t, lo.Flatten([][]string{
		{"reachable@vantage.test current=false"}, reachableHistory,
		{"reachable.before@vantage.test current=false"}, replacedHistory,
	}), historyLines(email))
}
