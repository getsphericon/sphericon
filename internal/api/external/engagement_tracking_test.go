package external_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/consentstamp"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/engagementtrackingconsent"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// trackingOf is the Engagement tracking observation of an email address on /api, at the given
// time (none when zero): a grant or a refusal by the operation it is sent to.
func trackingOf(address string, at time.Time) *externalapi.RecordEngagementTrackingInput {
	in := &externalapi.RecordEngagementTrackingInput{
		Channel: externalapi.EngagementTrackingChannelEmail, Destination: address,
	}
	if !at.IsZero() {
		in.OccurredAt = externalapi.NewOptNilTimestamp(externalapi.Timestamp(at))
	}
	return in
}

// trackingRecorder is the operation that records an observation: the grant or the refusal.
type trackingRecorder func(ctx context.Context, c *externalapi.Client, in *externalapi.RecordEngagementTrackingInput) (*externalapi.RecordedEngagementTrackingConsentHeaders, error)

func grantTracking(ctx context.Context, c *externalapi.Client, in *externalapi.RecordEngagementTrackingInput) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	// test writes: the grant is the operation the callers of this file check
	return c.EngagementTrackingGrantsCreate(ctx, in, externalapi.EngagementTrackingGrantsCreateParams{})
}

func refuseTracking(ctx context.Context, c *externalapi.Client, in *externalapi.RecordEngagementTrackingInput) (*externalapi.RecordedEngagementTrackingConsentHeaders, error) {
	// test writes: the refusal is the operation the callers of this file check
	return c.EngagementTrackingRefusalsCreate(ctx, in, externalapi.EngagementTrackingRefusalsCreateParams{})
}

// storedTracking are the stored Engagement tracking consents of the Destination in the Workspace,
// as "channel state provenance".
func storedTracking(t *testing.T, env *testhelper.TestEnv, workspaceID int64, destination string) []string {
	t.Helper()
	rows, err := scoped.New(env.DB, workspaceID).EngagementTrackingConsent().Query().
		Where(engagementtrackingconsent.DestinationEQ(destination)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(rows, func(r *ent.EngagementTrackingConsent, _ int) string {
		return fmt.Sprintf("%s %s %s", r.Channel, r.State, r.Provenance)
	})
}

// eventsOf are the stored Events of the action that name the address in the Workspace.
func eventsOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64, address string, actions ...string) []*ent.Event {
	t.Helper()
	return lo.Filter(env.StoredEvents(t, actions...), func(e *ent.Event, _ int) bool {
		return e.WorkspaceID == workspaceID && string(lo.FromPtr(e.Email)) == address
	})
}

// observations are the superseded observations the Events record, as "observation occurred".
func observations(events []*ent.Event) []string {
	return lo.Map(events, func(e *ent.Event, _ int) string {
		return fmt.Sprintf("%s %s", e.Properties["observation"], e.OccurredAt.UTC().Format(time.RFC3339))
	})
}

var trackingAt = time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)

// A refusal recorded through /api is the Contact's consent, imported, and its Event is in
// the Contact's history (ADR 0120).
func TestARefusalOfTrackingRecordedThroughTheAPIIsTheContactsConsent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	recorded, err := c.EngagementTrackingRefusalsCreate(t.Context(), trackingOf(fixtures.ContactAliceEmail, time.Time{}), externalapi.EngagementTrackingRefusalsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, recorded.Response.Outcome)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, recorded.Response.Consent.State)
	stored := storedTracking(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"email denied imported"}, stored)
	denied := eventsOf(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.EmailEngagementTrackingDenied)
	contacts := lo.Map(denied, func(e *ent.Event, _ int) int64 { return lo.FromPtr(e.ContactID) })
	assert.Equal(t, []int64{fixtures.ContactAliceID}, contacts)
}

// trackingReadings are the Engagement tracking consents read, as "destination state provenance
// effective", with "null" for no provenance.
func trackingReadings(consents []externalapi.EngagementTrackingConsent) []string {
	return lo.Map(consents, func(c externalapi.EngagementTrackingConsent, _ int) string {
		provenance := lo.Ternary(c.Provenance.Null, "null", string(c.Provenance.Value))
		return fmt.Sprintf("%s %s %s %s", c.Destination, c.State, provenance, c.Effective)
	})
}

// A Destination with nothing recorded reads as the default, which tracks until the Workspace
// changes it.
func TestADestinationWithNoConsentReadsAsTheDefault(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsRead)

	read := consentOf(t, c, fixtures.ContactAliceID)

	tracking := channelOf(t, read, externalapi.ChannelStateChannelEmail).EngagementTracking
	readings := trackingReadings(tracking)
	assert.Equal(t, []string{fixtures.ContactAliceEmail + " default null track"}, readings)
}

