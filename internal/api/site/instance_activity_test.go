package site_test

import (
	"context"
	"errors"
	"fmt"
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
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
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
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
)

// The Instance activity (ADR 0225, ADR 0231) is recorded by a job: a request publishes a fact, and the job writes it
// as an Event in the Activity Workspace, on the ordinary Contact of the User who did it. Avery has a Contact
// there, and in Larch and Alder, which the activity went to before.

// activityFact is one Event of the Instance activity: the User of its Contact, 0 for none, with that Contact's
// subject id and address, and the address and subject id the Event names itself, which none does.
type activityFact struct {
	Action     string
	UserID     int64
	SubjectID  string
	Email      string
	At         time.Time
	Properties map[string]any
	Address    string
}

// userSubjectID is the subject_id of a User's Contact (ADR 0231), none for no User.
func userSubjectID(userID int64) string {
	if userID == 0 {
		return ""
	}
	return "user:" + strconv.FormatInt(userID, 10)
}

// userContact is the Contact of the Workspace that refers to the User.
func userContact(t *testing.T, env *testhelper.TestEnv, workspaceID, userID int64) *ent.Contact {
	t.Helper()
	found, err := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(workspaceID), contact.UserID(userID)).Only(t.Context())
	require.NoError(t, err)
	return found
}

func storedContact(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Contact {
	t.Helper()
	found, err := env.Unscoped.Contact.Get(t.Context(), id)
	require.NoError(t, err)
	return found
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
			fact.SubjectID = lo.FromPtr(e.Edges.Contact.SubjectID)
			fact.Email = lo.FromPtr(e.Edges.Contact.Email).String()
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

// contactsOfUser are the Contacts of a User, in every Workspace.
func contactsOfUser(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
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
		WorkspaceID: eid(fixtures.LarchID), Action: siteapi.NewOptString("instance_activity.automation_created"),
		ContactID: siteapi.NewOptEntityID(eid(fixtures.ContactActivityAveryLarchID)),
	}

	list, err := lea.SiteEventsList(t.Context(), params)

	require.NoError(t, err)
	ids := lo.Map(list.Items, func(e siteapi.SiteEventResource, _ int) siteapi.EntityID { return e.ID })
	require.Equal(t, []siteapi.EntityID{eid(fixtures.EventActivityAveryAutomationID)}, ids)
	listed := list.Items[0]
	assert.Empty(t, listed.SubjectID)
	assert.True(t, listed.Email.IsNull())
	assert.True(t, listed.EmailSubject.IsNull())
}

func TestSiteSegmentsPreviewCountsByAnInstanceActivity(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	condition := testhelper.ConditionInput[siteapi.SegmentConditionInput](t, `{"kind":"group","combinator":"and","entries":[{"kind":"event","selection":{"kind":"instanceActivity","action":"instance_activity.automation_created"},"operator":"atLeast","times":1}]}`)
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
	assert.Equal(t, []activityFact{{Action: "instance_activity.signup_started", At: usr.CreatedAt.UTC()}}, recorded)
	made := contactsOfUser(t, env, usr.ID)
	assert.Empty(t, made, "a Sign-up not completed has no Contact")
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
	assert.Equal(t, []activityFact{{Action: "instance_activity.signup_started", At: usr.CreatedAt.UTC()}}, recorded)
}

func TestInstanceActivityRecordsTheProofOfAnAddress(t *testing.T) {
	env, clock := activityEnv(t)
	form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, fixtures.FreshUnverifiedUserID))

	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{freshProof(clock.Now())}, recorded, "a fact about the User alone names no Workspace and no Organization")
	made := userContact(t, env, fixtures.ActivityDestinationID, fixtures.FreshUnverifiedUserID)
	assert.Equal(t, new(emailverifiedvia.Server), made.EmailVerifiedVia)
	assert.Equal(t, new(fixtures.FreshUnverifiedUserName), made.FirstName)
	assert.Equal(t, createdvia.DataSource, made.CreatedVia)
}

// freshProof is the proof of the address of the fixtures' fresh Unverified User, recorded at at.
func freshProof(at time.Time) activityFact {
	return activityFact{
		Action: "instance_activity.email_confirmed", UserID: fixtures.FreshUnverifiedUserID,
		SubjectID: userSubjectID(fixtures.FreshUnverifiedUserID), Email: fixtures.FreshUnverifiedUserEmail, At: at,
	}
}

