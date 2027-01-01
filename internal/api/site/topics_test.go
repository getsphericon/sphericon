package site_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/topic"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

func createTopic(t *testing.T, c *siteapi.Client, name string) (*siteapi.SiteCreatedTopic, error) {
	t.Helper()
	// test writes: the callers check the Topic this creates, or the refusal of its name
	return c.SiteTopicsCreate(t.Context(), &siteapi.SiteCreateTopicInput{Name: siteapi.Name(name)},
		siteapi.SiteTopicsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
}

func topicParams(id int64) siteapi.SiteTopicsUpdateParams {
	return siteapi.SiteTopicsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), TopicID: idStr(id)}
}

// Any Member manages the Topics. The name is stored without the spaces around it.
func TestSiteTopicsCreate(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := siteapi.SiteTopicsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTopicForm(gofakeit.New(1))
	form.Name = "  Receipts  "

	created, err := mary.SiteTopicsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Topic.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, "Receipts", stored.Name)
	assert.Equal(t, int64(fixtures.AcmeID), stored.WorkspaceID)
	assert.Empty(t, stored.ArchivedAt)
}

func TestSiteTopicsUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	params := topicParams(fixtures.TopicPromotionsID)
	form := fakeTopicForm(gofakeit.New(1))
	form.Name = "  Receipts and invoices  "

	err := mary.SiteTopicsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Topic.GetX(t.Context(), fixtures.TopicPromotionsID)
	assert.Equal(t, "Receipts and invoices", stored.Name)
}

// The name an archived Topic holds is free.
func TestSiteTopicsCreateTakesTheNameOfAnArchivedTopic(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTopicsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTopicForm(gofakeit.New(1))
	form.Name = fixtures.TopicArchivedName

	created, err := john.SiteTopicsCreate(t.Context(), form, params)

	require.NoError(t, err)
	stored := env.Unscoped.Topic.GetX(t.Context(), testhelper.Key(created.ID))
	assert.Equal(t, fixtures.TopicArchivedName, stored.Name)
}

// A Topic is unique by name among those not archived: the refusal names the name.
func TestSiteTopicsCreateRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteTopicsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewTopicForm(gofakeit.New(1))
	form.Name = fixtures.TopicPromotionsName

	_, err := john.SiteTopicsCreate(t.Context(), form, params)

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Fields["name"], fixtures.TopicPromotionsName)
	named := env.Unscoped.Topic.Query().Where(topic.WorkspaceID(fixtures.AcmeID), topic.Name(fixtures.TopicPromotionsName)).IDsX(t.Context())
	assert.Equal(t, []int64{fixtures.TopicPromotionsID}, named)
}

func TestSiteTopicsUpdateRefusesATakenName(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := topicParams(fixtures.TopicProductUpdatesID)
	form := fakeTopicForm(gofakeit.New(1))
	form.Name = fixtures.TopicPromotionsName

	err := john.SiteTopicsUpdate(t.Context(), form, params)

	conflict := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Contains(t, conflict.Fields["name"], fixtures.TopicPromotionsName)
	stored := env.Unscoped.Topic.GetX(t.Context(), fixtures.TopicProductUpdatesID)
	assert.Equal(t, fixtures.TopicProductUpdatesName, stored.Name)
}

// An archived Topic is read-only until it is restored (ADR 0100).
func TestSiteTopicsUpdateRefusesAnArchivedTopic(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := topicParams(fixtures.TopicArchivedID)
	form := fakeTopicForm(gofakeit.New(1))

	err := john.SiteTopicsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := env.Unscoped.Topic.GetX(t.Context(), fixtures.TopicArchivedID)
	assert.Equal(t, fixtures.TopicArchivedName, stored.Name)
}

