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
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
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
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func activityStaff(t *testing.T, env *testhelper.TestEnv) *staffapi.Client {
	t.Helper()
	session := env.StaffSessionFor(t, fixtures.StaffEnrolledEmail)
	return env.StaffWithToken(t, session.Value)
}

// requireInternalContact asserts that the Event's Contact is the Internal Contact of a User, which has
// no subject id and no email, in the Workspace, and returns its id.
func requireInternalContact(t *testing.T, reader *siteapi.Client, workspaceID int64, recorded *siteapi.SiteEventResource) siteapi.EntityID {
	t.Helper()
	assert.Empty(t, recorded.SubjectID, "the Internal Contact has no subject id")
	id, linked := recorded.ContactID.Get()
	require.True(t, linked)
	projected, err := reader.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), ContactID: id})
	require.NoError(t, err)
	assert.Empty(t, projected.SubjectID.Or(""))
	assert.Empty(t, projected.Email)
	return id
}

func soleActivityEvent(t *testing.T, env *testhelper.TestEnv, reader *siteapi.Client, workspaceID int64, action string) siteapi.SiteEventResource {
	t.Helper()
	list := env.ActivityEvents(t, reader, workspaceID, action)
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
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const address = "new-subscriber@example.com"
	const action = "instance_activity.signup_started"
	verification := noticeHeader{address, "Verify your Sphericon email"}

	signUpLink(t, env, "New Subscriber", address)
	usr := userByEmail(t, env, address)
	start := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, action)
	id := requireInternalContact(t, reader, fixtures.ActivityDestinationID, &start)
	row, err := env.Unscoped.Contact.Get(t.Context(), testhelper.Key(id))
	require.NoError(t, err)
	assert.Equal(t, usr.ID, lo.FromPtr(row.UserID), "the Internal Contact refers to its User")
	assert.Equal(t, contactsource.Instance, row.Source)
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
	after := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, action)
	assert.Equal(t, []siteapi.SiteEventResource{start}, after, "one start for the User")
}

// The start of a Sign-up is a fact of the User's creation, not of the mail asked for after it: a
// request for the link that never reaches the bus loses nothing.
func TestInstanceActivityRecordsSignUpStartWithoutTheLinkRequest(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)

	// test writes: CreateUnverified is the operation under test: the start of a Sign-up is a fact of the User's creation
	_, err := testhelper.Module[*users.Module](env).CreateUnverified(t.Context(), users.NewUser{Name: "Lost Link", Email: "lost-link@example.com", PasswordHash: "hash"})
	require.NoError(t, err)

	soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, "instance_activity.signup_started")
}

// A member of the Activity Workspace names the client event id of a fact before it happens, as the
// external API lets them: the fact is still recorded, since the Instance's ids are not theirs.
func TestAClientEventIdOfTheActivityWorkspaceDoesNotPreemptAFact(t *testing.T) {
	env := testhelper.Setup(t)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const address = "preempted@example.com"
	// test writes: CreateUnverified is the operation under test: the fact is recorded whatever client event id was named before it
	usr, err := testhelper.Module[*users.Module](env).CreateUnverified(t.Context(), users.NewUser{Name: "Preempted", Email: address, PasswordHash: "hash"})
	require.NoError(t, err)
	forged := []string{
		"instance:instance_activity.signup_started:" + strconv.FormatInt(usr.ID, 10),
		"instance_activity.signup_started:" + strconv.FormatInt(usr.ID, 10),
	}
	for _, id := range forged {
		// test writes: the recorded event is the one whose client id the activity fact must not be displaced by
		require.NoError(t, testhelper.Module[*eventrecording.Module](env).Record(t.Context(), env.DB.Scoped(fixtures.ActivityDestinationID),
			[]eventrecording.Input{{SubjectID: "someone", Action: "custom", ClientEventID: id}}))
	}

	soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, "instance_activity.signup_started")
}