// A refused address is not tracked.
func TestARefusedDestinationReadsAsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsRead)

	read, err := c.ContactConsentsGet(t.Context(), externalapi.ContactConsentsGetParams{ContactID: entityIDString(fixtures.ContactOptlineTrackingDeniedID)})

	require.NoError(t, err)
	tracking := channelOf(t, read, externalapi.ChannelStateChannelEmail).EngagementTracking
	readings := trackingReadings(tracking)
	assert.Equal(t, []string{fixtures.ContactOptlineTrackingDeniedEmail + " denied imported dont_track"}, readings)
}

// Only the person lifts a refusal (ADR 0121): a grant over a standing denied is a conflict, also a
// grant of the same moment as the refusal.
func TestAGrantOverARefusalIsAConflict(t *testing.T) {
	for name, at := range map[string]time.Time{"later": trackingAt.Add(time.Hour), "of the same moment": trackingAt} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsWrite)

			_, err := c.EngagementTrackingGrantsCreate(t.Context(), trackingOf(fixtures.ContactOptlineTrackingDeniedEmail, at), externalapi.EngagementTrackingGrantsCreateParams{})

			refused := testhelper.ExternalRefusal(t, err, http.StatusConflict)
			assert.Contains(t, refused.Detail.Value, "only the person can lift a refusal")
			stored := storedTracking(t, env, fixtures.OptlineID, fixtures.ContactOptlineTrackingDeniedEmail)
			assert.Equal(t, []string{"email denied imported"}, stored)
		})
	}
}

// A refusal over a grant applies, and of a grant and a refusal of the same moment the refusal stands.
func TestARefusalOverAGrantApplies(t *testing.T) {
	for name, at := range map[string]time.Time{"later": trackingAt.Add(time.Hour), "of the same moment": trackingAt} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsWrite)

			recorded, err := c.EngagementTrackingRefusalsCreate(t.Context(), trackingOf(fixtures.ContactOptlineTrackingGrantedEmail, at), externalapi.EngagementTrackingRefusalsCreateParams{})

			require.NoError(t, err)
			assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, recorded.Response.Outcome)
			stored := storedTracking(t, env, fixtures.OptlineID, fixtures.ContactOptlineTrackingGrantedEmail)
			assert.Equal(t, []string{"email denied imported"}, stored)
		})
	}
}

// An observation older than the one that set the consent changes nothing, whether it disagrees or
// agrees, and joins the Contact's history as superseded (ADR 0154).
func TestAnObservationOlderThanTheStandingOneOnlyJoinsTheHistory(t *testing.T) {
	for name, tc := range map[string]struct {
		record      trackingRecorder
		observation string
	}{
		"a refusal": {refuseTracking, "tracking_denied"},
		"a grant":   {grantTracking, "tracking_granted"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsWrite)
			const address = fixtures.ContactOptlineTrackingGrantedEmail

			late, err := tc.record(t.Context(), c, trackingOf(address, trackingAt.Add(-time.Hour)))

			require.NoError(t, err)
			assert.Equal(t, externalapi.EngagementTrackingOutcomeSuperseded, late.Response.Outcome)
			assert.Equal(t, externalapi.EngagementTrackingReadingGranted, late.Response.Consent.State)
			stored := storedTracking(t, env, fixtures.OptlineID, address)
			assert.Equal(t, []string{"email granted imported"}, stored)
			history := eventsOf(t, env, fixtures.OptlineID, address, systemevent.ContactConsentSuperseded)
			superseded := observations(history)
			assert.Equal(t, []string{tc.observation + " 2026-03-10T11:00:00Z"}, superseded)
			recorded := eventsOf(t, env, fixtures.OptlineID, address, systemevent.EmailEngagementTrackingDenied, systemevent.EmailEngagementTrackingGranted)
			assert.Empty(t, recorded)
		})
	}
}

// A replayed observation, the same state of the same moment, changes nothing and records nothing:
// a sync that sends the consent on every run fills no history.
func TestARepeatedObservationRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const address = fixtures.ContactOptlineTrackingGrantedEmail

	again, err := c.EngagementTrackingGrantsCreate(t.Context(), trackingOf(address, trackingAt), externalapi.EngagementTrackingGrantsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.EngagementTrackingOutcomeApplied, again.Response.Outcome)
	history := eventsOf(t, env, fixtures.OptlineID, address, systemevent.ContactConsentSuperseded, systemevent.EmailEngagementTrackingGranted)
	assert.Empty(t, history)
}