// Another Workspace's Topic is not found, however it is reached.
func TestSiteTopicsOfAnotherWorkspaceAreNotFound(t *testing.T) {
	params := topicParams(fixtures.TopicGlobexID)
	for name, send := range map[string]func(ctx context.Context, john *siteapi.Client) error{
		"get": func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteTopicsGet(ctx, siteapi.SiteTopicsGetParams(params))
			return err
		},
		"update": func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsUpdate(ctx, fakeTopicForm(gofakeit.New(1)), params)
		},
		"archive": func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(params))
		},
		"unarchive": func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(params))
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			err := send(t.Context(), john)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			stored := env.Unscoped.Topic.GetX(t.Context(), fixtures.TopicGlobexID)
			assert.Equal(t, fixtures.TopicGlobexName, stored.Name)
			assert.Empty(t, stored.ArchivedAt)
		})
	}
}

// Each write is in the Audit log under the User that made it.
func TestSiteTopicWritesAreAudited(t *testing.T) {
	for name, tc := range map[string]struct {
		send   func(ctx context.Context, john *siteapi.Client) error
		action auditaction.Action
		target string
	}{
		"create": {func(ctx context.Context, john *siteapi.Client) error {
			_, err := john.SiteTopicsCreate(ctx, &siteapi.SiteCreateTopicInput{Name: "Receipts"}, siteapi.SiteTopicsCreateParams{WorkspaceID: eid(fixtures.AcmeID)})
			return err
		}, "topic.create", "Receipts"},
		"update": {func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsUpdate(ctx, &siteapi.SiteUpdateTopicInput{Name: "Invoices"}, topicParams(fixtures.TopicPromotionsID))
		}, "topic.update", "Invoices"},
		"archive": {func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsArchive(ctx, siteapi.SiteTopicsArchiveParams(topicParams(fixtures.TopicProductUpdatesID)))
		}, "topic.archive", fixtures.TopicProductUpdatesName},
		"unarchive": {func(ctx context.Context, john *siteapi.Client) error {
			return john.SiteTopicsUnarchive(ctx, siteapi.SiteTopicsUnarchiveParams(topicParams(fixtures.TopicArchivedID)))
		}, "topic.unarchive", fixtures.TopicArchivedName},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)

			err := tc.send(t.Context(), john)

			require.NoError(t, err)
			entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
			require.Equal(t, []auditaction.Action{tc.action}, auditActions(entries))
			assert.Equal(t, tc.target, entries[0].TargetName)
			assert.Equal(t, events.ActorUser, entries[0].Actor.Kind)
			assert.Equal(t, fixtures.OwnerJohnName, entries[0].Actor.Name)
		})
	}
}

// A draft whose Topic was archived since cannot be scheduled (ADR 0276): the refusal is the Topic's, and
// the draft stays a draft.
func TestSiteBroadcastsScheduleRefusesADraftOfAnArchivedTopic(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteBroadcastsScheduleParams{WorkspaceID: eid(fixtures.BcTopicID), BroadcastID: eid(fixtures.BroadcastBcTopicDraftArchivedTopicID)}
	form := &siteapi.SiteScheduleBroadcastInput{Revision: 1, Schedule: testhelper.SiteMoment(time.Now().Add(time.Hour))}

	_, err := owner.SiteBroadcastsSchedule(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "topicId")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastBcTopicDraftArchivedTopicID)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, siteapi.BroadcastSendState(stored.SendState))
}

func TestSiteBroadcastsSendRefusesADraftOfAnArchivedTopic(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.BcTopicOwnerEmail)
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: eid(fixtures.BcTopicID), BroadcastID: eid(fixtures.BroadcastBcTopicDraftArchivedTopicID)}
	form := &siteapi.RevisionInput{Revision: 1}

	_, err := owner.SiteBroadcastsSend(t.Context(), form, params)

	refusal := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refusal.Fields, "topicId")
	stored := env.Unscoped.Broadcast.GetX(t.Context(), fixtures.BroadcastBcTopicDraftArchivedTopicID)
	assert.Equal(t, siteapi.BroadcastSendStateDraft, siteapi.BroadcastSendState(stored.SendState))
}
