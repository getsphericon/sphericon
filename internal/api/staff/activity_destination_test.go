package staff_test

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var activityModes = []struct {
	name  string
	build func(*testing.T, ...testhelper.Option) *harness
}{
	{"self-hosted", newHarness},
	{"saas", func(t *testing.T, opts ...testhelper.Option) *harness {
		t.Helper()
		return newLicensedHarness(t, append(opts, testhelper.WithMode(config.ModeSaaS))...)
	}},
}

const domainVerifiedAction = "instance_activity.sending_domain_verified"

const activityAuditAction = "instance.activity_destination_change"

// activityWorkspace is the Workspace the Instance activity goes to, nil for none.
func (h *harness) activityWorkspace(t *testing.T) *int64 {
	t.Helper()
	return h.instanceState(t).ActivityWorkspaceID
}

// activityChange is the audit entry of a change of the destination by the member (0: the Instance).
func activityChange(by int64, values map[string]any) staffAudit {
	return staffAudit{By: by, Diff: map[string]any{instancestate.FieldActivityWorkspaceID: values}}
}

func destinationInput(workspaceID int64) *staffapi.StaffActivityDestinationInput {
	return &staffapi.StaffActivityDestinationInput{WorkspaceID: testhelper.EID[staffapi.EntityID](workspaceID)}
}

func TestTheStaffActivityDestinationIsRead(t *testing.T) {
	tests := map[string]struct {
		opts []testhelper.Option
		want staffapi.OptStaffActivityWorkspace
	}{
		"selected": {want: staffapi.NewOptStaffActivityWorkspace(staffapi.StaffActivityWorkspace{
			ID: testhelper.EID[staffapi.EntityID](fixtures.ActivityDestinationID), Name: fixtures.ActivityDestinationName,
		})},
		"none": {opts: []testhelper.Option{testhelper.WithActivityDestination(0)}},
	}
	for _, mode := range activityModes {
		for name, tc := range tests {
			t.Run(mode.name+" "+name, func(t *testing.T) {
				h := mode.build(t, tc.opts...)
				staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

				destination, err := staff.StaffInstanceGetActivityDestination(t.Context())

				require.NoError(t, err)
				assert.Equal(t, tc.want, destination.Workspace)
			})
		}
	}
}

func TestTheActivityDestinationPickerFindsAWorkspace(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffActivityDestinationEmail)
	params := staffapi.StaffInstanceListActivityWorkspacesParams{Search: staffapi.NewOptString(fixtures.InitechName)}

	options, err := staff.StaffInstanceListActivityWorkspaces(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []staffapi.StaffActivityWorkspace{{ID: testhelper.EID[staffapi.EntityID](fixtures.InitechID), Name: fixtures.InitechName}}, options.Items)
}

// The destination grant opens nothing else of the Instance.
func TestTheActivityDestinationGrantGrantsNoSettingsOrAudit(t *testing.T) {
	calls := map[string]func(t *testing.T, c *staffapi.Client) error{
		"the state": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetState(t.Context()))
		},
		"the telemetry switch": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffInstanceSetTelemetry(t.Context(), &staffapi.StaffInstanceTelemetryInput{Enabled: false})
		},
		"the audit log": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{}))
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

			err := call(t, staff)

			requireProblem(t, err, http.StatusForbidden)
			state := h.instanceState(t)
			assert.True(t, state.TelemetryEnabled)
		})
	}
}

func TestStaffSelectAnActivityDestination(t *testing.T) {
	tests := map[string]struct {
		opts []testhelper.Option
		diff map[string]any
	}{
		"changes the selection": {diff: events.Change(float64(fixtures.ActivityDestinationID), float64(fixtures.InitechID))},
		"selects the first":     {opts: []testhelper.Option{testhelper.WithActivityDestination(0)}, diff: events.Became(float64(fixtures.InitechID))},
	}
	for _, mode := range activityModes {
		for name, tc := range tests {
			t.Run(mode.name+" "+name, func(t *testing.T) {
				h := mode.build(t, tc.opts...)
				staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

				err := staff.StaffInstanceSetActivityDestination(t.Context(), destinationInput(fixtures.InitechID))

				require.NoError(t, err)
				workspace := h.activityWorkspace(t)
				assert.Equal(t, new(int64(fixtures.InitechID)), workspace)
				recorded := h.auditLog(t, activityAuditAction)
				want := activityChange(fixtures.StaffActivityDestinationID, tc.diff)
				assert.Equal(t, []staffAudit{want}, recorded)
			})
		}
	}
}