func TestInstanceActivityRecordsEmailProofAndWorkspaceCreation(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const address = "new-owner@example.com"
	const proofAction = "instance_activity.email_confirmed"
	const workspaceAction = "instance_activity.workspace_created"

	token := signUpLink(t, env, "New Owner", address)
	start := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, "instance_activity.signup_started")
	noProof := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, proofAction)
	noWorkspace := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, workspaceAction)
	assert.Empty(t, noProof)
	assert.Empty(t, noWorkspace)

	clock.Advance(time.Second)
	verify(t, env, token, formPassword)
	first := nameOrganization(t, env.SiteActor(t, address), "New Owner's")
	proof := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, proofAction)
	assert.True(t, clock.Now().Equal(time.Time(proof.OccurredAt)))
	assert.Empty(t, proof.SubjectID)
	assert.Equal(t, start.ContactID, proof.ContactID)
	assert.True(t, proof.Email.IsNull())

	const changedAddress = "new-address@example.com"
	changeLoginEmail(t, env, address, formPassword, changedAddress)
	owner := env.SiteActor(t, changedAddress)
	created, err := owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Second Workspace"})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, created.Role)
	_, err = owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: " "})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)

	workspaces := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, workspaceAction)
	sources := make([]string, 0, len(workspaces))
	for i := range workspaces {
		recorded := &workspaces[i]
		assert.Empty(t, recorded.SubjectID)
		assert.Equal(t, start.ContactID, recorded.ContactID)
		assert.True(t, recorded.Email.IsNull())
		assert.WithinDuration(t, time.Now(), time.Time(recorded.OccurredAt), time.Minute)
		sources = append(sources, activitySourceWorkspace(t, recorded))
	}
	assert.ElementsMatch(t, []string{string(first), string(created.ID)}, sources)
}

func TestPruningUnverifiedUsersScrubsInstanceActivity(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const address = "unverified-activity@example.com"
	const action = "instance_activity.signup_started"

	signUpLink(t, env, "Unverified User", address)
	start := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, action)

	clock.Advance(8 * 24 * time.Hour)
	// test writes: the prune is the operation under test: it scrubs the Instance activity of the unverified Users
	_, err := testhelper.Module[*unverifieduserprune.UseCase](env).Prune(t.Context(), 7*24*time.Hour, 1)
	require.NoError(t, err)

	assertActivityErased(t, env, reader, fixtures.ActivityDestinationID, &start)
}

func TestAFailingInstanceActivityJobDoesNotUndoVerificationAndIsRetried(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const startAction = "instance_activity.signup_started"
	const proofAction = "instance_activity.email_confirmed"

	token := signUpLink(t, env, "Unverified User", "verify-again@example.com")
	start := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, startAction)

	failProof := true
	env.DB.Use(hook.If(hook.FixedError(errors.New("failed to write proof Event")), func(_ context.Context, m ent.Mutation) bool {
		action, _ := m.Field(event.FieldAction)
		return failProof && m.Type() == ent.TypeEvent && action == proofAction
	}))
	verify(t, env, token, formPassword)
	nameOrganization(t, env.SiteActor(t, "verify-again@example.com"), "Verified")
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	noProof := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, proofAction)
	assert.Empty(t, noProof, "the job that failed recorded nothing")

	failProof = false
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	proof := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, proofAction)
	workspace := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, "instance_activity.workspace_created")
	assert.Equal(t, start.ContactID, proof.ContactID)
	assert.Equal(t, start.ContactID, workspace.ContactID)
}

