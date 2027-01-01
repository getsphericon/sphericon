package site_test

import (
	"encoding/csv"
	"fmt"
	"io"
	"path"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/seqreader"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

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
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.VantageID)}

	res, err := vera.SiteContactsList(t.Context(), params)

	require.NoError(t, err)
	got := map[string][3]siteapi.ChannelState{}
	for _, item := range res.Items {
		got[item.Email] = [3]siteapi.ChannelState{item.EmailState, item.SMSState, item.TelegramState}
	}
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateSuppressed, siteapi.ChannelStateSuppressed, siteapi.ChannelStateSuppressed}, got[vantageSuppressed])
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateNotVerified, siteapi.ChannelStateNeedsConfirmation, siteapi.ChannelStateNone}, got[vantageUnconfirmed])
	assert.Equal(t, [3]siteapi.ChannelState{siteapi.ChannelStateMayReceive, siteapi.ChannelStateNone, siteapi.ChannelStateMayReceive}, got[vantageAutomation])
}

// Vantage holds one Contact per Channel state (fixtures/contacts.yml): the list keeps the Contacts in any
// of the states asked for, on the Channel named or, without one, on any Channel.
func TestTheContactsListFiltersByChannelState(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	email := siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail)
	sms := siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelSMS)
	telegram := siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelTelegram)
	anyChannel := siteapi.OptChannelStateChannel{}
	const none, mayReceive, needsConfirmation = siteapi.ChannelStateNone, siteapi.ChannelStateMayReceive, siteapi.ChannelStateNeedsConfirmation
	const notVerified, optedOut, suppressed = siteapi.ChannelStateNotVerified, siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed
	for _, tc := range []struct {
		channel siteapi.OptChannelStateChannel
		states  []siteapi.ChannelState
		want    []string
	}{
		{email, []siteapi.ChannelState{mayReceive}, []string{vantageAutomation, vantageReachable}},
		{email, []siteapi.ChannelState{needsConfirmation}, nil},
		{email, []siteapi.ChannelState{notVerified}, []string{vantageUnconfirmed}},
		{email, []siteapi.ChannelState{optedOut}, []string{vantageBroadcasts, vantageEverything}},
		{email, []siteapi.ChannelState{suppressed}, []string{vantageSuppressed}},
		{email, []siteapi.ChannelState{none}, nil},
		{email, []siteapi.ChannelState{optedOut, suppressed}, []string{vantageBroadcasts, vantageEverything, vantageSuppressed}},
		{sms, []siteapi.ChannelState{mayReceive}, []string{vantageReachable}},
		{sms, []siteapi.ChannelState{needsConfirmation}, []string{vantageUnconfirmed}},
		{sms, []siteapi.ChannelState{optedOut}, []string{vantageEverything}},
		{sms, []siteapi.ChannelState{suppressed}, []string{vantageSuppressed}},
		{sms, []siteapi.ChannelState{none}, []string{vantageAutomation, vantageBroadcasts}},
		{telegram, []siteapi.ChannelState{mayReceive}, []string{vantageAutomation, vantageReachable}},
		{telegram, []siteapi.ChannelState{needsConfirmation}, nil},
		{telegram, []siteapi.ChannelState{optedOut}, []string{vantageBroadcasts, vantageEverything}},
		{telegram, []siteapi.ChannelState{suppressed}, []string{vantageSuppressed}},
		{telegram, []siteapi.ChannelState{none}, []string{vantageUnconfirmed}},
		// A Channel without a state narrows nothing.
		{sms, nil, []string{vantageAutomation, vantageBroadcasts, vantageEverything, vantageReachable, vantageSuppressed, vantageUnconfirmed}},
		// On any Channel: one who may receive on every Channel is left out.
		{anyChannel, []siteapi.ChannelState{optedOut}, []string{vantageBroadcasts, vantageEverything}},
		// On any Channel, none is a Contact nothing can be sent to, not one that lacks a Channel.
		{anyChannel, []siteapi.ChannelState{none}, nil},
	} {
		t.Run(fmt.Sprintf("%s %v", tc.channel.Value, tc.states), func(t *testing.T) {
			params := siteapi.SiteContactsListParams{WorkspaceID: eid(fixtures.VantageID), Channel: tc.channel, ChannelState: tc.states}

			contacts, err := vera.SiteContactsList(t.Context(), params)

			require.NoError(t, err)
			assert.ElementsMatch(t, tc.want, contactEmails(contacts))
		})
	}
}

// The consent filter narrows with the list's search.
func TestTheContactsListConsentFilterCombinesWithTheSearch(t *testing.T) {
	env := testhelper.Setup(t)
	vera := env.SiteActor(t, fixtures.VantageOwnerVeraEmail)
	params := siteapi.SiteContactsListParams{
		WorkspaceID:  eid(fixtures.VantageID),
		Search:       siteapi.NewOptString("reach"),
		Channel:      siteapi.NewOptChannelStateChannel(siteapi.ChannelStateChannelEmail),
		ChannelState: []siteapi.ChannelState{siteapi.ChannelStateMayReceive},
	}

	contacts, err := vera.SiteContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []string{vantageReachable}, contactEmails(contacts))
}

