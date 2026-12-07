package site_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// siteHistoryLines is a Channel's Consent history as lines a reader compares: each Destination, past
// ones marked, then each of its facts with the time it occurred and what the page shows of it.
func siteHistoryLines(entry siteapi.ChannelConsent) []string {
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
			for _, ev := range []siteapi.NilString{e.Wording, e.Source, e.Brand} {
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

// The reachable Contact's address was confirmed, opted out of everything, returned, and bounced, its
// Suppression lifted the next day; a stop that occurred before the return but arrived after it is
// shown at its own time as one that changed nothing (ADR 0154). The address an Update replaced
// follows, marked past, with its imported Confirmation and its opt-out of Broadcasts. The state
// above stays the one the facts leave: the address may receive.
func TestThePageReadsTheConsentHistoryOfTheCurrentAddressAndAPastOne(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	email := siteChannelOf(t, c, vantageConsentParams(fixtures.VantageReachableID), siteapi.ChannelStateChannelEmail)

	assert.Equal(t, siteapi.ChannelStateMayReceive, email.State)
	assert.Equal(t, []string{
		"reachable@vantage.test current=true",
		"  2026-01-01 00:00:00 confirmed provenance=double_opt_in",
		"  2026-01-02 00:00:00 opted_out source=everything via=manual",
		"  2026-01-02 12:00:00 opted_out changed nothing source=everything via=one_click",
		"  2026-01-03 00:00:00 returned source=everything",
		"  2026-01-04 00:00:00 suppressed reason=bounce",
		"  2026-01-05 00:00:00 suppression_lifted reason=bounce",
		"reachable.before@vantage.test current=false",
		`  2025-06-01 00:00:00 confirmed provenance=imported "Keep me posted" "vantage.test/old-signup" "Vantage"`,
		"  2025-07-01 00:00:00 opted_out source=broadcasts via=imported",
	}, siteHistoryLines(email))
}

// A fact no Event records stands on its row: the opt-outs of everything on sms and Telegram and the
// number's Confirmation, which the fixtures hold as rows alone, are in the history of the number and
// of the Telegram user.
func TestThePageReadsAFactWithNoEventFromItsRow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := vantageConsentParams(fixtures.VantageOptedOutEverythingID)

	sms := siteChannelOf(t, c, params, siteapi.ChannelStateChannelSMS)
	telegram := siteChannelOf(t, c, params, siteapi.ChannelStateChannelTelegram)

	assert.Equal(t, []string{
		"+14155552323 current=true",
		"  2026-01-01 00:00:00 opted_out source=everything",
		"  2026-01-01 00:00:00 confirmed provenance=keyword",
	}, siteHistoryLines(sms))
	assert.Equal(t, []string{
		"22323 current=true",
		"  2026-01-01 00:00:00 opted_out source=everything",
	}, siteHistoryLines(telegram))
}