func TestUserDeletionScrubsInstanceActivityAcrossDestinations(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	staff := activityStaff(t, env)
	fixtureDestination := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	globex := env.SiteActor(t, fixtures.OwnerJaneEmail)
	const address = "departing-owner@example.com"
	const startAction = "instance_activity.signup_started"
	const proofAction = "instance_activity.email_confirmed"
	const workspaceAction = "instance_activity.workspace_created"

	// The fixture destination receives the start; the switch below sends the later facts to Globex.
	token := signUpLink(t, env, "Departing Owner", address)
	start := soleActivityEvent(t, env, fixtureDestination, fixtures.ActivityDestinationID, startAction)
	userID := userByEmail(t, env, address).ID

	// test writes: the change of destination after the start: the later facts go to Globex and the earlier ones stay where they were recorded
	testhelper.SetActivityDestination(t, staff, fixtures.GlobexID)
	verify(t, env, token, formPassword)
	first := nameOrganization(t, env.SiteActor(t, address), "New Owner's")
	proof := soleActivityEvent(t, env, globex, fixtures.GlobexID, proofAction)
	created := soleActivityEvent(t, env, globex, fixtures.GlobexID, workspaceAction)
	assert.Empty(t, proof.SubjectID)
	assert.Equal(t, proof.ContactID, created.ContactID)
	assert.NotEqual(t, start.ContactID, created.ContactID)

	owner := env.SiteActor(t, address)
	deleteWorkspace(t, owner, testhelper.Key(first))
	// test writes: without a second Organization Owner the deletion is refused by another rule than the one under test
	env.AddOrganizationOwner(t, testhelper.Key(first), fixtures.OwnerJaneID)
	err := deleteUser(t, env, owner, &deleteUserInput{
		Email: address, CurrentPassword: siteapi.NewOptString(formPassword),
	})
	require.NoError(t, err)

	assertActivityErased(t, env, fixtureDestination, fixtures.ActivityDestinationID, &start)
	assertActivityErased(t, env, globex, fixtures.GlobexID, &proof)
	assertActivityErased(t, env, globex, fixtures.GlobexID, &created)
	ordinary, err := fixtureDestination.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactActivityOrdinaryID),
	})
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactActivityOrdinaryEmail, ordinary.Email)

	err = env.Bus.Publish(t.Context(), &orchestrationevents.BroadcastCreated{WorkspaceID: testhelper.Key(first), BroadcastID: 1, UserID: userID, OccurredAt: clock.Now()})
	require.NoError(t, err)
	after := env.ActivityEvents(t, globex, fixtures.GlobexID, "instance_activity.broadcast_created")
	// The delayed occurrence is recorded exactly once, with no Contact: the original one went with
	// its Internal Contact.
	// ast-grep-ignore: no-go-quantity-assertions
	require.Len(t, after, 1)
	for i := range after {
		recorded := &after[i]
		assert.Empty(t, recorded.SubjectID)
		assert.True(t, recorded.ContactID.IsNull())
		source := activitySourceWorkspace(t, recorded)
		assert.Equal(t, string(first), source)
	}
}

func TestARepeatedDeliveryOfAFactAddsNoCopy(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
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
		before[i] = env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, kind)
		assert.NotEmpty(t, before[i], kind)
	}

	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	for i, kind := range kinds {
		after := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, kind)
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
			destination := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
			external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite))
			const address = "instance-user@example.com"
			const ordinaryAddress = "workspace-contact@example.com"

			token := signUpLink(t, env, "Instance User", address)
			alias := strconv.FormatInt(userByEmail(t, env, address).ID, 10)
			upsert := func() externalapi.EntityID {
				// test writes: the batch upsert under the User's alias, before or after the projection, reaches the same ordinary Contact, which outlives the User's deletion
				result, err := external.ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
					Contacts: []externalapi.UpsertContactInput{{
						SubjectID: externalapi.NewOptNilString(alias),
						Email:     externalapi.NewOptNilEmailAddress(ordinaryAddress),
					}},
				}, externalapi.ContactsBatchUpsertParams{})
				require.NoError(t, err)
				id, ok := result.Results[0].ContactID.Get()
				require.True(t, ok, "ordinary Contact upsert succeeded")
				return id
			}
			project := func() siteapi.SiteEventResource {
				verify(t, env, token, formPassword)
				return soleActivityEvent(t, env, destination, fixtures.ActivityDestinationID, "instance_activity.email_confirmed")
			}
			ordinary, proof := createContactsInOrder(order.ordinaryFirst, upsert, project)
			id := requireInternalContact(t, destination, fixtures.ActivityDestinationID, &proof)

			upserted := upsert()
			assert.Equal(t, ordinary, upserted)
			assert.NotEqual(t, id, siteapi.EntityID(upserted))
			deleteActivityUser(t, env, address)
			assertActivityErased(t, env, destination, fixtures.ActivityDestinationID, &proof)

			preserved, err := destination.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
				WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID), ContactID: siteapi.EntityID(upserted),
			})
			require.NoError(t, err)
			assert.Equal(t, ordinaryAddress, preserved.Email)
			assert.Equal(t, alias, preserved.SubjectID.Or(""))
		})
	}
}