// Lacuna's Contacts have a phone or a Telegram chat and no email address, Sal's phone suppressed and
// three people's chats opted out: without a Channel a state on any one of them keeps a Contact.
func TestTheContactsListFiltersByAStateOnAnyChannel(t *testing.T) {
	env := testhelper.Setup(t)
	lena := env.SiteActor(t, fixtures.LacunaOwnerLenaEmail)
	params := siteapi.SiteContactsListParams{
		WorkspaceID:  eid(fixtures.LacunaID),
		ChannelState: []siteapi.ChannelState{siteapi.ChannelStateOptedOut, siteapi.ChannelStateSuppressed},
	}

	contacts, err := lena.SiteContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, contactEntityIDs(fixtures.ContactLacunaSuppressedID, fixtures.ContactLacunaStoppedID,
		fixtures.ContactLacunaTwoBotsID, fixtures.ContactLacunaBotlessStopID), listedContactIDs(contacts))
}

// Gotham's two Contacts that came with an id alone have no Destination on any Channel.
func TestTheContactsListFindsTheContactsWithNoDestinationAnywhere(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.GothamOwnerGusEmail)
	params := siteapi.SiteContactsListParams{
		WorkspaceID:  eid(fixtures.GothamID),
		ChannelState: []siteapi.ChannelState{siteapi.ChannelStateNone},
	}

	contacts, err := gus.SiteContactsList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, contactEntityIDs(fixtures.ContactGothamImportedID, fixtures.ContactGothamEventSourceID), listedContactIDs(contacts))
}

// The export of the filtered list holds the Contacts the list shows: the list's filters travel with it.
func TestTheFilteredListExportsTheContactsItShows(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.DuffOwnerDanEmail, nil)
	dan := env.SiteWithToken(t, session)
	params := siteapi.SiteContactCsvExportsCreateParams{
		WorkspaceID: eid(fixtures.DuffID),
		Search:      siteapi.NewOptString("@filter.test"),
		Tags:        []string{"filter-vip"},
		Country:     []siteapi.CountryCode{"GB"},
	}
	form := &siteapi.SiteContactCsvExportInput{Columns: []siteapi.ContactCsvColumn{siteapi.ContactCsvColumnEmail}}

	link, err := dan.SiteContactCsvExportsCreate(t.Context(), form, params)

	require.NoError(t, err)
	// test writes: following the link is how the Contacts the export selected are read, and it uses the link up
	file, err := testhelper.Module[*contactsexport.Module](env).Open(t.Context(), scoped.New(env.DB, fixtures.DuffID),
		contactsexport.OpenInput{Token: path.Base(link.URL), Session: session})
	require.NoError(t, err)
	body, err := io.ReadAll(seqreader.New(file.Chunks))
	require.NoError(t, err)
	rows, err := csv.NewReader(strings.NewReader(strings.TrimPrefix(string(body), "\xEF\xBB\xBF"))).ReadAll()
	require.NoError(t, err)
	assert.Equal(t, [][]string{{"email", "emailVerified"}, {fixtures.ContactDuffVipGbEmail, "false"}}, rows)
}

// The export writes each Channel's state as the list filters by it (ADR 0213), and an empty cell for none.
func TestContactCsvExportHoldsTheChannelStates(t *testing.T) {
	env := testhelper.Setup(t)
	session := env.SiteToken(t, fixtures.VantageOwnerVeraEmail, nil)
	vera := env.SiteWithToken(t, session)
	// test writes: a one-time link is bound to the session minted by this test, so no fixture can hold it
	link, err := testhelper.Module[*contactsexport.Module](env).Link(t.Context(), scoped.New(env.DB, fixtures.VantageID), contactsexport.LinkInput{
		Session: session,
		Columns: []contactsexport.Column{
			contactsexport.ColumnEmail, contactsexport.ColumnEmailChannel, contactsexport.ColumnSMSChannel,
			contactsexport.ColumnTelegramChannel, contactsexport.ColumnWhatsAppChannel,
		},
	})
	require.NoError(t, err)
	params := siteapi.SiteContactCsvExportsDownloadParams{WorkspaceID: eid(fixtures.VantageID), Token: link.Token}

	res, err := vera.SiteContactCsvExportsDownload(t.Context(), params)

	require.NoError(t, err)
	rows := csvExportRows(t, res)
	states := lo.SliceToMap([]string{
		vantageReachable, vantageSuppressed, vantageEverything, vantageBroadcasts, vantageAutomation, vantageUnconfirmed,
	}, func(email string) (string, [4]string) {
		row := byEmail(t, rows, email)
		return email, [4]string{row["email.state"], row["sms.state"], row["telegram.state"], row["whatsapp.state"]}
	})
	assert.Equal(t, map[string][4]string{
		vantageReachable:   {"may_receive", "may_receive", "may_receive", "needs_confirmation"},
		vantageSuppressed:  {"suppressed", "suppressed", "suppressed", "needs_confirmation"},
		vantageEverything:  {"opted_out", "opted_out", "opted_out", "needs_confirmation"},
		vantageBroadcasts:  {"opted_out", "", "opted_out", ""},
		vantageAutomation:  {"may_receive", "", "may_receive", ""},
		vantageUnconfirmed: {"not_verified", "needs_confirmation", "", "needs_confirmation"},
	}, states)
}
