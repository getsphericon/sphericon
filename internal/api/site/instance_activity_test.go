package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/go-faster/jx"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/hook"
	"github.com/getsphericon/sphericon/ent/user"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
)

func activityStaff(t *testing.T, env *testhelper.TestEnv, now time.Time) *staffapi.Client {
	t.Helper()
	session := env.StaffSignIn(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, func() string {
		code, err := totp.GenerateCode(fixtures.StaffEnrolledTotpSecret, now)
		require.NoError(t, err)
		return code
	})
	return env.StaffWithToken(t, session.Value)
}

func setActivityDestination(t *testing.T, staff *staffapi.Client, workspaceID int64) {
	t.Helper()
	err := staff.StaffInstanceSetActivityDestination(t.Context(), &staffapi.StaffActivityDestinationInput{
		WorkspaceId: testhelper.EID[staffapi.EntityId](workspaceID),
	})
	require.NoError(t, err)
}

// activityEvents reads the Events of the Instance activity in the Workspace after the consumer ran
// the facts its owners published: the Instance activity is recorded by a job (ADR 0231).
func activityEvents(t *testing.T, env *testhelper.TestEnv, reader *siteapi.Client, workspaceID int64, action string) []siteapi.SiteEventResource {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	list, err := reader.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID),
		Action:      siteapi.NewOptString(action),
	})
	require.NoError(t, err)
	return list.Items
}

func soleActivityEvent(t *testing.T, env *testhelper.TestEnv, reader *siteapi.Client, workspaceID int64, action string) siteapi.SiteEventResource {
	t.Helper()
	list := activityEvents(t, env, reader, workspaceID, action)
	// The projection records each tested occurrence exactly once.
	// ast-grep-ignore: no-go-quantity-assertions
	require.Len(t, list, 1)
	return list[0]
}

func activitySourceWorkspace(t *testing.T, recorded *siteapi.SiteEventResource) string {
	t.Helper()
	var id string
	err := json.Unmarshal(recorded.Properties.Value["sourceWorkspaceId"], &id)
	require.NoError(t, err)
	return id
}

func TestInstanceActivityRecordsSignUpStartOnlyOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = "new-subscriber@example.com"
	const action = "instance_activity.signup_started"
	verification := noticeHeader{address, "Verify your Sphericon email"}

	signUpLink(t, env, "New Subscriber", address)
	usr := userByEmail(t, env, address)
	start := soleActivityEvent(t, env, reader, fixtures.AcmeID, action)
	assert.Empty(t, start.SubjectId, "the Internal Contact has no subject id")
	id, linked := start.ContactId.Get()
	require.True(t, linked)
	projected, err := reader.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
	require.NoError(t, err)
	assert.Empty(t, projected.SubjectId.Or(""))
	assert.Empty(t, projected.Email)
	row, err := env.DB.Contact.Get(t.Context(), testhelper.Key(id))
	require.NoError(t, err)
	assert.Equal(t, usr.ID, lo.FromPtr(row.UserID), "the Internal Contact refers to its User")
	assert.Equal(t, contact.SourceInstance, row.Source)
	assert.Nil(t, row.SubjectID)
	assert.True(t, start.Email.IsNull())
	assert.True(t, usr.CreatedAt.Truncate(time.Second).Equal(time.Time(start.OccurredAt)))
	assert.Empty(t, start.Properties.Value)

	clock.Advance(time.Minute)
	err = resend(t, env, address)
	require.NoError(t, err)
	resent := noticeHeaders(env.SystemMail.Messages())
	assert.Equal(t, []noticeHeader{verification, verification}, resent)
	clock.Advance(time.Minute)
	signUpLink(t, env, "New Subscriber", address)
	notices := noticeHeaders(env.SystemMail.Messages())
	assert.Equal(t, []noticeHeader{verification, verification, verification}, notices)
	after := activityEvents(t, env, reader, fixtures.AcmeID, action)
	assert.Equal(t, []siteapi.SiteEventResource{start}, after, "one start for the User")
}