func createContactsInOrder(ordinaryFirst bool, upsert func() externalapi.EntityID, project func() siteapi.SiteEventResource) (externalapi.EntityID, siteapi.SiteEventResource) {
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
	destination := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	const address = "instance-user-with-events@example.com"
	token := signUpLink(t, env, "Instance User", address)
	verify(t, env, token, formPassword)
	proof := soleActivityEvent(t, env, destination, fixtures.ActivityDestinationID, "instance_activity.email_confirmed")
	id, linked := proof.ContactID.Get()
	require.True(t, linked)

	const fieldAction = "contact.field_changed"
	before := env.ActivityEvents(t, destination, fixtures.ActivityDestinationID, fieldAction)
	// test writes: the Contact update puts an ordinary contact.field_changed Event on the Internal Contact this very sign-up projects; no fixture row can name a Contact the test itself creates, and the erasure of that Event with the User is what is asserted
	_, err := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite)).ContactsUpdate(t.Context(), &externalapi.UpdateContactInput{

		CustomFields: externalapi.NewOptNilJSONObject(externalapi.JSONObject{"plan": jx.Raw(`"private value"`)}),
	}, externalapi.ContactsUpdateParams{ContactID: externalapi.EntityID(id), IfMatch: testhelper.ETag(env.ContactRevision(t.Context(), t, testhelper.Key(id)))})
	require.NoError(t, err)
	recorded, err := destination.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID), Action: siteapi.NewOptString(fieldAction), ContactID: siteapi.NewOptEntityID(id),
	})
	require.NoError(t, err)
	require.NotEmpty(t, recorded.Items)

	deleteActivityUser(t, env, address)
	assertActivityErased(t, env, destination, fixtures.ActivityDestinationID, &proof)
	after := env.ActivityEvents(t, destination, fixtures.ActivityDestinationID, fieldAction)
	assert.Equal(t, before, after)
}

func deleteActivityUser(t *testing.T, env *testhelper.TestEnv, address string) {
	t.Helper()
	owner := env.SiteActor(t, address)
	err := deleteUser(t, env, owner, &deleteUserInput{
		Email: address, CurrentPassword: siteapi.NewOptString(formPassword),
	})
	require.NoError(t, err)
}

// assertActivityErased asserts that the Event's Internal Contact is gone and its activity Events
// with it (ADR 0231): the Instance's record of a User is erased as any Contact is.
func assertActivityErased(t *testing.T, env *testhelper.TestEnv, reader *siteapi.Client, workspaceID int64, before *siteapi.SiteEventResource) {
	t.Helper()
	id, linked := before.ContactID.Get()
	require.True(t, linked)
	_, err := reader.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](workspaceID), ContactID: id,
	})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	left := env.ActivityEvents(t, reader, workspaceID, before.Action)
	assert.Empty(t, left, "the Contact's activity Events go with it")
}

func TestContactErasureDeletesTheInstanceActivityFacts(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	_, err := reader.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Tracked Workspace"})
	require.NoError(t, err)
	created := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, "instance_activity.workspace_created")
	id, linked := created.ContactID.Get()
	require.True(t, linked)

	err = reader.SiteContactsDelete(t.Context(), siteapi.SiteContactsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.ActivityDestinationID), ContactID: id})
	require.NoError(t, err)
	assertActivityErased(t, env, reader, fixtures.ActivityDestinationID, &created)
}

func TestAUserWithAnInternalContactIsNotDeletedBeforeItsErasure(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const address = "unerased-activity@example.com"
	signUpLink(t, env, "Unerased User", address)
	usr := userByEmail(t, env, address)
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})

	// The foreign key of the Internal Contact refuses the User's deletion; only the Erasure that
	// comes first lets it through.
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: the deletion is what the test checks, the database refuses it while the Internal Contact stands
		return tx.User.DeleteOneID(usr.ID).Exec(t.Context())
	})
	assert.True(t, ent.IsConstraintError(err), "the database refuses it: %v", err)
	assert.True(t, env.DB.User.Query().Where(user.ID(usr.ID)).ExistX(t.Context()))
}
