package site_test

import (
	"net/http"
	"path"
	"slices"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// vantageListed is the addresses of the Vantage Contacts the list keeps under the filter, sorted.
func vantageListed(t *testing.T, c *siteapi.Client, params siteapi.SiteContactsListParams) []string {
	t.Helper()
	params.WorkspaceId = fixtures.VantageID
	res, err := c.SiteContactsList(t.Context(), params)
	require.NoError(t, err)
	return slices.Sorted(slices.Values(lo.Map(res.Items, func(item siteapi.SiteContactResource, _ int) string { return item.Email })))
}

// stateFilter is the list's filter of one Channel's states.
func stateFilter(ch siteapi.ChannelStateChannel, states ...siteapi.ChannelState) siteapi.SiteContactsListParams {
	switch ch {
	case siteapi.ChannelStateChannelEmail:
		return siteapi.SiteContactsListParams{EmailState: states}
	case siteapi.ChannelStateChannelSMS:
		return siteapi.SiteContactsListParams{SmsState: states}
	case siteapi.ChannelStateChannelTelegram:
		return siteapi.SiteContactsListParams{TelegramState: states}
	}
	return siteapi.SiteContactsListParams{}
}

// optedOutOf is the list's filter of the Sending source an email address opted out of.
func optedOutOf(kind siteapi.SendingSourceKind, automationID int64) siteapi.SiteContactsListParams {
	params := siteapi.SiteContactsListParams{EmailOptedOutOf: siteapi.NewOptSendingSourceKind(kind)}
	if automationID != 0 {
		params.EmailOptedOutOfAutomationId = siteapi.NewOptEntityId(siteapi.EntityId(automationID))
	}
	return params
}

var (
	vantageReachable   = fixtures.VantageReachableEmail
	vantageSuppressed  = fixtures.VantageSuppressedEmail
	vantageEverything  = fixtures.VantageOptedOutEverythingEmail
	vantageBroadcasts  = fixtures.VantageOptedOutBroadcastsEmail
	vantageAutomation  = fixtures.VantageOptedOutAutomationEmail
	vantageUnconfirmed = fixtures.VantageUnconfirmedEmail
)

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): the list keeps, per Channel,
// the Contacts in the states asked for, any of them when several.
func TestTheContactsListFiltersByEachChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	email, sms, telegram := siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram
	want := map[siteapi.ChannelStateChannel]map[siteapi.ChannelState][]string{
		email: {
			siteapi.ChannelStateMayReceive:        {vantageAutomation, vantageReachable},
			siteapi.ChannelStateNeedsConfirmation: {vantageUnconfirmed},
			siteapi.ChannelStateOptedOut:          {vantageBroadcasts, vantageEverything},
			siteapi.ChannelStateSuppressed:        {vantageSuppressed},
			siteapi.ChannelStateNone:              nil,
		},
		sms: {
			siteapi.ChannelStateMayReceive:        {vantageReachable},
			siteapi.ChannelStateNeedsConfirmation: {vantageUnconfirmed},
			siteapi.ChannelStateOptedOut:          {vantageEverything},
			siteapi.ChannelStateSuppressed:        {vantageSuppressed},
			siteapi.ChannelStateNone:              {vantageAutomation, vantageBroadcasts},
		},
		telegram: {
			siteapi.ChannelStateMayReceive:        {vantageAutomation, vantageReachable},
			siteapi.ChannelStateNeedsConfirmation: nil,
			siteapi.ChannelStateOptedOut:          {vantageBroadcasts, vantageEverything},
			siteapi.ChannelStateSuppressed:        {vantageSuppressed},
			siteapi.ChannelStateNone:              {vantageUnconfirmed},
		},
	}

	got := map[siteapi.ChannelStateChannel]map[siteapi.ChannelState][]string{}
	for ch, states := range want {
		got[ch] = map[siteapi.ChannelState][]string{}
		for st := range states {
			got[ch][st] = vantageListed(t, c, stateFilter(ch, st))
		}
	}
	blocked := vantageListed(t, c, stateFilter(email, siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed))

	assert.Equal(t, want, got)
	assert.Equal(t, []string{vantageBroadcasts, vantageEverything, vantageSuppressed}, blocked, "any of several states")
}

