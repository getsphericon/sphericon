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

func setActivityDestination(t *testing.T, c *staffapi.Client, id int64) {
	t.Helper()
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](id)})
	require.NoError(t, err)
}

func clearActivityDestination(t *testing.T, c *staffapi.Client) {
	t.Helper()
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

const activityAuditAction = "instance.activity_destination_change"

func activityAudit(t *testing.T, reader *staffapi.Client) []staffapi.StaffInstanceAuditEntryResource {
	t.Helper()
	return auditPage(t, reader, staffapi.StaffInstanceListAuditEntriesParams{Action: staffapi.NewOptString(activityAuditAction)}).Items
}

func activityDestinationStaff(t *testing.T, h *harness) *staffapi.Client {
	t.Helper()
	cookie := h.session(t, fixtures.StaffActivityDestinationEmail, fixtures.StaffActivityDestinationPassword, fixtures.StaffActivityDestinationTotpSecret)
	return h.env.StaffWithToken(t, cookie.Value)
}

func TestStaffSelectChangesAndClearsActivityDestination(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			reader := h.console(t)
			c := activityDestinationStaff(t, h)
			assertActivityDestinationCleared(t, c)
			options, err := c.StaffInstanceListActivityWorkspaces(t.Context(), staffapi.StaffInstanceListActivityWorkspacesParams{
				Search: staffapi.NewOptString(fixtures.InitechName),
			})
			require.NoError(t, err)
			assert.Equal(t, []staffapi.StaffActivityWorkspace{{ID: testhelper.EID[staffapi.EntityId](fixtures.InitechID), Name: fixtures.InitechName}}, options.Items)
			requireProblem(t, errOf(c.StaffInstanceGetState(t.Context())), http.StatusForbidden)
			requireProblem(t, setTelemetry(t, c, false), http.StatusForbidden)
			requireProblem(t, errOf(c.StaffInstanceListAuditEntries(t.Context(), staffapi.StaffInstanceListAuditEntriesParams{})), http.StatusForbidden)

			setActivityDestination(t, c, fixtures.AcmeID)
			assertActivityDestination(t, c, fixtures.AcmeID)
			setActivityDestination(t, c, fixtures.AcmeID)
			setActivityDestination(t, c, fixtures.InitechID)
			assertActivityDestination(t, c, fixtures.InitechID)
			clearActivityDestination(t, c)
			assertActivityDestinationCleared(t, c)
			clearActivityDestination(t, c)

			acme := strconv.FormatInt(fixtures.AcmeID, 10)
			initech := strconv.FormatInt(fixtures.InitechID, 10)
			log := activityAudit(t, reader)
			recorded := diffs(t, log)
			assert.Equal(t, []string{
				activityAuditAction + ` {"activity_workspace_id":{"to":` + acme + `}}`,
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
			setActivityDestination(t, first, fixtures.AcmeID)
			before := activityAudit(t, reader)
			h.clock.Advance(time.Minute)
			second := activityDestinationStaff(t, h)
			h.clock.Advance(4*time.Minute - time.Second)
			setActivityDestination(t, first, fixtures.AcmeID)
			h.clock.Advance(time.Second)
			assertActivityDestination(t, first, fixtures.AcmeID)
			input := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)}
			requireActivityReconfirmation(t, first.StaffInstanceSetActivityDestination(t.Context(), input))
			h.clock.Advance(time.Minute)
			requireActivityReconfirmation(t, second.StaffInstanceClearActivityDestination(t.Context()))
			assertActivityDestination(t, reader, fixtures.AcmeID)
			after := activityAudit(t, reader)
			assert.Equal(t, before, after)

			confirmed, err := first.StaffAuthReconfirmTOTP(t.Context(), &staffapi.StaffReconfirmTOTPInput{
				Code: h.code(t, fixtures.StaffActivityDestinationTotpSecret),
			})
			require.NoError(t, err)
			fresh := h.env.StaffWithToken(t, parseCookie(t, confirmed.SetCookie).Value)
			setActivityDestination(t, fresh, fixtures.InitechID)
			requireActivityReconfirmation(t, second.StaffInstanceClearActivityDestination(t.Context()))
			assertActivityDestination(t, reader, fixtures.InitechID)
			clearActivityDestination(t, fresh)
			assertActivityDestinationCleared(t, reader)
		})
	}
}

