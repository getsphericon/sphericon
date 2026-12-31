package site_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// day is midnight UTC of a day of January 2026, when the fixture refusals were recorded.
func day(d int) siteapi.Timestamp {
	return siteapi.Timestamp(time.Date(2026, time.January, d, 0, 0, 0, 0, time.UTC))
}

// eraseRefuser erases ContactRefuser, leaving the refusals it keeps: its opt-outs, its active
// Suppressions and its tracking refusals (ADR 0021).
func eraseRefuser(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the refusals an Erasure leaves are the input of the lookup under test
	err := testhelper.Module[*contacterasure.UseCase](env).Erase(t.Context(), env.DB.Scoped(fixtures.InitechID),
		contacterasure.Identifier{ContactID: fixtures.ContactRefuserID},
		contacterasure.Requester{Kind: contactevents.RequestedByUser, ID: fixtures.InitechOwnerOlgaID})
	require.NoError(t, err)
}

// For an erased Contact's address the lookup lists what still stands (ADR 0141): its opt-outs,
// each with its Sending source, the Automation named even when archived, and how the person
// stopped; its active Suppression and not the lifted one; and its tracking refusal.
func TestSiteContactsLookupListsTheRefusalsThatOutliveAnErasure(t *testing.T) {
	env := testhelper.Setup(t)
	eraseRefuser(t, env)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactRefuserEmail}

	holdings, err := olga.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	got := inUTC(*holdings)
	assert.Equal(t, siteapi.SiteHoldingsAddressKindEmailAddress, got.AddressKind)
	assert.False(t, got.ContactHeld)
	assert.Equal(t, []siteapi.SiteHeldOptOut{
		{
			Channel:        siteapi.ChannelStateChannelEmail,
			SendingSource:  siteapi.SendingSource{Kind: siteapi.SendingSourceKindAutomation, AutomationID: siteapi.NewOptEntityID(eid(fixtures.AutomationInitechArchivedID))},
			AutomationName: siteapi.NewNilString(fixtures.AutomationInitechArchivedName),
			TopicName:      siteapi.NilString{Null: true},
			Via:            siteapi.NewNilOptOutVia(siteapi.OptOutViaLink),
			OptedOutAt:     day(4),
		},
		{
			Channel:        siteapi.ChannelStateChannelEmail,
			SendingSource:  siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything},
			AutomationName: siteapi.NilString{Null: true},
			TopicName:      siteapi.NilString{Null: true},
			Via:            siteapi.NewNilOptOutVia(siteapi.OptOutViaOneClick),
			OptedOutAt:     day(5),
		},
	}, got.StandingOptOuts)
	assert.Equal(t, []siteapi.SiteHeldSuppression{
		{Channel: siteapi.SuppressionChannelEmail, Reason: siteapi.SuppressionReasonComplaint, SuppressedAt: day(6)},
	}, got.ActiveSuppressions)
	assert.Equal(t, []siteapi.SiteHeldTrackingRefusal{
		{Channel: siteapi.EngagementTrackingChannelEmail, Provenance: siteapi.EngagementTrackingProvenancePage},
	}, got.TrackingRefusals)
}

// refuserNumber is what a lookup of ContactRefuser's number answers, before its Erasure and after:
// the opt-out, the Suppression and the tracking refusal of the number on sms, as counts and as rows.
var refuserNumber = siteapi.SiteContactHoldings{
	AddressKind:  siteapi.SiteHoldingsAddressKindPhoneNumber,
	Unsubscribes: 1,
	Suppressions: 1,
	StandingOptOuts: []siteapi.SiteHeldOptOut{{
		Channel:        siteapi.ChannelStateChannelSMS,
		SendingSource:  siteapi.SendingSource{Kind: siteapi.SendingSourceKindEverything},
		AutomationName: siteapi.NilString{Null: true},
		TopicName:      siteapi.NilString{Null: true},
		Via:            siteapi.NewNilOptOutVia(siteapi.OptOutViaKeyword),
		OptedOutAt:     day(5),
	}},
	ActiveSuppressions: []siteapi.SiteHeldSuppression{
		{Channel: siteapi.SuppressionChannelSMS, Reason: siteapi.SuppressionReasonManual, SuppressedAt: day(6)},
	},
	TrackingRefusals: []siteapi.SiteHeldTrackingRefusal{
		{Channel: siteapi.EngagementTrackingChannelSMS, Provenance: siteapi.EngagementTrackingProvenanceManual},
	},
}

// A phone number typed in any common form is matched as the erased number's rows keep it, by its
// hash (ADR 0021), and the answer never carries the number.
func TestSiteContactsLookupMatchesAnErasedNumberByItsHash(t *testing.T) {
	env := testhelper.Setup(t)
	eraseRefuser(t, env)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SitePrivacyLookupInput{Address: " +1 (415) 555-0302 "}

	holdings, err := olga.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	got := inUTC(*holdings)
	encoded, err := got.MarshalJSON()
	require.NoError(t, err)

	assert.Equal(t, refuserNumber, *got)
	assert.NotContains(t, string(encoded), "4155550302")
}

// A number a live Contact still holds is matched as it is stored, and the lookup shows that Contact.
func TestSiteContactsLookupMatchesALiveNumberAsStored(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.InitechID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactRefuserPhone}

	holdings, err := olga.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	got := inUTC(*holdings)
	want := refuserNumber
	want.ContactHeld = true
	assert.Equal(t, want, *got)
}
