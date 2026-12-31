package site_test

import (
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
	params.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.VantageID)
	res, err := c.SiteContactsList(t.Context(), params)
	require.NoError(t, err)
	return slices.Sorted(slices.Values(lo.Map(res.Items, func(item siteapi.SiteContactListItem, _ int) string { return item.Email })))
}

// stateFilter is the list's filter of one Channel's states.
func stateFilter(ch siteapi.ChannelStateChannel, states ...siteapi.ChannelState) siteapi.SiteContactsListParams {
	return siteapi.SiteContactsListParams{Channel: siteapi.NewOptChannelStateChannel(ch), ChannelState: states}
}

// listedIDs is the Contacts of the Workspace the list keeps under the filter, in the list's order.
func listedIDs(t *testing.T, c *siteapi.Client, ws int64, params siteapi.SiteContactsListParams) []siteapi.EntityID {
	t.Helper()
	params.WorkspaceID = testhelper.EID[siteapi.EntityID](ws)
	res, err := c.SiteContactsList(t.Context(), params)
	require.NoError(t, err)
	return lo.Map(res.Items, func(item siteapi.SiteContactListItem, _ int) siteapi.EntityID { return item.ID })
}

var (
	vantageReachable   = fixtures.VantageReachableEmail
	vantageSuppressed  = fixtures.VantageSuppressedEmail
	vantageEverything  = fixtures.VantageOptedOutEverythingEmail
	vantageBroadcasts  = fixtures.VantageOptedOutBroadcastsEmail
	vantageAutomation  = fixtures.VantageOptedOutAutomationEmail
	vantageUnconfirmed = fixtures.VantageUnconfirmedEmail
)

// A listed Contact carries its state on each Channel, the one the list filters it by.
func TestTheContactsListShowsEachContactsChannelStates(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	res, err := c.SiteContactsList(t.Context(), siteapi.SiteContactsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.VantageID)})
	require.NoError(t, err)
	got := map[string][3]siteapi.ChannelState{}
	for _, item := range res.Items {
		got[item.Email] = [3]siteapi.ChannelState{item.EmailState, item.SMSState, item.TelegramState}
	}
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateSuppressed, siteapi.ChannelStateSuppressed, siteapi.ChannelStateSuppressed}, got[vantageSuppressed])
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateNotVerified, siteapi.ChannelStateNeedsConfirmation, siteapi.ChannelStateNone}, got[vantageUnconfirmed])
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateMayReceive, siteapi.ChannelStateNone, siteapi.ChannelStateMayReceive}, got[vantageAutomation])
}

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): the list keeps, per Channel,
// the Contacts in the states asked for, any of them when several.
func TestTheContactsListFiltersByEachChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	email, sms, telegram := siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram
	want := map[siteapi.ChannelStateChannel]map[siteapi.ChannelState][]string{
		email: {
			siteapi.ChannelStateMayReceive:        {vantageAutomation, vantageReachable},
			siteapi.ChannelStateNeedsConfirmation: nil,
			siteapi.ChannelStateNotVerified:       {vantageUnconfirmed},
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

// The consent filter narrows with the list's search, and a Channel without a state narrows nothing.
func TestTheContactsListConsentFilterCombines(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	searched := stateFilter(siteapi.ChannelStateChannelEmail, siteapi.ChannelStateMayReceive)
	searched.Search = siteapi.NewOptString("reach")

	searchedOnes := vantageListed(t, c, searched)
	channelAlone := vantageListed(t, c, stateFilter(siteapi.ChannelStateChannelSMS))

	assert.Equal(t, []string{vantageReachable}, searchedOnes)
	assert.Equal(t, []string{vantageAutomation, vantageBroadcasts, vantageEverything, vantageReachable, vantageSuppressed, vantageUnconfirmed}, channelAlone)
}

// Without a Channel a state on any one of them keeps a Contact: Lacuna's Contacts have a phone or a
// Telegram chat and no email address, Sal's phone suppressed and three people's chats opted out.
func TestTheContactsListFiltersByAStateOnAnyChannel(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	anywhere := func(states ...siteapi.ChannelState) []siteapi.EntityID {
		return listedIDs(t, c, fixtures.LacunaID, siteapi.SiteContactsListParams{ChannelState: states})
	}

	optedOut := anywhere(siteapi.ChannelStateOptedOut)
	blocked := anywhere(siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed)

	sal := testhelper.EID[siteapi.EntityID](fixtures.ContactLacunaSuppressedID)
	stopped := []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.ContactLacunaStoppedID),
		testhelper.EID[siteapi.EntityID](fixtures.ContactLacunaTwoBotsID),
		testhelper.EID[siteapi.EntityID](fixtures.ContactLacunaBotlessStopID),
	}
	salAndStopped := append([]siteapi.EntityID{sal}, stopped...)
	assert.Equal(t, stopped, optedOut)
	assert.Equal(t, salAndStopped, blocked, "any of several states")
}