// The start of a Sign-up is a fact of the User's creation, not of the mail asked for after it: a
// request for the link that never reaches the bus loses nothing.
func TestInstanceActivityRecordsSignUpStartWithoutTheLinkRequest(t *testing.T) {
	env := testhelper.Setup(t)
	setActivityDestination(t, activityStaff(t, env, time.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := testhelper.Module[*users.Module](env).CreateUnverified(t.Context(), users.NewUser{Name: "Lost Link", Email: "lost-link@example.com", PasswordHash: "hash"})
	require.NoError(t, err)

	soleActivityEvent(t, env, reader, fixtures.AcmeID, "instance_activity.signup_started")
}

// A member of the Activity Workspace names the client event id of a fact before it happens, as the
// external API lets them: the fact is still recorded, since the Instance's ids are not theirs.
func TestAClientEventIdOfTheActivityWorkspaceDoesNotPreemptAFact(t *testing.T) {
	env := testhelper.Setup(t)
	setActivityDestination(t, activityStaff(t, env, time.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = "preempted@example.com"
	usr, err := testhelper.Module[*users.Module](env).CreateUnverified(t.Context(), users.NewUser{Name: "Preempted", Email: address, PasswordHash: "hash"})
	require.NoError(t, err)
	forged := []string{
		"instance:instance_activity.signup_started:" + strconv.FormatInt(usr.ID, 10),
		"instance_activity.signup_started:" + strconv.FormatInt(usr.ID, 10),
	}
	for _, id := range forged {
		require.NoError(t, testhelper.Module[*eventrecording.Module](env).Record(t.Context(), env.DB.Scoped(fixtures.AcmeID),
			[]eventrecording.Input{{SubjectID: "someone", Action: "custom", ClientEventID: id}}))
	}

	soleActivityEvent(t, env, reader, fixtures.AcmeID, "instance_activity.signup_started")
}

func TestInstanceActivityRecordsEmailProofAndWorkspaceCreation(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = "new-owner@example.com"
	const proofAction = "instance_activity.email_confirmed"
	const workspaceAction = "instance_activity.workspace_created"

	token := signUpLink(t, env, "New Owner", address)
	start := soleActivityEvent(t, env, reader, fixtures.AcmeID, "instance_activity.signup_started")
	noProof := activityEvents(t, env, reader, fixtures.AcmeID, proofAction)
	noWorkspace := activityEvents(t, env, reader, fixtures.AcmeID, workspaceAction)
	assert.Empty(t, noProof)
	assert.Empty(t, noWorkspace)

	clock.Advance(time.Second)
	verify(t, env, token, formPassword)
	first := firstWorkspaceID(t, env, address)
	proof := soleActivityEvent(t, env, reader, fixtures.AcmeID, proofAction)
	assert.True(t, clock.Now().Equal(time.Time(proof.OccurredAt)))
	assert.Empty(t, proof.SubjectId)
	assert.Equal(t, start.ContactId, proof.ContactId)
	assert.True(t, proof.Email.IsNull())

	const changedAddress = "new-address@example.com"
	changeLoginEmail(t, env, address, formPassword, changedAddress)
	owner := env.SiteActor(t, changedAddress)
	created, err := owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Workspace"})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, created.Role)
	_, err = owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: " "})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	workspaces := activityEvents(t, env, reader, fixtures.AcmeID, workspaceAction)
	sources := make([]string, 0, len(workspaces))
	for i := range workspaces {
		recorded := &workspaces[i]
		assert.Empty(t, recorded.SubjectId)
		assert.Equal(t, start.ContactId, recorded.ContactId)
		assert.True(t, recorded.Email.IsNull())
		assert.WithinDuration(t, time.Now(), time.Time(recorded.OccurredAt), time.Minute)
		sources = append(sources, activitySourceWorkspace(t, recorded))
	}
	assert.ElementsMatch(t, []string{string(first), string(created.ID)}, sources)
}

func TestPruningUnverifiedUsersScrubsInstanceActivity(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const address = "unverified-activity@example.com"
	const action = "instance_activity.signup_started"

	signUpLink(t, env, "Unverified User", address)
	start := soleActivityEvent(t, env, reader, fixtures.AcmeID, action)

	clock.Advance(8 * 24 * time.Hour)
	_, err := testhelper.Module[*unverifieduserprune.UseCase](env).Prune(t.Context(), 7*24*time.Hour, 1)
	require.NoError(t, err)

	assertActivityErased(t, env, env.SiteActor(t, fixtures.OwnerJohnEmail), fixtures.AcmeID, start)
}

func TestAFailingInstanceActivityJobDoesNotUndoVerificationAndIsRetried(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.Committed())
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	const startAction = "instance_activity.signup_started"
	const proofAction = "instance_activity.email_confirmed"

	token := signUpLink(t, env, "Unverified User", "verify-again@example.com")
	start := soleActivityEvent(t, env, reader, fixtures.AcmeID, startAction)

	failProof := true
	env.Bus.Use(hook.If(hook.FixedError(errors.New("failed to write proof Event")), func(_ context.Context, m ent.Mutation) bool {
		action, _ := m.Field(event.FieldAction)
		return failProof && m.Type() == ent.TypeEvent && action == proofAction
	}))
	verify(t, env, token, formPassword)
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	noProof := activityEvents(t, env, reader, fixtures.AcmeID, proofAction)
	assert.Empty(t, noProof, "the job that failed recorded nothing")

	failProof = false
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	proof := soleActivityEvent(t, env, reader, fixtures.AcmeID, proofAction)
	workspace := soleActivityEvent(t, env, reader, fixtures.AcmeID, "instance_activity.workspace_created")
	assert.Equal(t, start.ContactId, proof.ContactId)
	assert.Equal(t, start.ContactId, workspace.ContactId)
}

func TestUserDeletionScrubsInstanceActivityAcrossDestinations(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	staff := activityStaff(t, env, clock.Now())
	acme := env.SiteActor(t, fixtures.OwnerJohnEmail)
	globex := env.SiteActor(t, fixtures.OwnerJaneEmail)
	const address = "departing-owner@example.com"
	const startAction = "instance_activity.signup_started"
	const proofAction = "instance_activity.email_confirmed"
	const workspaceAction = "instance_activity.workspace_created"

	setActivityDestination(t, staff, fixtures.AcmeID)
	token := signUpLink(t, env, "Departing Owner", address)
	start := soleActivityEvent(t, env, acme, fixtures.AcmeID, startAction)
	userID := userByEmail(t, env, address).ID

	setActivityDestination(t, staff, fixtures.GlobexID)
	verify(t, env, token, formPassword)
	first := firstWorkspaceID(t, env, address)
	proof := soleActivityEvent(t, env, globex, fixtures.GlobexID, proofAction)
	created := soleActivityEvent(t, env, globex, fixtures.GlobexID, workspaceAction)
	assert.Empty(t, proof.SubjectId)
	assert.Equal(t, proof.ContactId, created.ContactId)
	assert.NotEqual(t, start.ContactId, created.ContactId)

	owner := env.SiteActor(t, address)
	deleteWorkspace(t, owner, testhelper.Key(first), users.FirstWorkspaceName)
	err := deleteUser(t, owner, &siteapi.SiteDeleteUserInput{
		Email: siteapi.EmailAddress(address), CurrentPassword: siteapi.NewOptString(formPassword),
	})
	require.NoError(t, err)

	assertActivityErased(t, env, acme, fixtures.AcmeID, start)
	assertActivityErased(t, env, globex, fixtures.GlobexID, proof)
	assertActivityErased(t, env, globex, fixtures.GlobexID, created)
	ordinary, err := acme.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: testhelper.EID[siteapi.EntityId](fixtures.ContactAliceID),
	})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactAliceEmail, ordinary.Email)

	err = env.Bus.Publish(t.Context(), &events.BroadcastCreated{WorkspaceID: testhelper.Key(first), BroadcastID: 1, UserID: userID, OccurredAt: clock.Now()})
	require.NoError(t, err)
	after := activityEvents(t, env, globex, fixtures.GlobexID, "instance_activity.broadcast_created")
	// The delayed occurrence is recorded exactly once, with no Contact: the original one went with
	// its Internal Contact.
	// ast-grep-ignore: no-go-quantity-assertions
	require.Len(t, after, 1)
	for i := range after {
		recorded := &after[i]
		assert.Empty(t, recorded.SubjectId)
		assert.True(t, recorded.ContactId.IsNull())
		source := activitySourceWorkspace(t, recorded)
		assert.Equal(t, string(first), source)
	}
}

