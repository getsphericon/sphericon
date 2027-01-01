package site_test

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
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
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/unverifieduserprune"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
)

// The Instance activity (ADR 0225, ADR 0231) is recorded by a job: a request publishes a fact, and the job writes it
// as an Event in the Activity Workspace, on the Internal Contact of the User who did it. Avery has an Internal
// Contact there, and in Larch and Alder, which the activity went to before.

// activityFact is one Event of the Instance activity: the User of its Internal Contact, 0 for none, and the address
// and subject id an Event of a customer's Contact would carry, which this one never has.
type activityFact struct {
	Action     string
	UserID     int64
	At         time.Time
	Properties map[string]any
	Address    string
}

// recordedActivity is what the Activity Workspace holds once the jobs of the Instance activity ran, oldest first.
func recordedActivity(t *testing.T, env *testhelper.TestEnv) []activityFact {
	t.Helper()
	env.PerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	return storedActivity(t, env)
}

// storedActivity is recordedActivity without working a job.
func storedActivity(t *testing.T, env *testhelper.TestEnv) []activityFact {
	t.Helper()
	recorded, err := env.Unscoped.Event.Query().
		Where(event.WorkspaceID(fixtures.ActivityDestinationID), event.ActionHasPrefix("instance_activity.")).
		WithContact().Order(ent.Asc(event.FieldID)).All(t.Context())
	require.NoError(t, err)
	return lo.Map(recorded, func(e *ent.Event, _ int) activityFact {
		fact := activityFact{Action: e.Action, At: e.OccurredAt.UTC(), Properties: e.Properties, Address: e.SubjectID + lo.FromPtr(e.Email).String()}
		if e.Edges.Contact != nil {
			fact.UserID = lo.FromPtr(e.Edges.Contact.UserID)
			fact.Address += lo.FromPtr(e.Edges.Contact.SubjectID) + lo.FromPtr(e.Edges.Contact.Email).String()
		}
		return fact
	})
}

// activityEnv is an Instance on a clock that stands at a whole second, the precision of an Event's time.
func activityEnv(t *testing.T) (*testhelper.TestEnv, *testhelper.Clock) {
	t.Helper()
	clock := testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	return testhelper.Setup(t, testhelper.WithClock(clock.Now)), clock
}