func requireActivityReconfirmation(t *testing.T, err error) {
	t.Helper()
	p := requireProblem(t, err, http.StatusForbidden)
	assert.Equal(t, staffapi.ProblemCodeStaffTotpReconfirmationRequired, p.Code)
}

func TestInstanceSettingsAndWorkspaceOversightDoNotGrantActivityDestinationAccess(t *testing.T) {
	for _, mode := range activityModes {
		t.Run(mode.name, func(t *testing.T) {
			h := mode.build(t)
			reader := h.console(t)
			setActivityDestination(t, reader, fixtures.AcmeID)
			before := activityAudit(t, reader)
			actors := []struct {
				name     string
				email    string
				password string
				secret   string
			}{
				{"Instance settings", fixtures.StaffInstanceSettingsEmail, fixtures.StaffInstanceSettingsPassword, fixtures.StaffInstanceSettingsTotpSecret},
				{"Workspace oversight", fixtures.StaffWorkspaceOversightEmail, fixtures.StaffWorkspaceOversightPassword, fixtures.StaffWorkspaceOversightTotpSecret},
			}
			for _, actor := range actors {
				t.Run(actor.name, func(t *testing.T) {
					cookie := h.session(t, actor.email, actor.password, actor.secret)
					c := h.env.StaffWithToken(t, cookie.Value)
					ctx := t.Context()
					input := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)}
					requireActivityPermission(t, c.StaffInstanceSetActivityDestination(ctx, input))
					requireActivityPermission(t, c.StaffInstanceClearActivityDestination(ctx))
					requireActivityPermission(t, errOf(c.StaffInstanceGetActivityDestination(ctx)))
					requireActivityPermission(t, errOf(c.StaffInstanceListActivityWorkspaces(ctx, staffapi.StaffInstanceListActivityWorkspacesParams{})))
					assertActivityDestination(t, reader, fixtures.AcmeID)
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
	setActivityDestination(t, c, fixtures.AcmeID)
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
	assertActivityDestination(t, reader, fixtures.AcmeID)
	after := activityAudit(t, reader)
	assert.Equal(t, before, after)
}

func TestStaffActivityDestinationRequiresLiveWorkspace(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](999999)})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
}

func TestActivityDestinationRequiresStaff(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.AcmeID)}
	testhelper.StaffRefusal(t, anonymous.StaffInstanceSetActivityDestination(t.Context(), req), http.StatusUnauthorized)
	testhelper.StaffRefusal(t, anonymous.StaffInstanceClearActivityDestination(t.Context()), http.StatusUnauthorized)
	testhelper.StaffRefusal(t, errOf(anonymous.StaffInstanceGetActivityDestination(t.Context())), http.StatusUnauthorized)
	assertActivityDestinationCleared(t, h.console(t))
}

func TestSelectedActivityWorkspaceIsDeletedLikeAnyOtherAndStopsCollection(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	owner := h.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	setActivityDestination(t, c, fixtures.InitechID)

	require.NoError(t, deleteActivityWorkspace(t.Context(), owner))

	assertActivityDestinationCleared(t, c)
	initech := strconv.FormatInt(fixtures.InitechID, 10)
	log := activityAudit(t, c)
	recorded := diffs(t, log)
	assert.Equal(t, []string{
		activityAuditAction + ` {"activity_workspace_id":{"to":` + initech + `}}`,
		activityAuditAction + ` {"activity_workspace_id":{"from":` + initech + `}}`,
	}, recorded)
	byInstance := lo.Filter(log, func(e staffapi.StaffInstanceAuditEntryResource, _ int) bool { return !e.Actor.IsSet() })
	clearing := diffs(t, byInstance)
	assert.Equal(t, []string{activityAuditAction + ` {"activity_workspace_id":{"from":` + initech + `}}`}, clearing,
		"the Instance made the clearing, no Staff member did")

	setActivityDestination(t, c, fixtures.AcmeID)
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: testhelper.EID[staffapi.EntityId](fixtures.InitechID)})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
	assertActivityDestination(t, c, fixtures.AcmeID)
}

func TestDeletingAWorkspaceThatIsNotSelectedLeavesTheSelectionAndTheAuditLog(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	owner := h.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	setActivityDestination(t, c, fixtures.AcmeID)

	require.NoError(t, deleteActivityWorkspace(t.Context(), owner))

	assertActivityDestination(t, c, fixtures.AcmeID)
	log := activityAudit(t, c)
	recorded := diffs(t, log)
	acme := strconv.FormatInt(fixtures.AcmeID, 10)
	assert.Equal(t, []string{activityAuditAction + ` {"activity_workspace_id":{"to":` + acme + `}}`}, recorded)
}