func TestARepeatedDeliveryOfAFactAddsNoCopy(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	token := signUpLink(t, env, "Repeated User", "repeated-delivery@example.com")
	verify(t, env, token, formPassword)
	_, err := reader.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Delivered Twice"})
	require.NoError(t, err)
	kinds := []string{
		string(systemevent.InstanceActivitySignupStarted), string(systemevent.InstanceActivityEmailConfirmed),
		string(systemevent.InstanceActivityWorkspaceCreated),
	}
	before := make([][]siteapi.SiteEventResource, len(kinds))
	for i, kind := range kinds {
		before[i] = activityEvents(t, env, reader, fixtures.AcmeID, kind)
		assert.NotEmpty(t, before[i], kind)
	}

	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	for i, kind := range kinds {
		after := activityEvents(t, env, reader, fixtures.AcmeID, kind)
		assert.Equal(t, before[i], after, kind)
	}
}

func TestInstanceActivityKeepsTheUserAndOrdinaryAliasSeparate(t *testing.T) {
	for _, order := range []struct {
		name          string
		ordinaryFirst bool
	}{{"ordinary first", true}, {"projection first", false}} {
		t.Run(order.name, func(t *testing.T) {
			clock := testhelper.NewClock(time.Now())
			env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
			acme := env.SiteActor(t, fixtures.OwnerJohnEmail)
			staff := activityStaff(t, env, clock.Now())
			external := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
			const address = "instance-user@example.com"
			const ordinaryAddress = "workspace-contact@example.com"

			token := signUpLink(t, env, "Instance User", address)
			alias := strconv.FormatInt(userByEmail(t, env, address).ID, 10)
			upsert := func() externalapi.EntityId {
				result, err := external.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
					Contacts: []externalapi.UpsertContactInput{{
						SubjectId: externalapi.NewOptNilString(alias),
						Email:     externalapi.NewOptNilEmailAddress(ordinaryAddress),
					}},
				}, externalapi.ContactsBatchUpsertParams{})
				require.NoError(t, err)
				id, ok := result.Response.Results[0].ContactId.Get()
				require.True(t, ok, "ordinary Contact upsert succeeded")
				return id
			}
			project := func() siteapi.SiteEventResource {
				setActivityDestination(t, staff, fixtures.AcmeID)
				verify(t, env, token, formPassword)
				return soleActivityEvent(t, env, acme, fixtures.AcmeID, "instance_activity.email_confirmed")
			}
			ordinary, proof := createContactsInOrder(order.ordinaryFirst, upsert, project)
			id, linked := proof.ContactId.Get()
			require.True(t, linked)
			assert.Empty(t, proof.SubjectId)
			projected, err := acme.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
			require.NoError(t, err)
			assert.Empty(t, projected.SubjectId.Or(""))
			assert.Empty(t, projected.Email)

			upserted := upsert()
			assert.Equal(t, ordinary, upserted)
			assert.NotEqual(t, id, siteapi.EntityId(upserted))
			deleteActivityUser(t, env, address)
			assertActivityErased(t, env, acme, fixtures.AcmeID, proof)

			preserved, err := acme.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
				WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: siteapi.EntityId(upserted),
			})
			require.NoError(t, err)
			assert.Equal(t, ordinaryAddress, preserved.Email)
			assert.Equal(t, alias, preserved.SubjectId.Or(""))
		})
	}
}