// Another Workspace's fact joins the Contact Avery has in the Activity Workspace already.
func TestInstanceActivityRecordsTheWorkspaceAUserCreates(t *testing.T) {
	env := testhelper.Setup(t)
	avery := env.SiteActor(t, fixtures.ActivityAveryEmail)
	form := fakeWorkspaceForm(gofakeit.New(1))
	form.OrganizationName = siteapi.NewOptName("Avery Works")

	created, err := avery.SiteWorkspacesCreate(t.Context(), form)

	require.NoError(t, err)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), testhelper.Key(created.ID))
	require.NoError(t, err)
	source := sourceOf(t, stored)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.workspace_created", UserID: fixtures.ActivityAveryID,
		SubjectID: userSubjectID(fixtures.ActivityAveryID), Email: fixtures.ActivityAveryEmail, At: stored.CreatedAt.UTC(),
		Properties: source,
	}}, recorded)
	contacts := contactsOfUser(t, env, fixtures.ActivityAveryID)
	assert.Equal(t, []int64{fixtures.ContactActivityAveryID, fixtures.ContactActivityAveryLarchID, fixtures.ContactActivityAveryAlderID}, contacts)
}

// sourceOf are the properties that name the Workspace a fact came from and its Organization.
func sourceOf(t *testing.T, ws *ent.Workspace) map[string]any {
	t.Helper()
	require.NotNil(t, ws.OrganizationID)
	return map[string]any{
		"sourceWorkspaceId":    strconv.FormatInt(ws.ID, 10),
		"sourceOrganizationId": strconv.FormatInt(*ws.OrganizationID, 10),
	}
}

func deleteWorkspace(t *testing.T, c *siteapi.Client, id int64) {
	t.Helper()
	// test writes: the deletion after the fact is what the fact must not read
	_, err := c.SiteWorkspacesDelete(t.Context(), siteapi.SiteWorkspacesDeleteParams{WorkspaceID: eid(id)})
	require.NoError(t, err)
}

// The property cannot be added to a past Event, so it is the Organization of the time of the fact.
// request sequence: the deletion of the Workspace after its creation is what the fact must not read.
func TestInstanceActivityNamesTheOrganizationOfTheTimeOfTheFact(t *testing.T) {
	for _, later := range []struct {
		name  string
		apply func(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client, workspaceID int64)
	}{
		{"the Workspace moves", func(t *testing.T, env *testhelper.TestEnv, _ *siteapi.Client, workspaceID int64) {
			t.Helper()
			err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
				// test writes: no operation moves a Workspace between Organizations: the row is changed to show the fact does not read it later
				return tx.Workspace.UpdateOneID(workspaceID).SetOrganizationID(fixtures.GlobexOrganizationID).Exec(t.Context())
			})
			require.NoError(t, err)
		}},
		{"the Workspace is deleted", func(t *testing.T, _ *testhelper.TestEnv, owner *siteapi.Client, workspaceID int64) {
			t.Helper()
			deleteWorkspace(t, owner, workspaceID)
		}},
	} {
		t.Run(later.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
			// test writes: the creation is the fact under test
			created, err := owner.SiteWorkspacesCreate(t.Context(), &siteapi.SiteCreateWorkspaceInput{Name: "Short Lived"})
			require.NoError(t, err)

			later.apply(t, env, owner, testhelper.Key(created.ID))

			recorded := recordedActivity(t, env)
			properties := lo.Map(recorded, func(f activityFact, _ int) map[string]any { return f.Properties })
			assert.Equal(t, []map[string]any{{
				"sourceWorkspaceId": string(created.ID), "sourceOrganizationId": string(eid(fixtures.AcmeOrganizationID)),
			}}, properties)
		})
	}
}

