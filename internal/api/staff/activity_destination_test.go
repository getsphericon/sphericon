package staff_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/dnstest"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func activityDestination(t *testing.T, c *staffapi.Client) staffapi.OptStaffActivityWorkspace {
	t.Helper()
	destination, err := c.StaffInstanceGetActivityDestination(t.Context())
	require.NoError(t, err)
	return destination.Workspace
}

func assertActivityDestination(t *testing.T, c *staffapi.Client, id int64) {
	t.Helper()
	destination := activityDestination(t, c)
	require.True(t, destination.IsSet())
	assert.Equal(t, id, testhelper.Key(destination.Value.ID))
}

func assertActivityDestinationCleared(t *testing.T, c *staffapi.Client) {
	t.Helper()
	destination := activityDestination(t, c)
	assert.False(t, destination.IsSet())
}

func clearActivityDestination(t *testing.T, c *staffapi.Client) {
	t.Helper()
	// test writes: clearing the activity destination is the operation under test: every caller asserts what it clears, its audit entry or its reconfirmation
	err := c.StaffInstanceClearActivityDestination(t.Context())
	require.NoError(t, err)
}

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

func activityAudit(t *testing.T, reader *staffapi.Client) []staffapi.StaffInstanceAuditEntryResource {
	t.Helper()
	return auditPage(t, reader, staffapi.StaffInstanceListAuditEntriesParams{Action: staffapi.NewOptString(activityAuditAction)}).Items
}

func activityDestinationStaff(t *testing.T, h *harness) *staffapi.Client {
	t.Helper()
	cookie := h.signedIn(t, fixtures.StaffActivityDestinationEmail)
	return h.env.StaffWithToken(t, cookie.Value)
}

func TestStaffSelectChangesAndClearsActivityDestination(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			reader := h.console(t)
			c := activityDestinationStaff(t, h)
			assertActivityDestination(t, c, fixtures.ActivityDestinationID)
			options, err := c.StaffInstanceListActivityWorkspaces(t.Context(), staffapi.StaffInstanceListActivityWorkspacesParams{
				Search: staffapi.NewOptString(fixtures.InitechName),
			})
			require.NoError(t, err)
			assert.Equal(t, []staffapi.StaffActivityWorkspace{{ID: testhelper.EID[staffapi.EntityId](fixtures.InitechID), Name: fixtures.InitechName}}, options.Items)
			requireProblem(t, testhelper.ErrOf(c.StaffInstanceGetState(t.Context())), http.StatusForbidden)
			requireProblem(t, setTelemetry(t, c, false), http.StatusForbidden)
			requireProblem(t, testhelper.ErrOf(c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})), http.StatusForbidden)

			// test writes: selecting, reselecting, changing and clearing the destination are what the test checks
			testhelper.SetActivityDestination(t, c, fixtures.AcmeID)
			assertActivityDestination(t, c, fixtures.AcmeID)
			testhelper.SetActivityDestination(t, c, fixtures.AcmeID)    // test writes: the same selection again adds no audit entry
			testhelper.SetActivityDestination(t, c, fixtures.InitechID) // test writes: the change is what the test checks
			assertActivityDestination(t, c, fixtures.InitechID)
			clearActivityDestination(t, c) // test writes: the clearing is what the test checks
			assertActivityDestinationCleared(t, c)
			clearActivityDestination(t, c) // test writes: clearing again adds no audit entry

			fixture := strconv.FormatInt(fixtures.ActivityDestinationID, 10)
			acme := strconv.FormatInt(fixtures.AcmeID, 10)
			initech := strconv.FormatInt(fixtures.InitechID, 10)
			log := activityAudit(t, reader)
			recorded := diffs(t, log)
			assert.Equal(t, []string{
				activityAuditAction + ` {"activity_workspace_id":{"from":` + fixture + `,"to":` + acme + `}}`,
				activityAuditAction + ` {"activity_workspace_id":{"from":` + acme + `,"to":` + initech + `}}`,
				activityAuditAction + ` {"activity_workspace_id":{"from":` + initech + `}}`,
			}, recorded)
			for _, entry := range log {
				assert.Equal(t, testhelper.EID[staffapi.EntityId](fixtures.StaffActivityDestinationID), entry.Actor.Value.ID)
			}
		})
	}
}