// The Optline journal already holds the observation of an hour before the consent standing: sent
// again, it joins the history no second time.
func TestAReplayedOlderObservationJoinsTheHistoryOnce(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	const address = fixtures.ContactOptlineTrackingReplayedEmail

	replayed, err := c.EngagementTrackingGrantsCreate(t.Context(), trackingOf(address, trackingAt.Add(-time.Hour)), externalapi.EngagementTrackingGrantsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.EngagementTrackingOutcomeSuperseded, replayed.Response.Outcome)
	history := eventsOf(t, env, fixtures.OptlineID, address, systemevent.ContactConsentSuperseded)
	observedAt := lo.Map(history, func(e *ent.Event, _ int) time.Time { return e.OccurredAt.UTC() })
	assert.Equal(t, []time.Time{trackingAt.Add(-time.Hour)}, observedAt)
}

// The consent is refused for a Destination that is none of its Channel's (a number without its
// country code), for a time to come, and without contacts:write.
func TestAnObservationIsRefused(t *testing.T) {
	onSMS := trackingOf("4155550810", time.Time{})
	onSMS.Channel = externalapi.EngagementTrackingChannelSMS
	for name, tc := range map[string]struct {
		scope  apitokens.Scope
		record trackingRecorder
		form   *externalapi.RecordEngagementTrackingInput
		status int
	}{
		"a number without its country code": {apitokens.ScopeContactsWrite, refuseTracking, onSMS, http.StatusBadRequest},
		"a grant in the future":             {apitokens.ScopeContactsWrite, grantTracking, trackingOf(fixtures.ContactAliceEmail, time.Now().Add(24*time.Hour)), http.StatusBadRequest},
		"without contacts:write":            {apitokens.ScopeContactsRead, refuseTracking, trackingOf(fixtures.ContactAliceEmail, time.Time{}), http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, tc.scope)

			_, err := tc.record(t.Context(), c, tc.form)

			testhelper.ExternalRefusal(t, err, tc.status)
			stored := storedTracking(t, env, fixtures.AcmeID, tc.form.Destination)
			assert.Empty(t, stored)
			published := env.QueuedMessages(t,
				systemevent.EmailEngagementTrackingGranted, systemevent.EmailEngagementTrackingDenied,
				systemevent.SmsEngagementTrackingGranted, systemevent.SmsEngagementTrackingDenied)
			assert.Empty(t, published)
		})
	}
}

// A contact upsert item may carry the consent of its email address; one that carries it without
// an email fails alone.
func TestABatchUpsertRecordsTheTrackingConsentOfItsItems(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	refusal := externalapi.NewOptContactEngagementTrackingInput(externalapi.ContactEngagementTrackingInput{
		Email: externalapi.NewOptEngagementTrackingObservationInput(externalapi.EngagementTrackingObservationInput{State: externalapi.EngagementTrackingStateDenied}),
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress("tracking-no@example.com"), EngagementTracking: refusal},
		{Phone: externalapi.NewOptNilString("+14155550832"), EngagementTracking: refusal},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	statuses := lo.Map(out.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.ContactBatchStatus { return r.Status })
	assert.Equal(t, []externalapi.ContactBatchStatus{externalapi.ContactBatchStatusCreated, externalapi.ContactBatchStatusFailed}, statuses)
	assert.Equal(t, "the contact has no email", out.Results[1].Error.Value.Detail.Or(""))
	created, err := scoped.New(env.DB, fixtures.AcmeID).Contact().Query().Where(contact.EmailEQ("tracking-no@example.com")).OnlyID(t.Context())
	require.NoError(t, err)
	assert.Equal(t, testhelper.Key(out.Results[0].ContactID.Value), created, "the item answers the Contact it created")
	stored := storedTracking(t, env, fixtures.AcmeID, "tracking-no@example.com")
	assert.Equal(t, []string{"email denied imported"}, stored)
}

// Erasure keeps a refusal, so an address imported again is still not tracked, and drops a grant,
// so it follows the default again (ADR 0120, as an Unsubscribe and a Confirmation).
func TestErasureKeepsARefusalOfTrackingAndDropsAGrant(t *testing.T) {
	for name, tc := range map[string]struct {
		contact int64
		address string
		kept    []string
	}{
		"a refusal": {fixtures.ContactOptlineTrackingDeniedID, fixtures.ContactOptlineTrackingDeniedEmail, []string{"email denied imported"}},
		"a grant":   {fixtures.ContactOptlineTrackingGrantedID, fixtures.ContactOptlineTrackingGrantedEmail, []string{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsErase)

			err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(tc.contact)})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t)
			left, err := env.Unscoped.Contact.Query().Where(contact.ID(tc.contact)).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, left, "the Contact is gone")
			stored := storedTracking(t, env, fixtures.OptlineID, tc.address)
			assert.Equal(t, tc.kept, stored)
		})
	}
}