// The Activity Workspace has an ordinary Contact whose subject id is Grace's id: the fact is not that Contact's.
func TestInstanceActivityRecordsTheFirstWorkspaceBesideAnOrdinaryContactOfTheSameId(t *testing.T) {
	env := testhelper.Setup(t)
	grace := env.SiteActor(t, fixtures.UnnamedGraceEmail)

	first, err := grace.SiteFirstOrganizationCreate(t.Context(), fakeOrganizationNameForm(gofakeit.New(1)))

	require.NoError(t, err)
	stored, err := env.Unscoped.Workspace.Get(t.Context(), testhelper.Key(first.WorkspaceID))
	require.NoError(t, err)
	source := sourceOf(t, stored)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.workspace_created", UserID: fixtures.UnnamedGraceID,
		SubjectID: userSubjectID(fixtures.UnnamedGraceID), At: stored.CreatedAt.UTC(),
		Properties: source,
	}}, recorded)
	ordinary, err := env.Unscoped.Contact.Get(t.Context(), fixtures.ContactActivityGraceAliasID)
	require.NoError(t, err)
	assert.Nil(t, ordinary.UserID)
	assert.Equal(t, fixtures.ContactActivityGraceAliasEmail, ordinary.Email.String())
}

// Nor does a customer's upsert by that subject id reach the User's Contact.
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

// The other order: the User's Contact was there first, and the customer's id makes an ordinary one beside it.
func TestContactsBatchUpsertByAUsersIdCreatesAnOrdinaryContactBesideTheUsers(t *testing.T) {
	env := testhelper.Setup(t)
	external := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.ActivityDestinationID, apitokens.ScopeContactsWrite))
	before := storedContact(t, env, fixtures.ContactActivityAveryID)
	alias := strconv.FormatInt(fixtures.ActivityAveryID, 10)
	form := &externalapi.UpsertContactsInput{Contacts: []externalapi.UpsertContactInput{{SubjectID: externalapi.NewOptNilString(alias)}}}

	// test writes: the upsert is the operation under test: which Contact it reaches is asserted
	result, err := external.ContactsBatchUpsert(t.Context(), form, externalapi.ContactsBatchUpsertParams{})

	require.NoError(t, err)
	require.NotEmpty(t, result.Results)
	made := storedContact(t, env, testhelper.Key(result.Results[0].ContactID.Value))
	assert.NotEqual(t, int64(fixtures.ContactActivityAveryID), made.ID)
	assert.Equal(t, new(alias), made.SubjectID)
	assert.Nil(t, made.UserID)
	after := storedContact(t, env, fixtures.ContactActivityAveryID)
	assert.Equal(t, before.String(), after.String())
}

// A member of the Activity Workspace named the client event ids of Uma's proof before it happened
// (fixtures/events.yml), as the external API lets them: the fact is still recorded, since the Instance's ids are not
// theirs.
func TestAClientEventIdOfTheActivityWorkspaceDoesNotPreemptAFact(t *testing.T) {
	env, clock := activityEnv(t)

	err := env.Bus.Publish(t.Context(), &identityevents.UserEmailConfirmed{UserID: fixtures.ActivityUnverifiedUmaID, OccurredAt: clock.Now()})

	require.NoError(t, err)
	recorded := recordedActivity(t, env)
	assert.Equal(t, []activityFact{{
		Action: "instance_activity.email_confirmed", UserID: fixtures.ActivityUnverifiedUmaID,
		SubjectID: userSubjectID(fixtures.ActivityUnverifiedUmaID), At: clock.Now(),
	}}, recorded)
}

// The jobs of the proof and of the Workspace the User then created both fail first: whichever is retried first makes
// the Contact, and the other joins it.
func TestARetriedWorkspaceFactLandsOnTheContactOfTheProof(t *testing.T) {
	env, clock := activityEnv(t)
	failing := true
	env.DB.Use(hook.If(hook.FixedError(errors.New("failed to write the Event")), func(_ context.Context, m ent.Mutation) bool {
		return failing && m.Type() == ent.TypeEvent
	}))
	proveSignUp(t, env, fixtures.FreshUnverifiedUserID)
	err := env.Bus.Publish(t.Context(), &identityevents.WorkspaceCreated{UserID: fixtures.FreshUnverifiedUserID, WorkspaceID: fixtures.LarchID, OccurredAt: clock.Now()})
	require.NoError(t, err)
	env.TryPerformEnqueuedJobs(t, jobs.InstanceActivityEventArgs{})
	missed := storedActivity(t, env)
	require.Empty(t, missed)

	failing = false
	env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
	recorded := recordedActivity(t, env)

	actions := lo.Map(recorded, func(f activityFact, _ int) string { return f.Action })
	assert.ElementsMatch(t, []string{"instance_activity.email_confirmed", "instance_activity.workspace_created"}, actions)
	id := userContact(t, env, fixtures.ActivityDestinationID, fixtures.FreshUnverifiedUserID).ID
	contacts := activityContactOfEvents(t, env)
	assert.Equal(t, []int64{id, id}, contacts)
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
			contacts := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.ActivityDestinationID)).Order(ent.Asc(contact.FieldID)).AllX(t.Context())

			env.RetryJobs(t, jobs.InstanceActivityEventArgs{})
			again := recordedActivity(t, env)

			assert.Equal(t, once, again)
			redelivered := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(fixtures.ActivityDestinationID)).Order(ent.Asc(contact.FieldID)).AllX(t.Context())
			assert.Equal(t, fmt.Sprint(contacts), fmt.Sprint(redelivered), "no Contact is added or changed")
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
	assert.Equal(t, []activityFact{freshProof(clock.Now())}, recorded)
}