func TestSelectingTheSameActivityDestinationRecordsNothing(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

	err := staff.StaffInstanceSetActivityDestination(t.Context(), destinationInput(fixtures.ActivityDestinationID))

	require.NoError(t, err)
	workspace := h.activityWorkspace(t)
	assert.Equal(t, new(int64(fixtures.ActivityDestinationID)), workspace)
	recorded := h.auditLog(t, activityAuditAction)
	assert.Empty(t, recorded)
}

func TestStaffClearTheActivityDestination(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

			err := staff.StaffInstanceClearActivityDestination(t.Context())

			require.NoError(t, err)
			workspace := h.activityWorkspace(t)
			assert.Nil(t, workspace)
			recorded := h.auditLog(t, activityAuditAction)
			want := activityChange(fixtures.StaffActivityDestinationID, map[string]any{events.DiffFrom: float64(fixtures.ActivityDestinationID)})
			assert.Equal(t, []staffAudit{want}, recorded)
		})
	}
}

func TestClearingNoActivityDestinationRecordsNothing(t *testing.T) {
	h := newHarness(t, testhelper.WithActivityDestination(0))
	staff := h.actor(t, fixtures.StaffActivityDestinationEmail)

	err := staff.StaffInstanceClearActivityDestination(t.Context())

	require.NoError(t, err)
	recorded := h.auditLog(t, activityAuditAction)
	assert.Empty(t, recorded)
}

// activityChangeOf is a change of the destination, and the Workspace selected once it is made.
type activityChangeOf struct {
	send     func(t *testing.T, c *staffapi.Client) error
	selected *int64
}

func activityChanges() map[string]activityChangeOf {
	return map[string]activityChangeOf{
		"set": {selected: new(int64(fixtures.InitechID)), send: func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the change of the destination is the operation under test
			return c.StaffInstanceSetActivityDestination(t.Context(), destinationInput(fixtures.InitechID))
		}},
		"clear": {send: func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			// test writes: the change of the destination is the operation under test
			return c.StaffInstanceClearActivityDestination(t.Context())
		}},
	}
}

// assertActivityUntouched checks a refused change left the fixture selection and recorded nothing.
func (h *harness) assertActivityUntouched(t *testing.T) {
	t.Helper()
	workspace := h.activityWorkspace(t)
	assert.Equal(t, new(int64(fixtures.ActivityDestinationID)), workspace)
	recorded := h.auditLog(t, activityAuditAction)
	assert.Empty(t, recorded)
}

func TestAChangeOfTheActivityDestinationNeedsAConfirmationOfTheLastFiveMinutes(t *testing.T) {
	for _, mode := range activityModes {
		for name, change := range activityChanges() {
			t.Run(mode.name+" "+name, func(t *testing.T) {
				h := mode.build(t)
				h.clock.Set(h.clock.Now().Truncate(time.Second))
				staff := h.actor(t, fixtures.StaffActivityDestinationEmail)
				h.clock.Advance(5 * time.Minute)

				err := change.send(t, staff)

				requireReconfirmation(t, err)
				h.assertActivityUntouched(t)
			})
		}
	}
}

func TestASessionChangesTheActivityDestinationWithinItsWindow(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	staff := h.actor(t, fixtures.StaffActivityDestinationEmail)
	h.clock.Advance(5*time.Minute - time.Second)

	err := staff.StaffInstanceSetActivityDestination(t.Context(), destinationInput(fixtures.InitechID))

	require.NoError(t, err)
	workspace := h.activityWorkspace(t)
	assert.Equal(t, new(int64(fixtures.InitechID)), workspace)
}

func TestAReconfirmedSessionChangesTheActivityDestination(t *testing.T) {
	for _, mode := range activityModes {
		for name, change := range activityChanges() {
			t.Run(mode.name+" "+name, func(t *testing.T) {
				h := mode.build(t)
				cookie := h.signedIn(t, fixtures.StaffActivityDestinationEmail)
				h.clock.Advance(5 * time.Minute)
				fresh := h.reconfirmed(t, cookie, fixtures.StaffActivityDestinationTotpSecret)

				err := change.send(t, fresh)

				require.NoError(t, err)
				workspace := h.activityWorkspace(t)
				assert.Equal(t, change.selected, workspace)
			})
		}
	}
}