// The "Opted out of" filter matches the Sending source exactly: an opt-out of everything is not one
// of Broadcasts or of an Automation, and an archived Automation's opt-outs are still found.
func TestTheContactsListFiltersByTheSendingSourceOptedOutOf(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	ctx := t.Context()

	welcome := optedOutOf(siteapi.SendingSourceKindAutomation, fixtures.AutomationVantageWelcomeID)
	everything := vantageListed(t, c, optedOutOf(siteapi.SendingSourceKindEverything, 0))
	broadcasts := vantageListed(t, c, optedOutOf(siteapi.SendingSourceKindBroadcasts, 0))
	live := vantageListed(t, c, welcome)
	_, err := c.SiteAutomationsArchive(ctx, siteapi.SiteAutomationsArchiveParams{WorkspaceId: fixtures.VantageID, ID: fixtures.AutomationVantageWelcomeID})
	require.NoError(t, err)
	archived := vantageListed(t, c, welcome)

	assert.Equal(t, []string{vantageEverything}, everything)
	assert.Equal(t, []string{vantageBroadcasts}, broadcasts)
	assert.Equal(t, []string{vantageAutomation}, live, "the opt-out of everything is not one of the Automation")
	assert.Equal(t, []string{vantageAutomation}, archived, "an archived Automation's opt-outs")
}

// The consent filters narrow with each other and with the list's others.
func TestTheContactsListConsentFiltersCombine(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	reachableLeaver := optedOutOf(siteapi.SendingSourceKindAutomation, fixtures.AutomationVantageWelcomeID)
	reachableLeaver.EmailState = []siteapi.ChannelState{siteapi.ChannelStateMayReceive}
	blockedLeaver := optedOutOf(siteapi.SendingSourceKindAutomation, fixtures.AutomationVantageWelcomeID)
	blockedLeaver.EmailState = []siteapi.ChannelState{siteapi.ChannelStateOptedOut}
	textable := stateFilter(siteapi.ChannelStateChannelSMS, siteapi.ChannelStateMayReceive, siteapi.ChannelStateNeedsConfirmation)
	textable.TelegramState = []siteapi.ChannelState{siteapi.ChannelStateNone}
	searched := stateFilter(siteapi.ChannelStateChannelEmail, siteapi.ChannelStateMayReceive)
	searched.Email = siteapi.NewOptString("reach")

	reachableLeavers := vantageListed(t, c, reachableLeaver)
	blockedLeavers := vantageListed(t, c, blockedLeaver)
	textables := vantageListed(t, c, textable)
	searchedOnes := vantageListed(t, c, searched)

	assert.Equal(t, []string{vantageAutomation}, reachableLeavers)
	assert.Empty(t, blockedLeavers)
	assert.Equal(t, []string{vantageUnconfirmed}, textables)
	assert.Equal(t, []string{vantageReachable}, searchedOnes)
}

// An `automation` source names its Automation, and no other kind does.
func TestTheContactsListRefusesAnIncompleteSendingSource(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	withoutID := optedOutOf(siteapi.SendingSourceKindAutomation, 0)
	withoutID.WorkspaceId = fixtures.VantageID
	_, err := c.SiteContactsList(t.Context(), withoutID)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	idOnBroadcasts := optedOutOf(siteapi.SendingSourceKindBroadcasts, fixtures.AutomationVantageWelcomeID)
	idOnBroadcasts.WorkspaceId = fixtures.VantageID
	_, err = c.SiteContactsList(t.Context(), idOnBroadcasts)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)

	idAlone := siteapi.SiteContactsListParams{WorkspaceId: fixtures.VantageID, EmailOptedOutOfAutomationId: siteapi.NewOptEntityId(fixtures.AutomationVantageWelcomeID)}
	_, err = c.SiteContactsList(t.Context(), idAlone)
	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}