func createContactsInOrder(ordinaryFirst bool, upsert func() externalapi.EntityId, project func() siteapi.SiteEventResource) (externalapi.EntityId, siteapi.SiteEventResource) {
	if ordinaryFirst {
		ordinary := upsert()
		return ordinary, project()
	}
	proof := project()
	return upsert(), proof
}

func TestUserDeletionErasesOrdinaryEventsOfItsProjectedContact(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	acme := env.SiteActor(t, fixtures.OwnerJohnEmail)
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	const address = "instance-user-with-events@example.com"
	token := signUpLink(t, env, "Instance User", address)
	verify(t, env, token, formPassword)
	proof := soleActivityEvent(t, env, acme, fixtures.AcmeID, "instance_activity.email_confirmed")
	id, linked := proof.ContactId.Get()
	require.True(t, linked)

	const fieldAction = "contact.field_changed"
	before := activityEvents(t, env, acme, fixtures.AcmeID, fieldAction)
	_, err := env.ExternalAnchor(t).ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{

		CustomFields: externalapi.NewOptNilJsonObject(externalapi.JsonObject{"plan": jx.Raw(`"private value"`)}),
	}, externalapi.ContactsUpdateParams{ID: externalapi.EntityId(id), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(id)))})
	require.NoError(t, err)
	recorded, err := acme.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Action: siteapi.NewOptString(fieldAction), ContactId: siteapi.NewOptEntityId(id),
	})
	require.NoError(t, err)
	require.NotEmpty(t, recorded.Items)

	deleteActivityUser(t, env, address)
	assertActivityErased(t, env, acme, fixtures.AcmeID, proof)
	after := activityEvents(t, env, acme, fixtures.AcmeID, fieldAction)
	assert.Equal(t, before, after)
}