// Only a change asks for the confirmation.
func TestAStaleSessionStillReadsTheActivityDestination(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffActivityDestinationEmail)
	h.clock.Advance(5 * time.Minute)

	destination, err := staff.StaffInstanceGetActivityDestination(t.Context())

	require.NoError(t, err)
	assert.Equal(t, testhelper.EID[staffapi.EntityID](fixtures.ActivityDestinationID), destination.Workspace.Value.ID)
}

// The reconfirmation refreshes the calling session alone.
func TestAnotherSessionsReconfirmationDoesNotOpenTheActivityDestination(t *testing.T) {
	h := newHarness(t)
	first := h.signedIn(t, fixtures.StaffActivityDestinationEmail)
	h.clock.Advance(time.Minute)
	second := h.actor(t, fixtures.StaffActivityDestinationEmail)
	h.clock.Advance(5 * time.Minute)
	h.reconfirmed(t, first, fixtures.StaffActivityDestinationTotpSecret)

	err := second.StaffInstanceClearActivityDestination(t.Context())

	requireReconfirmation(t, err)
	h.assertActivityUntouched(t)
}

func TestInstanceSettingsAndWorkspaceOversightDoNotGrantActivityDestinationAccess(t *testing.T) {
	actors := map[string]string{
		"Instance settings":   fixtures.StaffInstanceSettingsEmail,
		"Workspace oversight": fixtures.StaffWorkspaceOversightEmail,
	}
	calls := lo.MapValues(activityChanges(), func(change activityChangeOf, _ string) func(*testing.T, *staffapi.Client) error {
		return change.send
	})
	calls["read"] = func(t *testing.T, c *staffapi.Client) error {
		t.Helper()
		return testhelper.ErrOf(c.StaffInstanceGetActivityDestination(t.Context()))
	}
	calls["search"] = func(t *testing.T, c *staffapi.Client) error {
		t.Helper()
		return testhelper.ErrOf(c.StaffInstanceListActivityWorkspaces(t.Context(), staffapi.StaffInstanceListActivityWorkspacesParams{}))
	}
	for actor, email := range actors {
		for name, call := range calls {
			t.Run(actor+" "+name, func(t *testing.T) {
				h := newHarness(t)
				staff := h.actor(t, email)

				err := call(t, staff)

				p := requireProblem(t, err, http.StatusForbidden)
				assert.Equal(t, staffapi.ProblemCodePermissionRequired, p.Code)
				h.assertActivityUntouched(t)
			})
		}
	}
}

func TestStaffActivityDestinationRequiresLiveWorkspace(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	err := staff.StaffInstanceSetActivityDestination(t.Context(), destinationInput(fixtures.BluthID))

	requireProblem(t, err, http.StatusNotFound)
	h.assertActivityUntouched(t)
}

func TestActivityDestinationRequiresStaff(t *testing.T) {
	calls := lo.MapValues(activityChanges(), func(change activityChangeOf, _ string) func(*testing.T, *staffapi.Client) error {
		return change.send
	})
	calls["read"] = func(t *testing.T, c *staffapi.Client) error {
		t.Helper()
		return testhelper.ErrOf(c.StaffInstanceGetActivityDestination(t.Context()))
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			anonymous := h.env.StaffAnonymous(t)

			err := call(t, anonymous)

			requireProblem(t, err, http.StatusUnauthorized)
			h.assertActivityUntouched(t)
		})
	}
}

// deleteWorkspace deletes the Workspace as its owner does.
func deleteWorkspace(ctx context.Context, owner *siteapi.Client, id int64) error {
	// test writes: the deletion is the operation under test, what it does to the destination
	_, err := owner.SiteWorkspacesDelete(ctx, siteapi.SiteWorkspacesDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](id)})
	return err
}