// Erasure drops the time of an erased grant, even where the address's opt-out keeps its stamp:
// nothing of the grant stands, so a refusal made again that occurred before it is not superseded by it.
func TestErasureDropsTheTimeOfAnErasedGrant(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsErase)

	err := c.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: entityIDString(fixtures.ContactOptlineTrackingGrantedID)})

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t)
	stamps, err := scoped.New(env.DB, fixtures.OptlineID).ConsentStamp().Query().
		Where(consentstamp.DestinationEQ(fixtures.ContactOptlineTrackingGrantedEmail)).All(t.Context())
	require.NoError(t, err)
	kept := lo.Map(stamps, func(c *ent.ConsentStamp, _ int) string {
		return fmt.Sprintf("opt-out %t, tracking %t", c.OptOutOccurredAt != nil, c.EngagementTrackingOccurredAt != nil)
	})
	assert.Equal(t, []string{"opt-out true, tracking false"}, kept, "the opt-out keeps the stamp")
}

// The consent of an address recorded before any Contact held it is the Contact's once one does:
// its Erasure leaves no Event naming the address.
func TestErasureReachesTheTrackingEventsOfAnAddressRecordedBeforeItsContact(t *testing.T) {
	for name, address := range map[string]string{"a refusal": fixtures.ContactOptlineTrackingEarlyDeniedEmail, "a grant": fixtures.ContactOptlineTrackingEarlyGrantedEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := optline(t, env, apitokens.ScopeContactsErase)
			actions := []string{systemevent.EmailEngagementTrackingDenied, systemevent.EmailEngagementTrackingGranted}
			before := eventsOf(t, env, fixtures.OptlineID, address, actions...)

			err := c.PrivacyErasuresCreate(t.Context(), &externalapi.PrivacyErasureInput{Address: address}, externalapi.PrivacyErasuresCreateParams{})

			require.NoError(t, err)
			env.PerformEnqueuedJobs(t)
			named := lo.Map(before, func(e *ent.Event, _ int) string { return string(lo.FromPtr(e.Email)) })
			assert.Equal(t, []string{address}, named)
			after := eventsOf(t, env, fixtures.OptlineID, address, actions...)
			assert.Empty(t, after)
		})
	}
}

// A refusal dated after now (a client clock ahead of ours) is not bounced: it applies as of now.
func TestARefusalDatedInTheFutureAppliesAsOfNow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeContactsWrite)

	recorded, err := c.EngagementTrackingRefusalsCreate(t.Context(), trackingOf(fixtures.ContactAliceEmail, time.Now().Add(time.Hour)), externalapi.EngagementTrackingRefusalsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.EngagementTrackingReadingDenied, recorded.Response.Consent.State)
	denied := eventsOf(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail, systemevent.EmailEngagementTrackingDenied)
	future := lo.Map(denied, func(e *ent.Event, _ int) bool { return e.OccurredAt.After(time.Now()) })
	assert.Equal(t, []bool{false}, future, "dated now, not in the future")
	stored := storedTracking(t, env, fixtures.AcmeID, fixtures.ContactAliceEmail)
	assert.Equal(t, []string{"email denied imported"}, stored)
	stamp, err := scoped.New(env.DB, fixtures.AcmeID).ConsentStamp().Query().Where(consentstamp.DestinationEQ(fixtures.ContactAliceEmail)).Only(t.Context())
	require.NoError(t, err)
	stampedAhead := lo.FromPtr(stamp.EngagementTrackingOccurredAt).After(time.Now())
	assert.False(t, stampedAhead)
}

// A batch item that grants over a standing refusal fails alone, with the refusal's words.
func TestABatchItemGrantingOverARefusalFails(t *testing.T) {
	env := testhelper.Setup(t)
	c := optline(t, env, apitokens.ScopeContactsWrite)
	grant := externalapi.NewOptContactEngagementTrackingInput(externalapi.ContactEngagementTrackingInput{
		Email: externalapi.NewOptEngagementTrackingObservationInput(externalapi.EngagementTrackingObservationInput{State: externalapi.EngagementTrackingStateGranted}),
	})

	out, err := c.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{
		{Email: externalapi.NewOptNilEmailAddress(fixtures.ContactOptlineTrackingDeniedEmail), EngagementTracking: grant},
	}}, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	assert.Equal(t, externalapi.ContactBatchStatusFailed, out.Results[0].Status)
	assert.Contains(t, out.Results[0].Error.Value.Detail.Or(""), "only the person can lift a refusal")
	stored := storedTracking(t, env, fixtures.OptlineID, fixtures.ContactOptlineTrackingDeniedEmail)
	assert.Equal(t, []string{"email denied imported"}, stored)
}