func TestActivityDestinationTOTPReconfirmationAppliesToTheCallingSession(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			h.clock.Set(h.clock.Now().Truncate(time.Second))
			reader := h.console(t)
			first := activityDestinationStaff(t, h)
			before := activityAudit(t, reader)
			h.clock.Advance(time.Minute)
			second := activityDestinationStaff(t, h)
			h.clock.Advance(4*time.Minute - time.Second)
			// test writes: a selection the session makes inside its window is what the test checks
			testhelper.SetActivityDestination(t, first, fixtures.ActivityDestinationID)
			h.clock.Advance(time.Second)
			assertActivityDestination(t, first, fixtures.ActivityDestinationID)
			input := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)}
			requireActivityReconfirmation(t, first.StaffInstanceSetActivityDestination(t.Context(), input))
			h.clock.Advance(time.Minute)
			requireActivityReconfirmation(t, second.StaffInstanceClearActivityDestination(t.Context()))
			assertActivityDestination(t, reader, fixtures.ActivityDestinationID)
			after := activityAudit(t, reader)
			assert.Equal(t, before, after)

			confirmed, err := first.StaffSessionTotpConfirmationCreate(t.Context(), &staffapi.StaffReconfirmTOTPInput{
				Code: h.code(t, fixtures.StaffActivityDestinationTotpSecret),
			})
			require.NoError(t, err)
			fresh := h.env.StaffWithToken(t, parseCookie(t, confirmed.SetCookie).Value)
			testhelper.SetActivityDestination(t, fresh, fixtures.InitechID) // test writes: the reconfirmed session's selection is what the test checks
			requireActivityReconfirmation(t, second.StaffInstanceClearActivityDestination(t.Context()))
			assertActivityDestination(t, reader, fixtures.InitechID)
			clearActivityDestination(t, fresh) // test writes: the reconfirmed session's clearing is what the test checks
			assertActivityDestinationCleared(t, reader)
		})
	}
}

func TestInstanceSettingsAndWorkspaceOversightDoNotGrantActivityDestinationAccess(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			reader := h.console(t)
			before := activityAudit(t, reader)
			actors := []struct {
				name  string
				email string
			}{
				{"Instance settings", fixtures.StaffInstanceSettingsEmail},
				{"Workspace oversight", fixtures.StaffWorkspaceOversightEmail},
			}
			for _, actor := range actors {
				t.Run(actor.name, func(t *testing.T) {
					cookie := h.signedIn(t, actor.email)
					c := h.env.StaffWithToken(t, cookie.Value)
					ctx := t.Context()
					input := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)}
					requireActivityPermission(t, c.StaffInstanceSetActivityDestination(ctx, input))
					requireActivityPermission(t, c.StaffInstanceClearActivityDestination(ctx))
					requireActivityPermission(t, testhelper.ErrOf(c.StaffInstanceGetActivityDestination(ctx)))
					requireActivityPermission(t, testhelper.ErrOf(c.StaffInstanceListActivityWorkspaces(ctx, staffapi.StaffInstanceListActivityWorkspacesParams{})))
					assertActivityDestination(t, reader, fixtures.ActivityDestinationID)
					after := activityAudit(t, reader)
					assert.Equal(t, before, after)
				})
			}
		})
	}
}

func requireActivityPermission(t *testing.T, err error) {
	t.Helper()
	p := requireProblem(t, err, http.StatusForbidden)
	assert.Equal(t, staffapi.ProblemCodePermissionRequired, p.Code)
}

func TestActivityDestinationTOTPExpiresWhileWaitingToSelectAWorkspace(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	reader := h.console(t)
	c := activityDestinationStaff(t, h)
	before := activityAudit(t, reader)
	release := holdActivityWorkspace(t, h.env)
	selectDestination := testhelper.Writer{Name: "select destination", Run: func() error {
		input := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)}
		return c.StaffInstanceSetActivityDestination(t.Context(), input)
	}}
	errs := h.env.QueueBehind(t, func() {
		h.clock.Advance(5 * time.Minute)
		release()
	}, selectDestination)
	requireActivityReconfirmation(t, errs[selectDestination.Name])
	assertActivityDestination(t, reader, fixtures.ActivityDestinationID)
	after := activityAudit(t, reader)
	assert.Equal(t, before, after)
}

func TestStaffActivityDestinationRequiresLiveWorkspace(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](999999)})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
	assertActivityDestination(t, c, fixtures.ActivityDestinationID)
	log := activityAudit(t, c)
	assert.Empty(t, log, "the refused selection left the live selection as it was, and recorded nothing")
}