// The Instance makes the clearing, no Staff member does.
func TestDeletingTheSelectedActivityWorkspaceStopsCollection(t *testing.T) {
	h := newHarness(t)
	owner := h.env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)

	err := deleteWorkspace(t.Context(), owner, fixtures.ActivityDestinationID)

	require.NoError(t, err)
	workspace := h.activityWorkspace(t)
	assert.Nil(t, workspace)
	recorded := h.auditLog(t, activityAuditAction)
	want := activityChange(0, map[string]any{events.DiffFrom: float64(fixtures.ActivityDestinationID)})
	assert.Equal(t, []staffAudit{want}, recorded)
}

func TestDeletingAWorkspaceThatIsNotSelectedLeavesTheSelectionAndTheAuditLog(t *testing.T) {
	h := newHarness(t)
	owner := h.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	err := deleteWorkspace(t.Context(), owner, fixtures.InitechID)

	require.NoError(t, err)
	h.assertActivityUntouched(t)
}

const verificationRecord = "sphericon._domainkey.news.acme.com."

// verifiable is a harness whose DNS answers zone, with the key of Acme's unverified Sending domain
// published in it.
func verifiable(t *testing.T, build func(*testing.T, ...testhelper.Option) *harness, opts ...testhelper.Option) (*harness, *dnstest.Zone, string) {
	t.Helper()
	zone := dnstest.NewZone(t)
	h := build(t, append(opts, testhelper.WithTXTLookup(zone.LookupTXT))...)
	dom, err := scoped.New(h.env.DB, fixtures.AcmeID).SendingDomain().Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	zone.PublishTXT(t, verificationRecord, dom.DkimPublicKey)
	return h, zone, dom.DkimPublicKey
}

// verify runs the background verification of that Sending domain and the consumer of the activity it
// published.
func (h *harness) verify(t *testing.T) {
	t.Helper()
	job := jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.AcmeID, SendingDomainID: fixtures.SendingDomainUnverifiedID}
	h.env.EnqueueJob(t, job)
	h.env.PerformEnqueuedJobs(t, job)
	h.env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
}

// activityRecordedIn is the Workspace of each recorded verification, oldest first.
func (h *harness) activityRecordedIn(t *testing.T) []int64 {
	t.Helper()
	verified := h.env.StoredEvents(t, domainVerifiedAction)
	return lo.Map(verified, func(e *ent.Event, _ int) int64 { return e.WorkspaceID })
}

func TestBackgroundSendingDomainVerificationRecordsOneEventInTheSelectedWorkspace(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h, _, _ := verifiable(t, mode.build)
			h.clock.Set(h.clock.Now().Truncate(time.Second))
			h.verify(t)
			h.verify(t) // Repeating a successful job does not create another Event.
			reader := h.env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)

			entries := h.env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, domainVerifiedAction)

			assertDomainActivity(t, entries, h.clock.Now())
		})
	}
}

func TestASendingDomainVerifiedAgainIsRecordedAgain(t *testing.T) {
	h, zone, key := verifiable(t, newHarness)
	h.verify(t)
	first := h.activityFacts(t)
	zone.WithdrawTXT(verificationRecord)
	h.verify(t)
	zone.PublishTXT(t, verificationRecord, key)

	h.verify(t)

	recorded := h.activityFacts(t)
	workspaces := lo.Map(recorded, func(f activityFact, _ int) int64 { return f.WorkspaceID })
	require.Equal(t, []int64{fixtures.ActivityDestinationID, fixtures.ActivityDestinationID}, workspaces)
	assert.Equal(t, first, recorded[:1], "the first Event is left as it was")
	assert.NotEqual(t, recorded[0].ID, recorded[1].ID)
	assert.Equal(t, map[string]any{
		"sendingDomainId":      strconv.Itoa(fixtures.SendingDomainUnverifiedID),
		"sourceWorkspaceId":    strconv.Itoa(fixtures.AcmeID),
		"sourceOrganizationId": strconv.Itoa(fixtures.AcmeOrganizationID),
	}, recorded[1].Properties)
}

// activityFact is what a recorded verification holds.
type activityFact struct {
	ID          int64
	WorkspaceID int64
	OccurredAt  time.Time
	Properties  map[string]any
}

// activityFacts is each recorded verification, oldest first.
func (h *harness) activityFacts(t *testing.T) []activityFact {
	t.Helper()
	verified := h.env.StoredEvents(t, domainVerifiedAction)
	return lo.Map(verified, func(e *ent.Event, _ int) activityFact {
		return activityFact{ID: e.ID, WorkspaceID: e.WorkspaceID, OccurredAt: e.OccurredAt, Properties: e.Properties}
	})
}