func deleteActivityUser(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	owner := env.SiteActor(t, address)
	deleteWorkspace(t, owner, testhelper.Key(firstWorkspaceID(t, env, address)), users.FirstWorkspaceName)
	err := deleteUser(t, owner, &siteapi.SiteDeleteUserInput{
		Email: siteapi.EmailAddress(address), CurrentPassword: siteapi.NewOptString(formPassword),
	})
	require.NoError(t, err)
}

// assertActivityErased asserts that the Event's Internal Contact is gone and its activity Events
// with it (ADR 0231): the Instance's record of a User is erased as any Contact is.
func assertActivityErased(t *testing.T, env *testhelper.TestEnv, reader *siteapi.Client, workspaceID int64, before siteapi.SiteEventResource) {
	t.Helper()
	id, linked := before.ContactId.Get()
	require.True(t, linked)
	_, err := reader.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](workspaceID), ID: id,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	left := activityEvents(t, env, reader, workspaceID, before.Action)
	assert.Empty(t, left, "the Contact's activity Events go with it")
}

func TestContactErasureDeletesTheInstanceActivityFacts(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.OwnerJohnEmail)
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	_, err := reader.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Tracked Workspace"})
	require.NoError(t, err)
	created := soleActivityEvent(t, env, reader, fixtures.AcmeID, "instance_activity.workspace_created")
	id, linked := created.ContactId.Get()
	require.True(t, linked)

	err = reader.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: id})
	require.NoError(t, err)
	assertActivityErased(t, env, reader, fixtures.AcmeID, created)
}

func TestAUserWithAnInternalContactIsNotDeletedBeforeItsErasure(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.AcmeID)
	const address = "unerased-activity@example.com"
	signUpLink(t, env, "Unerased User", address)
	usr := userByEmail(t, env, address)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	// The foreign key of the Internal Contact refuses the User's deletion; only the Erasure that
	// comes first lets it through.
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client, _ events.Publisher) error {
		return tx.User.DeleteOneID(usr.ID).Exec(t.Context())
	})
	require.Error(t, err)
	assert.True(t, ent.IsConstraintError(err), "the database refuses it: %v", err)
	assert.True(t, env.DB.User.Query().Where(user.ID(usr.ID)).ExistX(t.Context()))
}
