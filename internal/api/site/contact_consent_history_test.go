package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The reachable Contact's address was confirmed, opted out of everything, returned, and bounced, its
// Suppression lifted the next day; a stop that occurred before the return but arrived after it is
// shown at its own time as one that changed nothing (ADR 0154). The address an Update replaced
// follows, marked past, with its imported Confirmation and its opt-out of Broadcasts. The state
// above stays the one the facts leave: the address may receive.
func TestSiteContactConsentsGetHoldsTheHistoryOfTheCurrentAddressAndAPastOne(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageReachableID)}

	consent, err := vera.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	email := channelConsent(consent, siteapi.ChannelStateChannelEmail)
	history := testhelper.ConsentHistoryLines(t, &email)
	assert.Equal(t, siteapi.ChannelStateMayReceive, email.State)
	assert.Equal(t, []string{
		"reachable@vantage.test current=true",
		"  2026-01-01 00:00:00 confirmed provenance=double_opt_in",
		"  2026-01-02 00:00:00 opted_out source=everything via=manual",
		"  2026-01-02 12:00:00 opted_out changed nothing via=one_click",
		"  2026-01-03 00:00:00 returned source=everything",
		"  2026-01-04 00:00:00 suppressed reason=bounce",
		"  2026-01-05 00:00:00 suppression_lifted reason=bounce",
		"reachable.before@vantage.test current=false",
		`  2025-06-01 00:00:00 confirmed provenance=imported "Keep me posted" "vantage.test/old-signup" "Vantage"`,
		"  2025-07-01 00:00:00 opted_out source=broadcasts via=imported",
	}, history)
}

// A fact no Event records stands on its row: the opt-outs of everything on sms and Telegram and the
// number's Confirmation, which the fixtures hold as rows alone, are in the history of the number and
// of the Telegram user.
func TestSiteContactConsentsGetReadsAFactWithNoEventFromItsRow(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactConsentsGetParams{WorkspaceID: eid(fixtures.VantageID), ContactID: eid(fixtures.VantageOptedOutEverythingID)}

	consent, err := vera.SiteContactConsentsGet(t.Context(), params)

	require.NoError(t, err)
	sms := channelConsent(consent, siteapi.ChannelStateChannelSMS)
	telegram := channelConsent(consent, siteapi.ChannelStateChannelTelegram)
	smsHistory, telegramHistory := testhelper.ConsentHistoryLines(t, &sms), testhelper.ConsentHistoryLines(t, &telegram)
	assert.Equal(t, []string{
		"+14155552323 current=true",
		"  2026-01-01 00:00:00 opted_out source=everything",
		"  2026-01-01 00:00:00 confirmed provenance=keyword",
	}, smsHistory)
	assert.Equal(t, []string{
		"22323 current=true",
		"  2026-01-01 00:00:00 opted_out source=everything",
	}, telegramHistory)
}