// An Event already recorded stays where it is.
func TestChangingTheActivityDestinationDoesNotMoveARecordedEvent(t *testing.T) {
	h, _, _ := verifiable(t, newHarness)
	h.verify(t)
	first := h.activityFacts(t)
	session := h.session(t, h.signedIn(t, fixtures.StaffActivityDestinationEmail))
	globex := int64(fixtures.GlobexID)
	// test writes: the change of destination after the Event is part of the rule under test
	require.NoError(t, testhelper.Module[*instancestates.Activity](h.env).SetActivityDestination(t.Context(), session, &globex))

	h.verify(t)

	recorded := h.activityFacts(t)
	assert.Equal(t, first, recorded)
}

func TestSendingDomainVerificationIsRecordedInTheWorkspaceSelectedThen(t *testing.T) {
	tests := map[string]struct {
		selected int64
		recorded []int64
	}{
		"another Workspace": {selected: fixtures.GlobexID, recorded: []int64{fixtures.GlobexID}},
		"none":              {selected: 0, recorded: []int64{}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h, _, _ := verifiable(t, newHarness, testhelper.WithActivityDestination(tc.selected))

			h.verify(t)

			recorded := h.activityRecordedIn(t)
			assert.Equal(t, tc.recorded, recorded)
		})
	}
}

// The Staff grant opens no Workspace: the member's own User reads nothing of the destination.
func TestTheActivityDestinationGrantOpensNoWorkspace(t *testing.T) {
	h := newHarness(t)
	source := h.env.SiteActor(t, fixtures.StaffActivityDestinationEmail)
	params := siteapi.SiteEventsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID)}

	_, err := source.SiteEventsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func assertDomainActivity(t *testing.T, entries []siteapi.SiteEventResource, at time.Time) {
	t.Helper()
	type fact struct {
		OccurredAt time.Time
		SubjectID  string
		ContactID  siteapi.NilEntityID
		Email      siteapi.NilString
	}
	actual := make([]fact, 0, len(entries))
	for i := range entries {
		event := &entries[i]
		actual = append(actual, fact{
			OccurredAt: time.Time(event.OccurredAt).UTC(),
			SubjectID:  event.SubjectID,
			ContactID:  event.ContactID,
			Email:      event.Email,
		})
	}
	require.Equal(t, []fact{{
		OccurredAt: at.UTC(),
		ContactID:  siteapi.NilEntityID{Null: true},
		Email:      siteapi.NilString{Null: true},
	}}, actual)
	properties := lo.MapValues(entries[0].Properties.Value, func(raw jx.Raw, _ string) string { return testhelper.JSONValue[string](t, raw) })
	assert.Equal(t, map[string]string{"sendingDomainId": "2", "sourceWorkspaceId": "1", "sourceOrganizationId": "1"}, properties)
}

type rollbackDomainVerification struct{}

func (rollbackDomainVerification) Run(context.Context) error {
	return errors.New("reject the transaction after verification")
}

func rollbackDomainVerificationHook(next ent.Mutator) ent.Mutator {
	return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
		if domain, ok := m.(*ent.SendingDomainMutation); ok {
			if _, verified := domain.VerifiedAt(); verified {
				if tx, ok := db.Of(m); ok {
					tx.BeforeCommit(rollbackDomainVerification{}, func() db.PreCommit { return rollbackDomainVerification{} })
				}
			}
		}
		return next.Mutate(ctx, m)
	})
}

func TestRolledBackSendingDomainVerificationDoesNotRecordActivity(t *testing.T) {
	h, _, _ := verifiable(t, newHarness)
	h.env.DB.Use(rollbackDomainVerificationHook)
	acme := h.env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), SendingDomainID: testhelper.EID[siteapi.EntityID](fixtures.SendingDomainUnverifiedID)}

	// test writes: the verification that rolls back is the operation under test
	_, err := acme.SiteSendingDomainsVerify(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	dom, err := scoped.New(h.env.DB, fixtures.AcmeID).SendingDomain().Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	assert.Nil(t, dom.VerifiedAt)
	h.env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	recorded := h.activityRecordedIn(t)
	assert.Empty(t, recorded)
}