func TestSelectingActivityDestinationAndDeletingThatWorkspaceSerialize(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	env := h.env
	c := h.console(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	release := holdActivityWorkspace(t, env)
	set := testhelper.Writer{Name: "select destination", Run: func() error {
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
	_, err := owner.SiteWorkspacesDelete(ctx, &siteapi.SiteDeleteWorkspaceInput{Name: fixtures.InitechName},
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.InitechID)})
	return err
}

func activityEvents(t *testing.T, reader *siteapi.Client, workspaceID int64) []siteapi.SiteEventResource {
	t.Helper()
	res, err := reader.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID),
		Action:      siteapi.NewOptString("instance_activity.sending_domain_verified"),
	})
	require.NoError(t, err)
	return res.Items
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
	acme := env.SiteActor(t, fixtures.MemberMaryEmail)
	globex := env.SiteActor(t, fixtures.OwnerJaneEmail)
	source := env.SiteActor(t, fixtures.StaffActivityDestinationEmail)
	const record = "sphericon._domainkey.mail.initech.test."
	dom, err := env.DB.Scoped(fixtures.InitechID).SendingDomain().Get(t.Context(), fixtures.SendingDomainInitechID)
	require.NoError(t, err)

	runInitechVerification(t, env) // DKIM lost.
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	runInitechVerification(t, env) // Verified while collection is off.
	setActivityDestination(t, c, fixtures.AcmeID)
	disabled := activityEvents(t, acme, fixtures.AcmeID)
	assert.Empty(t, disabled)

	zone.WithdrawTXT(record)
	runInitechVerification(t, env)
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	clock.Advance(time.Second)
	firstAt := clock.Now()
	runInitechVerification(t, env)
	first := activityEvents(t, acme, fixtures.AcmeID)
	assertDomainActivity(t, first, firstAt)
	_, err = source.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	setActivityDestination(t, c, fixtures.GlobexID)
	runInitechVerification(t, env) // Repeating a successful job does not create or retarget an Event.
	afterRepeat := activityEvents(t, globex, fixtures.GlobexID)
	assert.Empty(t, afterRepeat)
	previous := activityEvents(t, acme, fixtures.AcmeID)
	assert.Equal(t, first, previous)

	zone.WithdrawTXT(record)
	runInitechVerification(t, env)
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	clock.Advance(time.Second)
	secondAt := clock.Now()
	runInitechVerification(t, env)
	second := activityEvents(t, globex, fixtures.GlobexID)
	assertDomainActivity(t, second, secondAt)
	_, err = source.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	assert.NotEqual(t, first[0].ID, second[0].ID)

	clearActivityDestination(t, c)
	zone.WithdrawTXT(record)
	runInitechVerification(t, env)
	zone.PublishTXT(t, record, dom.DkimPublicKey)
	runInitechVerification(t, env)
	afterClear := activityEvents(t, globex, fixtures.GlobexID)
	assert.Equal(t, second, afterClear)
	previous = activityEvents(t, acme, fixtures.AcmeID)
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
				domain.Client().BeforeCommit(rollbackDomainVerification{}, func() ent.PreCommit { return rollbackDomainVerification{} })
			}
		}
		return next.Mutate(ctx, m)
	})
}

func TestRolledBackSendingDomainVerificationDoesNotRecordActivity(t *testing.T) {
	zone := dnstest.NewZone(t)
	h := newHarness(t, testhelper.WithTXTLookup(zone.LookupTXT))
	setActivityDestination(t, h.console(t), fixtures.AcmeID)
	h.env.Bus.Use(rollbackDomainVerificationHook)
	acme := h.env.SiteActor(t, fixtures.OwnerJohnEmail)
	dom, err := h.env.DB.Scoped(fixtures.AcmeID).SendingDomain().Get(t.Context(), fixtures.SendingDomainUnverifiedID)
	require.NoError(t, err)
	zone.PublishTXT(t, "sphericon._domainkey.news.acme.com.", dom.DkimPublicKey)
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](dom.ID)}

	_, err = acme.SiteSendingDomainsVerify(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	stored, err := acme.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams(params))
	require.NoError(t, err)
	assert.False(t, stored.Verified)
	storedEvents := activityEvents(t, acme, fixtures.AcmeID)
	assert.Empty(t, storedEvents)
}