func TestActivityDestinationRequiresStaff(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.AcmeID)}
	testhelper.StaffRefusal(t, anonymous.StaffInstanceSetActivityDestination(t.Context(), req), http.StatusUnauthorized)
	testhelper.StaffRefusal(t, anonymous.StaffInstanceClearActivityDestination(t.Context()), http.StatusUnauthorized)
	testhelper.StaffRefusal(t, testhelper.ErrOf(anonymous.StaffInstanceGetActivityDestination(t.Context())), http.StatusUnauthorized)
	assertActivityDestination(t, h.console(t), fixtures.ActivityDestinationID)
}

func TestSelectedActivityWorkspaceIsDeletedLikeAnyOtherAndStopsCollection(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	owner := h.env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)

	require.NoError(t, deleteWorkspaceOf(t.Context(), owner, fixtures.ActivityDestinationID, fixtures.ActivityDestinationName))

	assertActivityDestinationCleared(t, c)
	selected := strconv.FormatInt(fixtures.ActivityDestinationID, 10)
	log := activityAudit(t, c)
	recorded := diffs(t, log)
	assert.Equal(t, []string{activityAuditAction + ` {"activity_workspace_id":{"from":` + selected + `}}`}, recorded)
	byInstance := lo.Filter(log, func(e staffapi.StaffInstanceAuditEntryResource, _ int) bool { return !e.Actor.IsSet() })
	clearing := diffs(t, byInstance)
	assert.Equal(t, recorded, clearing, "the Instance made the clearing, no Staff member did")

	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.ActivityDestinationID)})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
	assertActivityDestinationCleared(t, c)
}

func TestDeletingAWorkspaceThatIsNotSelectedLeavesTheSelectionAndTheAuditLog(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	owner := h.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	require.NoError(t, deleteActivityWorkspace(t.Context(), owner))

	assertActivityDestination(t, c, fixtures.ActivityDestinationID)
	log := activityAudit(t, c)
	assert.Empty(t, log)
}

func TestSelectingActivityDestinationAndDeletingThatWorkspaceSerialize(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	env := h.env
	c := h.console(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	release := holdActivityWorkspace(t, env)
	set := testhelper.Writer{Name: "select destination", Run: func() error {
		// test writes: the selection racing the deletion is what the test checks
		return c.StaffInstanceSetActivityDestination(ctx, &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)})
	}}
	del := testhelper.Writer{Name: "delete destination", Run: func() error {
		return deleteActivityWorkspace(ctx, owner)
	}}
	errs := env.QueueBehind(t, release, set, del)
	require.NoError(t, errs[set.Name])
	require.NoError(t, errs[del.Name])
	// The deletion queued behind the selection found it and cleared it.
	assertActivityDestinationCleared(t, c)
}

func holdActivityWorkspace(t *testing.T, env *testhelper.TestEnv) func() {
	t.Helper()
	locked := make(chan error, 1)
	done := make(chan error, 1)
	resume := make(chan struct{})
	go func() {
		ctx := context.WithoutCancel(t.Context())
		done <- env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			_, err := tx.Workspace.Query().Where(workspace.ID(fixtures.InitechID)).ForUpdate().OnlyID(ctx)
			locked <- err
			<-resume
			return err
		})
	}()
	release := sync.OnceFunc(func() {
		close(resume)
		err := testhelper.Receive(t, done, "Workspace lock is released")
		require.NoError(t, err)
	})
	t.Cleanup(release)
	err := testhelper.Receive(t, locked, "Workspace lock is held")
	require.NoError(t, err)
	return release
}

func deleteActivityWorkspace(ctx context.Context, owner *siteapi.Client) error {
	return deleteWorkspaceOf(ctx, owner, fixtures.InitechID, fixtures.InitechName)
}

func deleteWorkspaceOf(ctx context.Context, owner *siteapi.Client, id int64, name string) error {
	// test writes: deleting the Workspace is the operation whose effect on the Instance activity destination the callers assert
	_, err := owner.SiteWorkspacesDelete(ctx, &siteapi.SiteDeleteWorkspaceInput{Name: name},
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](id)})
	return err
}

func runInitechVerification(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	job := jobs.VerifySendingDomainArgs{WorkspaceID: fixtures.InitechID, SendingDomainID: fixtures.SendingDomainInitechID}
	env.EnqueueJob(t, job)
	env.PerformEnqueuedJobs(t, job)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
}

func TestBackgroundSendingDomainVerificationRecordsOneEventInTheSelectedWorkspace(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			testBackgroundSendingDomainVerification(t, mode.build)
		})
	}
}

