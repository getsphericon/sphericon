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

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func setActivityDestination(t *testing.T, c *staffapi.Client, id int64) {
	t.Helper()
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: staffapi.EntityId(id)})
	require.NoError(t, err)
}

func clearActivityDestination(t *testing.T, c *staffapi.Client) {
	t.Helper()
	err := c.StaffInstanceClearActivityDestination(t.Context())
	require.NoError(t, err)
}

func TestStaffSelectChangesAndClearsActivityDestination(t *testing.T) {
	for _, mode := range []struct {
		name  string
		build func(*testing.T, ...testhelper.Option) *harness
	}{
		{"self-hosted", newHarness},
		{"saas", newLicensedHarness},
	} {
		t.Run(mode.name, func(t *testing.T) {
			c := mode.build(t).console(t)
			state := instanceState(t, c)
			assert.False(t, state.ActivityWorkspace.IsSet())
			setActivityDestination(t, c, fixtures.AcmeID)
			state = instanceState(t, c)
			assert.Equal(t, staffapi.EntityId(fixtures.AcmeID), state.ActivityWorkspace.Value.ID)
			setActivityDestination(t, c, fixtures.AcmeID)
			setActivityDestination(t, c, fixtures.InitechID)
			state = instanceState(t, c)
			assert.Equal(t, staffapi.EntityId(fixtures.InitechID), state.ActivityWorkspace.Value.ID)
			clearActivityDestination(t, c)
			state = instanceState(t, c)
			assert.False(t, state.ActivityWorkspace.IsSet())
			clearActivityDestination(t, c)

			const action = "instance.activity_destination_change"
			acme := strconv.FormatInt(fixtures.AcmeID, 10)
			initech := strconv.FormatInt(fixtures.InitechID, 10)
			log := auditPage(t, c, staffapi.StaffInstanceListAuditEntriesParams{Action: staffapi.NewOptString(action)})
			recorded := diffs(t, log.Items)
			assert.Equal(t, []string{
				action + ` {"activity_workspace_id":{"to":` + acme + `}}`,
				action + ` {"activity_workspace_id":{"from":` + acme + `,"to":` + initech + `}}`,
				action + ` {"activity_workspace_id":{"from":` + initech + `}}`,
			}, recorded)
		})
	}
}

func TestStaffActivityDestinationRequiresLiveWorkspace(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	err := c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: 999999})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
}

func TestActivityDestinationRequiresStaff(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)
	req := &staffapi.StaffActivityDestinationInput{WorkspaceId: fixtures.AcmeID}
	testhelper.StaffRefusal(t, anonymous.StaffInstanceSetActivityDestination(t.Context(), req), http.StatusUnauthorized)
	testhelper.StaffRefusal(t, anonymous.StaffInstanceClearActivityDestination(t.Context()), http.StatusUnauthorized)
	state := instanceState(t, h.console(t))
	assert.False(t, state.ActivityWorkspace.IsSet())
}

func TestSelectedActivityWorkspaceCannotBeDeletedUntilStaffMovesTheDestination(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)
	owner := h.env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	setActivityDestination(t, c, fixtures.InitechID)

	err := deleteActivityWorkspace(t.Context(), owner)
	refusal := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, refusal.Detail.Or(""), "Ask Staff to clear or change")

	setActivityDestination(t, c, fixtures.AcmeID)
	err = deleteActivityWorkspace(t.Context(), owner)
	require.NoError(t, err)
	err = c.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{WorkspaceId: fixtures.InitechID})
	testhelper.StaffRefusal(t, err, http.StatusNotFound)
	state := instanceState(t, c)
	assert.Equal(t, staffapi.EntityId(fixtures.AcmeID), state.ActivityWorkspace.Value.ID)

	options, err := c.StaffInstanceListActivityWorkspaces(t.Context(), staffapi.StaffInstanceListActivityWorkspacesParams{
		Search: staffapi.NewOptString(fixtures.InitechName),
	})
	require.NoError(t, err)
	assert.Empty(t, options.Items)
}

func TestSelectingActivityDestinationAndDeletingThatWorkspaceSerialize(t *testing.T) {
	h := newHarness(t, testhelper.Committed())
	env := h.env
	c := h.console(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	release := holdActivityWorkspace(t, env)
	set := testhelper.Writer{Name: "select destination", Run: func() error {
		return c.StaffInstanceSetActivityDestination(ctx, &staffapi.StaffActivityDestinationInput{WorkspaceId: fixtures.InitechID})
	}}
	del := testhelper.Writer{Name: "delete destination", Run: func() error {
		return deleteActivityWorkspace(ctx, owner)
	}}
	errs := env.QueueBehind(t, release, set, del)
	require.NoError(t, errs[set.Name])
	testhelper.SiteRefusal(t, errs[del.Name], http.StatusConflict)
	state := instanceState(t, c)
	assert.Equal(t, staffapi.EntityId(fixtures.InitechID), state.ActivityWorkspace.Value.ID)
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
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: fixtures.InitechID})
	return err
}

func activityEvents(t *testing.T, reader *siteapi.Client, workspaceID int64) []siteapi.SiteEventResource {
	t.Helper()
	res, err := reader.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: siteapi.EntityId(workspaceID),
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
}

func TestBackgroundSendingDomainVerificationRecordsOneEventInTheSelectedWorkspace(t *testing.T) {
	zone := dnstest.NewZone(t)
	h := newHarness(t, testhelper.WithTXTLookup(zone.LookupTXT))
	clock := h.clock
	clock.Set(clock.Now().Truncate(time.Second))
	env := h.env
	c := h.console(t)
	acme := env.SiteActor(t, fixtures.MemberMaryEmail)
	globex := env.SiteActor(t, fixtures.OwnerJaneEmail)
	source := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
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
	_, err = source.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{WorkspaceId: fixtures.AcmeID})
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
		Properties string
	}
	actual := make([]fact, 0, len(entries))
	for i := range entries {
		event := &entries[i]
		props, err := json.Marshal(event.Properties.Value)
		require.NoError(t, err)
		actual = append(actual, fact{
			OccurredAt: time.Time(event.OccurredAt).UTC(),
			SubjectID:  event.SubjectId,
			ContactID:  event.ContactId,
			Email:      event.Email,
			Properties: string(props),
		})
	}
	require.Equal(t, []fact{{
		OccurredAt: at.UTC(),
		ContactID:  siteapi.NilEntityId{Null: true},
		Email:      siteapi.NilString{Null: true},
		Properties: `{"sendingDomainId":"300","sourceWorkspaceId":"3"}`,
	}}, actual)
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
	params := siteapi.SiteSendingDomainsVerifyParams{WorkspaceId: fixtures.AcmeID, ID: siteapi.EntityId(dom.ID)}

	_, err = acme.SiteSendingDomainsVerify(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusInternalServerError)
	stored, err := acme.SiteSendingDomainsGet(t.Context(), siteapi.SiteSendingDomainsGetParams(params))
	require.NoError(t, err)
	assert.False(t, stored.Verified)
	storedEvents := activityEvents(t, acme, fixtures.AcmeID)
	assert.Empty(t, storedEvents)
}