// internalContactsOf are the Internal Contacts of a User, in every Workspace.
func internalContactsOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Contact.Query().Where(contact.UserID(userID)).Order(ent.Asc(contact.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// leftOfEvents are those of the Events that are still stored.
func leftOfEvents(t *testing.T, env *testhelper.TestEnv, eventIDs ...int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Event.Query().Where(event.IDIn(eventIDs...)).Order(ent.Asc(event.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

func TestSiteEventsListShowsTheInstanceActivityWithoutTheUsersAddress(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteEventsListParams{
		WorkspaceID: eid(fixtures.LarchID), Action: siteapi.NewOptString("instance_activity.signup_started"),
		ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactActivityAveryLarchID)),
	}

	list, err := lea.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(list.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.EventActivityAveryStartedID)}, ids)
	started := list.Items[0]
	assert.Empty(t, started.SubjectID)
	assert.True(t, started.Email.IsNull())
	assert.True(t, started.EmailSubject.IsNull())
}

func TestSiteSegmentsPreviewCountsByAnInstanceActivity(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	condition := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"instanceActivity","action":"instance_activity.signup_started"},"operator":"atLeast","times":1}]}`)
	form := &siteapi.SitePreviewSegmentInput{Condition: siteapi.NewOptSegmentConditionInput(condition)}

	count, err := lea.SiteSegmentsPreview(t.Context(), form, siteapi.SiteSegmentsPreviewParams{WorkspaceID: eid(fixtures.LarchID)})

	require.NoError(t, err)
	assert.Equal(t, int32(2), count.Count)
}

func TestInstanceActivityRecordsTheStartOfASignUp(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakePeopleSignUpForm(gofakeit.New(1))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	usr := userByEmail(t, env, string(form.Email))
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{Action: "instance_activity.signup_started", UserID: usr.ID, At: usr.CreatedAt.UTC()}}, recorded)
	made, err := env.Unscoped.Contact.Query().Where(contact.UserID(usr.ID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, createdvia.Instance, made.CreatedVia)
}

// A Sign-up starts once for a User: asking for the mail again starts nothing.
func TestInstanceActivityRecordsNoSecondStartOfASignUp(t *testing.T) {
	for name, ask := range map[string]func(context.Context, *siteapi.Client) error{
		"for a repeated Sign-up": func(ctx context.Context, anonymous *siteapi.Client) error {
			form := fakePeopleSignUpForm(gofakeit.New(1))
			form.Email = fixtures.FreshUnverifiedUserEmail
			_, err := anonymous.SiteAuthSignUpsCreate(ctx, form)
			return err
		},
		"for a resend": func(ctx context.Context, anonymous *siteapi.Client) error {
			_, err := anonymous.SiteAuthVerificationEmailsCreate(ctx, &siteapi.SiteResendVerificationInput{Email: fixtures.FreshUnverifiedUserEmail})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			// test writes: the request is the operation under test: it asks for the mail of a Sign-up already started
			err := ask(t.Context(), env.SiteAnonymous(t))

			require.NoError(t, err)
			mail := env.SystemMail.Messages()
			recipients := testhelper.MailRecipients(mail)
			assert.Equal(t, []string{fixtures.FreshUnverifiedUserEmail}, recipients)
			recorded := recordedActivity(t, env)
			assert.Empty(t, recorded)
		})
	}
}

// The start of a Sign-up is a fact of the User's creation, not of the mail asked for after it: a
// request for the link that never reaches the bus loses nothing.
func TestInstanceActivityRecordsSignUpStartWithoutTheLinkRequest(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: CreateUnverified is the operation under test: the start of a Sign-up is a fact of the User's creation
	_, err := testhelper.Module[*users.Module](env).CreateUnverified(t.Context(), users.NewUser{Name: "Lost Link", Email: "lost-link@example.com", PasswordHash: "hash"})

	require.NoError(t, err)
	usr := userByEmail(t, env, "lost-link@example.com")
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{Action: "instance_activity.signup_started", UserID: usr.ID, At: usr.CreatedAt.UTC()}}, recorded)
}

func TestInstanceActivityRecordsTheProofOfAnAddress(t *testing.T) {
	env, clock := activityEnv(t)
	form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, fixtures.FreshUnverifiedUserID))

	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{Action: "instance_activity.email_confirmed", UserID: fixtures.FreshUnverifiedUserID, At: clock.Now()}}, recorded)
}

// Another Workspace's fact joins the Internal Contact Avery has in the Activity Workspace already.
func TestInstanceActivityRecordsTheWorkspaceAUserCreates(t *testing.T) {
	env := testhelper.Setup(t)
	avery := env.SiteActor(t, fixtures.ActivityAveryEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	form.OrganizationName = siteapi.NewOptName("Avery Works")

	created, err := avery.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.workspace_created", UserID: fixtures.ActivityAveryID, At: stored.CreatedAt.UTC(),
		Properties: map[string]any{"sourceWorkspaceId": string(created.ID)},
	}}, recorded)
	contacts := internalContactsOf(t, env, fixtures.ActivityAveryID)
	assert.Equal(t, []int64{fixtures.ContactActivityAveryID, fixtures.ContactActivityAveryLarchID, fixtures.ContactActivityAveryAlderID}, contacts)
}

// The Activity Workspace has an ordinary Contact whose subject id is Grace's id: the fact is not that Contact's.
func TestInstanceActivityRecordsTheFirstWorkspaceBesideAnOrdinaryContactOfTheSameId(t *testing.T) {
	env := testhelper.Setup(t)
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)

	first, err := grace.SiteFirstOrganizationCreate(t.Context(), fakeOrganizationNameForm(gofakeit.New(1)))

	require.NoError(t, err)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), testhelper.Key(first.WorkspaceID))
	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.workspace_created", UserID: fixtures.UnnamedGraceID, At: stored.CreatedAt.UTC(),
		Properties: map[string]any{"sourceWorkspaceId": string(first.WorkspaceID)},
	}}, recorded)
	ordinary, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactActivityGraceAliasID)
	require.NoError(t, err)
	assert.Nil(t, ordinary.UserID)
	assert.Equal(t, fixtures.ContactActivityGraceAliasEmail, ordinary.Email.String())
}

// Nor does a customer's upsert by that subject id reach the Internal Contact.
func TestContactsBatchUpsertByAUsersIdReachesTheOrdinaryContact(t *testing.T) {
	env := testhelper.Setup(t)
	larch := env.ExternalWithToken(t, credentials.APIToken.Value(fixtures.LarchWriterTokenPrefix, fixtures.LarchWriterTokenSecret))
	form := &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{
		SubjectID: externalapi.NewOptNilString(strconv.FormatInt(fixtures.ActivityAveryID, 10)),
		FirstName: externalapi.NewOptNilContactName("Ordinary"),
	}}}

	// test writes: the upsert is the operation under test: which Contact it reaches is asserted
	result, err := larch.ContactsBatchUpsert(t.Context(), form, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	reached := lo.Map(result.Results, func(r externalapi.ContactBatchItemResult, _ int) externalapi.EntityID { return r.ContactID.Value })
	assert.Equal(t, []externalapi.EntityID{testhelper.EID[externalapi.EntityID](fixtures.ContactLarchOrdinaryID)}, reached)
}

// A member of the Activity Workspace named the client event ids of Uma's proof before it happened
// (fixtures/events.yml), as the external API lets them: the fact is still recorded, since the Instance's ids are not
// theirs.
func TestAClientEventIdOfTheActivityWorkspaceDoesNotPreemptAFact(t *testing.T) {
	env, clock := activityEnv(t)

	err := env.Bus.Publish(t.Context(), &identityevents.UserEmailConfirmed{UserID: fixtures.ActivityUnverifiedUmaID, OccurredAt: clock.Now()})

	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{Action: "instance_activity.email_confirmed", UserID: fixtures.ActivityUnverifiedUmaID, At: clock.Now()}}, recorded)
}

func TestARepeatedDeliveryOfAFactAddsNoCopy(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)

	for name, tc := range map[string]struct {
		action string
		fact   events.DomainEvent
	}{
		"of a start":     {"signup_started", &identityevents.UserSignUpStarted{UserID: fixtures.ActivityAveryID, OccurredAt: now}},
		"of a proof":     {"email_confirmed", &identityevents.UserEmailConfirmed{UserID: fixtures.ActivityAveryID, OccurredAt: now}},
		"of a Workspace": {"workspace_created", &identityevents.WorkspaceCreated{UserID: fixtures.ActivityAveryID, WorkspaceID: fixtures.LarchID, OccurredAt: now}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			err := env.Bus.Publish(t.Context(), tc.fact)
			require.NoError(t, err)
			once := recordedActivity(t, env)
			actions := lo.Map(once, func(f activityFact, _ int) string { return f.Action })
			require.Equal(t, []string{"instance_activity." + tc.action}, actions)

			env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
			again := recordedActivity(t, env)

			assert.Equal(t, once, again)
		})
	}
}

// The fact is an occurrence of its own job: a failure of it undoes nothing of the verification, and its next attempt
// records it.
func TestAFailingInstanceActivityJobDoesNotUndoVerificationAndIsRetried(t *testing.T) {
	env, clock := activityEnv(t)
	failing := true
	env.DB.Use(hook.If(hook.FixedError(errors.New("failed to write proof Event")), func(_ context.Context, m ent.Mutation) bool {
		return failing && m.Type() == ent.TypeEvent
	}))
	form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, fixtures.FreshUnverifiedUserID))

	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	missed := storedActivity(t, env)
	assert.Empty(t, missed)
	stored := env.User(t, fixtures.FreshUnverifiedUserID)
	assert.NotNil(t, stored.EmailVerifiedAt)
	failing = false
	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{Action: "instance_activity.email_confirmed", UserID: fixtures.FreshUnverifiedUserID, At: clock.Now()}}, recorded)
}

// The Instance's record of a User is erased as any Contact is (ADR 0231), with everything on their Internal Contacts,
// in every Workspace the activity went to. An ordinary Contact stays, one whose subject id is the User's id included.
func TestSiteUserDeleteMeErasesTheInstanceActivityInEveryWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	avery := env.SiteActorProven(t, fixtures.ActivityAveryEmail)

	_, err := avery.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	contacts := internalContactsOf(t, env, fixtures.ActivityAveryID)
	assert.Empty(t, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryStartedID, fixtures.EventActivityAveryFieldChangedID, fixtures.EventActivityAveryConfirmedID, fixtures.EventActivityUmaStartedID, fixtures.EventLarchOrdinaryID)
	assert.Equal(t, []int64{fixtures.EventActivityUmaStartedID, fixtures.EventLarchOrdinaryID}, left)
	ordinary, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactLarchOrdinaryID)
	require.NoError(t, err)
	assert.Equal(t, fixtures.ContactLarchOrdinaryEmail, ordinary.Email.String())
	assert.Equal(t, strconv.FormatInt(fixtures.ActivityAveryID, 10), lo.FromPtr(ordinary.SubjectID))
}

// A fact that comes late, when its User is gone: what they did in a Workspace is recorded with no Contact, and what
// is about them alone is dropped.
func TestInstanceActivityOfAUserAlreadyDeleted(t *testing.T) {
	const gone = 4309999
	now := time.Now().UTC().Truncate(time.Second)

	for name, tc := range map[string]struct {
		fact     events.DomainEvent
		recorded []activityFact
	}{
		"in a Workspace": {
			&orchestrationevents.BroadcastCreated{WorkspaceID: fixtures.LarchID, BroadcastID: 1, UserID: gone, OccurredAt: now},
			[]activityFact{{Action: "instance_activity.broadcast_created", At: now, Properties: map[string]any{"sourceWorkspaceId": strconv.FormatInt(fixtures.LarchID, 10), "broadcastId": "1"}}},
		},
		"of themselves": {&identityevents.UserSignUpStarted{UserID: gone, OccurredAt: now}, []activityFact{}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := env.Bus.Publish(t.Context(), tc.fact)

			require.NoError(t, err)
			recorded := recordedActivity(t, env)
			assert.Equal(t, tc.recorded, recorded)
		})
	}
}

func TestPruningUnverifiedUsersErasesTheirInstanceActivity(t *testing.T) {
	env, clock := activityEnv(t)
	clock.Advance(8 * 24 * time.Hour)

	// test writes: the prune is the operation under test: it erases the Instance activity of the unverified Users
	_, err := testhelper.Module[*unverifieduserprune.UseCase](env).Prune(t.Context(), 7*24*time.Hour, 1)

	require.NoError(t, err)
	contacts := internalContactsOf(t, env, fixtures.ActivityUnverifiedUmaID)
	assert.Empty(t, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryStartedID, fixtures.EventActivityUmaStartedID)
	assert.Equal(t, []int64{fixtures.EventActivityAveryStartedID}, left)
}

func TestSiteContactsDeleteOfAnInternalContactErasesItsInstanceActivity(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.LarchID), ContactID: eid(fixtures.ContactActivityAveryLarchID)}

	err := lea.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	contacts := internalContactsOf(t, env, fixtures.ActivityAveryID)
	assert.Equal(t, []int64{fixtures.ContactActivityAveryID, fixtures.ContactActivityAveryAlderID}, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryStartedID, fixtures.EventActivityAveryFieldChangedID, fixtures.EventActivityAveryConfirmedID)
	assert.Equal(t, []int64{fixtures.EventActivityAveryConfirmedID}, left)
}

// The foreign key of the Internal Contact refuses the User's deletion; only the Erasure that
// comes first lets it through.
func TestAUserWithAnInternalContactIsNotDeletedBeforeItsErasure(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: the deletion is what the test checks, the database refuses it while the Internal Contact stands
		return tx.User.DeleteOneID(fixtures.ActivityUnverifiedUmaID).Exec(t.Context())
	})

	refused := ent.IsConstraintError(err)
	assert.True(t, refused, "the database refuses it: %v", err)
	stands, err := env.DB.User.Query().Where(user.ID(fixtures.ActivityUnverifiedUmaID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, stands)
}