func testBackgroundSendingDomainVerification(t *testing.T, build func(*testing.T, ...testhelper.Option) *harness) {
	t.Helper()
	zone := dnstest.NewZone(t)
	h := build(t, testhelper.WithTXTLookup(zone.LookupTXT))
	clock := h.clock
	clock.Set(clock.Now().Truncate(time.Second))
	env := h.env
	c := activityDestinationStaff(t, h)
	destination := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	globex := env.SiteActor(t, fixtures.OwnerJaneEmail)
	source := env.SiteActor(t, fixtures.StaffActivityDestinationEmail)
	const record = "sphericon._domainkey.mail.initech.test."
	dom, err := env.DB.Scoped(fixtures.InitechID).SendingDomain().Get(t.Context(), fixtures.SendingDomainInitechID)
	require.NoError(t, err)

	runInitechVerification(t, env) // DKIM lost.
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	clock.Advance(time.Second)
	firstAt := clock.Now()
	runInitechVerification(t, env)
	first := env.ActivityEvents(t, destination, fixtures.ActivityDestinationID, domainVerifiedAction)
	assertDomainActivity(t, first, firstAt)
	_, err = source.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.ActivityDestinationID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// test writes: the change of destination is what the test checks: an Event already recorded stays where it is
	testhelper.SetActivityDestination(t, c, fixtures.GlobexID)
	runInitechVerification(t, env) // Repeating a successful job does not create or retarget an Event.
	afterRepeat := env.ActivityEvents(t, globex, fixtures.GlobexID, domainVerifiedAction)
	assert.Empty(t, afterRepeat)
	previous := env.ActivityEvents(t, destination, fixtures.ActivityDestinationID, domainVerifiedAction)
	assert.Equal(t, first, previous)

	zone.WithdrawTXT(record)
	runInitechVerification(t, env)
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	clock.Advance(time.Second)
	secondAt := clock.Now()
	runInitechVerification(t, env)
	second := env.ActivityEvents(t, globex, fixtures.GlobexID, domainVerifiedAction)
	assertDomainActivity(t, second, secondAt)
	_, err = source.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.NotEqual(t, first[0].ID, second[0].ID)

	clearActivityDestination(t, c) // test writes: the clearing is what the test checks: no Event is recorded after it
	zone.WithdrawTXT(record)
	runInitechVerification(t, env)
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	runInitechVerification(t, env)
	afterClear := env.ActivityEvents(t, globex, fixtures.GlobexID, domainVerifiedAction)
	assert.Equal(t, second, afterClear)
	previous = env.ActivityEvents(t, destination, fixtures.ActivityDestinationID, domainVerifiedAction)
	assert.Equal(t, first, previous)
}

func assertDomainActivity(t *testing.T, entries []siteapi.SiteEventResource, at time.Time) {
	t.Helper()
	type fact struct {
		OccurredAt time.Time
		SubjectID  string
		ContactID  siteapi.NilEntityId
		Email      siteapi.NilString
	}
	actual := make([]fact, 0, len(entries))
	for i := range entries {
		event := &entries[i]
		actual = append(actual, fact{
			OccurredAt: time.Time(event.OccurredAt).UTC(),
			SubjectID:  event.SubjectId,
			ContactID:  event.ContactId,
			Email:      event.Email,
		})
	}
	require.Equal(t, []fact{{
		OccurredAt: at.UTC(),
		ContactID:  siteapi.NilEntityId{Null: true},
		Email:      siteapi.NilString{Null: true},
	}}, actual)
	props, err := json.Marshal(entries[0].Properties.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"sendingDomainId":"300","sourceWorkspaceId":"3"}`, string(props))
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
	zone := dnstest.NewZone(t)
	h := newHarness(t, testhelper.WithTXTLookup(zone.LookupTXT))
	h.env.DB.Use(rollbackDomainVerificationHook)
	acme := h.env.SiteActor(t, fixtures.OwnerJohnEmail)
	dom, err := h.env.DB.Scoped(fixtures.AcmeID).SendingDomain().Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	zone.PublishTXT(t, "sphericon._domainkey.news.acme.com.", dom.DkimPublicKey)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), SendingDomainId: testhelper.EID[siteapi.EntityId](dom.ID)}

	// test writes: the verification that rolls back is the operation whose missing activity the test asserts
	_, err = acme.SiteSendingDomainsVerify(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	stored, err := acme.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams(params))
	require.NoError(t, err)
	assert.False(t, stored.Verified)
	storedEvents := h.env.ActivityEvents(t, h.env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail), fixtures.ActivityDestinationID, domainVerifiedAction)
	assert.Empty(t, storedEvents)
}