// Without a Channel an opt-out on any of a Contact's several Channels keeps it, and one who may receive
// on every Channel is left out.
func TestTheContactsListLeavesOutWhoMayReceiveEverywhere(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)

	optedOut := vantageListed(t, c, siteapi.SiteContactsListParams{ChannelState: []siteapi.ChannelState{siteapi.ChannelStateOptedOut}})

	assert.Equal(t, []string{vantageBroadcasts, vantageEverything}, optedOut)
}

// Without a Channel, none is a Contact nothing can be sent to: not one that lacks a Channel, as three
// of Vantage's do, but Gotham's two that came with an id alone.
func TestTheContactsListFindsTheContactsWithNoDestinationAnywhere(t *testing.T) {
	env := testhelper.Setup(t)
	nowhere := siteapi.SiteContactsListParams{ChannelState: []siteapi.ChannelState{siteapi.ChannelStateNone}}

	vantage := listedIDs(t, env.SiteActor(t, fixtures.VantageOwnerVeraEmail), fixtures.VantageID, nowhere)
	gotham := listedIDs(t, env.SiteActor(t, fixtures.GothamOwnerGusEmail), fixtures.GothamID, nowhere)

	assert.Empty(t, vantage)
	assert.Equal(t, []siteapi.EntityID{
		testhelper.EID[siteapi.EntityID](fixtures.ContactGothamImportedID),
		testhelper.EID[siteapi.EntityID](fixtures.ContactGothamEventSourceID),
	}, gotham)
}

// exportRowsIn asks for a CSV export of the Workspace's Contacts the list's filter keeps, follows
// its link and reads the file. The client holds one session token (SiteWithToken), which alone
// follows the link.
func exportRowsIn(t *testing.T, c *siteapi.Client, ws int64, filter siteapi.SiteContactsListParams, in siteapi.SiteContactCsvExportInput) [][]string {
	t.Helper()
	// test writes: the filtered CSV export is the operation under test: the callers assert that the export holds the Contacts the list shows
	link, err := c.SiteContactCsvExportsCreate(t.Context(), &in, exportFilter(ws, filter))
	require.NoError(t, err)
	res, err := c.SiteContactCsvExportsDownload(t.Context(), siteapi.SiteContactCsvExportsDownloadParams{WorkspaceID: testhelper.EID[siteapi.EntityID](ws), Token: path.Base(link.URL)})
	require.NoError(t, err)
	return csvExportRows(t, res)
}

// exportFilter is the export's query of the Workspace's Contacts list filter: the same parameters.
func exportFilter(ws int64, list siteapi.SiteContactsListParams) siteapi.SiteContactCsvExportsCreateParams {
	return siteapi.SiteContactCsvExportsCreateParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](ws), Search: list.Search, Tags: list.Tags, Country: list.Country,
		Channel: list.Channel, ChannelState: list.ChannelState,
	}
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
	channels := []siteapi.ChannelStateChannel{
		siteapi.ChannelStateChannelEmail, siteapi.ChannelStateChannelSMS, siteapi.ChannelStateChannelTelegram, siteapi.ChannelStateChannelWhatsapp,
	}
	states := []siteapi.ChannelState{
		siteapi.ChannelStateNone, siteapi.ChannelStateMayReceive, siteapi.ChannelStateNeedsConfirmation, siteapi.ChannelStateNotVerified,
		siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed,
	}
	columns := map[siteapi.ChannelStateChannel]siteapi.ContactCsvColumn{
		siteapi.ChannelStateChannelEmail:    siteapi.ContactCsvColumnEmailChannel,
		siteapi.ChannelStateChannelSMS:      siteapi.ContactCsvColumnSMSChannel,
		siteapi.ChannelStateChannelTelegram: siteapi.ContactCsvColumnTelegramChannel,
		siteapi.ChannelStateChannelWhatsapp: siteapi.ContactCsvColumnWhatsappChannel,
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
	rows := exportRowsIn(t, c, fixtures.VantageID, siteapi.SiteContactsListParams{}, siteapi.SiteContactCsvExportInput{Columns: append([]siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}, lo.Values(columns)...)})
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
	blockedFile := exportedEmails(exportRowsIn(t, vera, fixtures.VantageID, blocked, siteapi.SiteContactCsvExportInput{Columns: columns}))
	vips := siteapi.SiteContactsListParams{Search: siteapi.NewOptString("@filter.test"), Tags: []string{"filter-vip"}, Country: []siteapi.CountryCode{"GB"}}
	vipsFile := exportedEmails(exportRowsIn(t, dan, fixtures.DuffID, vips, siteapi.SiteContactCsvExportInput{Columns: columns}))

	assert.Equal(t, []string{vantageBroadcasts, vantageEverything, vantageSuppressed}, blockedList)
	assert.Equal(t, blockedList, blockedFile)
	assert.Equal(t, []string{fixtures.ContactDuffVipGbEmail}, vipsFile, "the list's search, Tags and countries")
}