// exportRowsIn asks for a CSV export of the Workspace's Contacts, follows its link and reads the
// file. The client holds one session token (SiteWithToken), which alone follows the link.
func exportRowsIn(t *testing.T, c *siteapi.Client, ws int64, in siteapi.SiteContactCsvExportInput) [][]string {
	t.Helper()
	link, err := c.SiteContactCsvExportsCreate(t.Context(), &in, siteapi.SiteContactCsvExportsCreateParams{WorkspaceId: siteapi.EntityId(ws)})
	require.NoError(t, err)
	res, err := c.SiteContactCsvExportsDownload(t.Context(), siteapi.SiteContactCsvExportsDownloadParams{WorkspaceId: siteapi.EntityId(ws), Token: path.Base(link.URL)})
	require.NoError(t, err)
	return csvExportRows(t, res)
}

// exportedEmails is the email column of an export's rows, sorted.
func exportedEmails(rows [][]string) []string {
	at := slices.Index(rows[0], "email")
	return slices.Sorted(slices.Values(lo.Map(rows[1:], func(r []string, _ int) string { return r[at] })))
}

// The Channel state of every Vantage Contact on every Channel reads the same through the consent
// read, the Contacts list's filter, a Segment preview and the CSV export's state column (ADR 0213):
// one expression, compiled once.
func TestEverySurfaceReadsTheSameChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteWithToken(t, env.SiteToken(t, fixtures.VantageOwnerVeraEmail, nil))
	contacts := map[string]int64{
		vantageReachable: fixtures.VantageReachableID, vantageSuppressed: fixtures.VantageSuppressedID,
		vantageEverything: fixtures.VantageOptedOutEverythingID, vantageBroadcasts: fixtures.VantageOptedOutBroadcastsID,
		vantageAutomation: fixtures.VantageOptedOutAutomationID, vantageUnconfirmed: fixtures.VantageUnconfirmedID,
	}
	channels := []siteapi.ChannelStateChannel{siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram}
	states := []siteapi.ChannelState{
		siteapi.ChannelStateNone, siteapi.ChannelStateMayReceive, siteapi.ChannelStateNeedsConfirmation,
		siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed,
	}
	columns := map[siteapi.ChannelStateChannel]siteapi.ContactCsvColumn{
		siteapi.ChannelStateChannelEmail:    siteapi.ContactCsvColumnEmailChannel,
		siteapi.ChannelStateChannelSMS:      siteapi.ContactCsvColumnSmsChannel,
		siteapi.ChannelStateChannelTelegram: siteapi.ContactCsvColumnTelegramChannel,
	}

	// The consent read leaves out a Channel the Contact has no Destination on: its state is none.
	read := map[string]map[siteapi.ChannelStateChannel]siteapi.ChannelState{}
	for email, id := range contacts {
		read[email] = map[siteapi.ChannelStateChannel]siteapi.ChannelState{}
		consent := siteStatesOf(t, c, id)
		for _, ch := range channels {
			read[email][ch] = lo.ValueOr(consent, ch, siteapi.ChannelStateNone)
		}
	}
	listed := lo.MapValues(contacts, func(int64, string) map[siteapi.ChannelStateChannel]siteapi.ChannelState {
		return map[siteapi.ChannelStateChannel]siteapi.ChannelState{}
	})
	previewed := map[siteapi.ChannelStateChannel]map[siteapi.ChannelState]int{}
	for _, ch := range channels {
		previewed[ch] = map[siteapi.ChannelState]int{}
		for _, st := range states {
			for _, email := range vantageListed(t, c, stateFilter(ch, st)) {
				listed[email][ch] = st
			}
			previewed[ch][st] = int(countVantage(t, c, `{"kind":"channelState","channel":"`+string(ch)+`","operator":"is","states":["`+string(st)+`"]}`))
		}
	}
	rows := exportRowsIn(t, c, fixtures.VantageID, siteapi.SiteContactCsvExportInput{Columns: append([]siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}, lo.Values(columns)...)})
	exported := map[string]map[siteapi.ChannelStateChannel]siteapi.ChannelState{}
	for email := range contacts {
		row := byEmail(t, rows, email)
		exported[email] = map[siteapi.ChannelStateChannel]siteapi.ChannelState{}
		for _, ch := range channels {
			// The export writes an empty cell for none.
			exported[email][ch] = siteapi.ChannelState(lo.CoalesceOrEmpty(row[string(ch)+".state"], string(siteapi.ChannelStateNone)))
		}
	}

	wantCounts := map[siteapi.ChannelStateChannel]map[siteapi.ChannelState]int{}
	for _, ch := range channels {
		wantCounts[ch] = map[siteapi.ChannelState]int{}
		for _, st := range states {
			wantCounts[ch][st] = lo.CountBy(lo.Values(read), func(byChannel map[siteapi.ChannelStateChannel]siteapi.ChannelState) bool { return byChannel[ch] == st })
		}
	}
	assert.Equal(t, read, listed, "the list filter")
	assert.Equal(t, read, exported, "the export's state column")
	assert.Equal(t, wantCounts, previewed, "a Segment preview")
}