// The Instance's record of a User is erased as any Contact is (ADR 0231), with everything on their Contacts,
// in every Workspace the activity went to. An ordinary Contact stays, one whose subject id is the User's id included.
func TestSiteUserDeleteMeErasesTheInstanceActivityInEveryWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	avery := env.SiteActorProven(t, fixtures.ActivityAveryEmail)

	_, err := avery.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	contacts := contactsOfUser(t, env, fixtures.ActivityAveryID)
	assert.Empty(t, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryAutomationID, fixtures.EventActivityAveryFieldChangedID, fixtures.EventActivityAveryConfirmedID, fixtures.EventActivityUmaAutomationID, fixtures.EventLarchOrdinaryID)
	assert.Equal(t, []int64{fixtures.EventActivityUmaAutomationID, fixtures.EventLarchOrdinaryID}, left)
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
			&orchestrationevents.BroadcastCreated{WorkspaceID: fixtures.LarchID, OrganizationID: fixtures.LarchOrganizationID, BroadcastID: 1, UserID: gone, OccurredAt: now},
			[]activityFact{{Action: "instance_activity.broadcast_created", At: now, Properties: map[string]any{"sourceWorkspaceId": strconv.FormatInt(fixtures.LarchID, 10), "sourceOrganizationId": strconv.FormatInt(fixtures.LarchOrganizationID, 10), "broadcastId": "1"}}},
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
	contacts := contactsOfUser(t, env, fixtures.ActivityUnverifiedUmaID)
	assert.Empty(t, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryAutomationID, fixtures.EventActivityUmaAutomationID)
	assert.Equal(t, []int64{fixtures.EventActivityAveryAutomationID}, left)
}

func TestSiteContactsDeleteOfAUsersContactErasesItsInstanceActivity(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteContactsDeleteParams{WorkspaceID: eid(fixtures.LarchID), ContactID: eid(fixtures.ContactActivityAveryLarchID)}

	err := lea.SiteContactsDelete(t.Context(), params)

	require.NoError(t, err)
	contacts := contactsOfUser(t, env, fixtures.ActivityAveryID)
	assert.Equal(t, []int64{fixtures.ContactActivityAveryID, fixtures.ContactActivityAveryAlderID}, contacts)
	left := leftOfEvents(t, env, fixtures.EventActivityAveryAutomationID, fixtures.EventActivityAveryFieldChangedID, fixtures.EventActivityAveryConfirmedID)
	assert.Equal(t, []int64{fixtures.EventActivityAveryConfirmedID}, left)
}

// The foreign key of the User's Contact refuses the User's deletion; only the Erasure that
// comes first lets it through.
func TestAUserWithAContactIsNotDeletedBeforeItsErasure(t *testing.T) {
	env := testhelper.Setup(t)

	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: the deletion is what the test checks, the database refuses it while the Contact stands
		return tx.User.DeleteOneID(fixtures.ActivityUnverifiedUmaID).Exec(t.Context())
	})

	refused := ent.IsConstraintError(err)
	assert.True(t, refused, "the database refuses it: %v", err)
	stands, err := env.DB.User.Query().Where(user.ID(fixtures.ActivityUnverifiedUmaID)).Exist(t.Context())
	require.NoError(t, err)
	assert.True(t, stands)
}