// The export of the filtered list holds the Contacts the list shows: the consent filters and the
// list's others travel with it.
func TestTheFilteredListExportsTheContactsItShows(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteWithToken(t, env.SiteToken(t, fixtures.VantageOwnerVeraEmail, nil))
	dan := env.SiteWithToken(t, env.SiteToken(t, fixtures.DuffOwnerDanEmail, nil))
	columns := []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}

	blocked := stateFilter(siteapi.ChannelStateChannelEmail, siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed)
	blockedList := vantageListed(t, vera, blocked)
	blockedFile := exportedEmails(exportRowsIn(t, vera, fixtures.VantageID, siteapi.SiteContactCsvExportInput{Columns: columns, Filter: siteapi.NewOptSiteContactsFilterInput(siteapi.SiteContactsFilterInput{
		EmailState: blocked.EmailState,
	})}))
	leavers := optedOutOf(siteapi.SendingSourceKindAutomation, fixtures.AutomationVantageWelcomeID)
	leaversList := vantageListed(t, vera, leavers)
	leaversFile := exportedEmails(exportRowsIn(t, vera, fixtures.VantageID, siteapi.SiteContactCsvExportInput{Columns: columns, Filter: siteapi.NewOptSiteContactsFilterInput(siteapi.SiteContactsFilterInput{
		EmailOptedOutOf: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{
			Kind: siteapi.SendingSourceKindAutomation, AutomationId: siteapi.NewOptEntityId(fixtures.AutomationVantageWelcomeID),
		}),
	})}))
	vipsFile := exportedEmails(exportRowsIn(t, dan, fixtures.DuffID, siteapi.SiteContactCsvExportInput{Columns: columns, Filter: siteapi.NewOptSiteContactsFilterInput(siteapi.SiteContactsFilterInput{
		Email: siteapi.NewOptString("@filter.test"), Tag: siteapi.NewOptString("filter-vip"), Country: siteapi.NewOptCountryCode("GB"),
	})}))

	assert.Equal(t, []string{vantageBroadcasts, vantageEverything, vantageSuppressed}, blockedList)
	assert.Equal(t, blockedList, blockedFile)
	assert.Equal(t, []string{vantageAutomation}, leaversList)
	assert.Equal(t, leaversList, leaversFile)
	assert.Equal(t, []string{fixtures.ContactDuffVipGbEmail}, vipsFile, "the list's search, Tag and country")
}

// An export's filter names a whole Sending source.
func TestAnExportRefusesAnIncompleteSendingSource(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	_, err := vera.SiteContactCsvExportsCreate(t.Context(), &siteapi.SiteContactCsvExportInput{
		Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail},
		Filter: siteapi.NewOptSiteContactsFilterInput(siteapi.SiteContactsFilterInput{
			EmailOptedOutOf: siteapi.NewOptSendingSourceInput(siteapi.SendingSourceInput{Kind: siteapi.SendingSourceKindAutomation}),
		}),
	}, siteapi.SiteContactCsvExportsCreateParams{WorkspaceId: fixtures.VantageID})

	testhelper.SiteRefusal(t, err, http.StatusUnprocessableEntity)
}
