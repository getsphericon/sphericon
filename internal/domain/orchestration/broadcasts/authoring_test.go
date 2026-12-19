package broadcasts_test

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/telegramrenderbounds"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

func canceled() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

// failBroadcastReads makes every Broadcast query fail (writes are unaffected).
func failBroadcastReads(env *testhelper.TestEnv) {
	env.Unscoped.Broadcast.Intercept(ent.InterceptFunc(func(ent.Querier) ent.Querier {
		return ent.QuerierFunc(func(context.Context, ent.Query) (ent.Value, error) {
			return nil, errors.New("read refused")
		})
	}))
}

// listAllAcme reads every page of Acme's Broadcasts, newest first.
func listAllAcme(t *testing.T, env *testhelper.TestEnv) []*ent.Broadcast {
	t.Helper()
	m := testhelper.Module[*broadcasts.Module](env)
	var all []*ent.Broadcast
	for number, pages := 1, 1; number <= pages; number++ {
		page, err := m.List(t.Context(), env.DB.Scoped(fixtures.AcmeID), pagination.Params{Page: number, PageSize: 100}, broadcasts.ListFilter{})
		require.NoError(t, err)
		all = append(all, page.Items...)
		pages = page.TotalPages
	}
	return all
}

func TestListIsNewestFirstAndWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)

	ids := lo.Map(listAllAcme(t, env), func(b *ent.Broadcast, _ int) int64 {
		assert.EqualValues(t, fixtures.AcmeID, b.WorkspaceID)
		return b.ID
	})
	named := []int64{fixtures.BroadcastSentID, fixtures.BroadcastFailedID, fixtures.BroadcastSendingID, fixtures.BroadcastScheduledID, fixtures.BroadcastDraftID}
	listedNamed := lo.Filter(ids, func(id int64, _ int) bool { return lo.Contains(named, id) })
	assert.Equal(t, named, listedNamed, "newest first")
	assert.IsDecreasing(t, ids, "newest first")
}

func TestCreateReportsErrors(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: Create is the operation under test: its store fails and it reports the error.
	_, err := testhelper.Module[*broadcasts.Module](env).Create(canceled(), env.DB.Scoped(fixtures.AcmeID), broadcasts.CreateInput{})
	assert.Error(t, err)
}

func TestCreateMakesADraftWithTheGivenFields(t *testing.T) {
	env := testhelper.Setup(t)
	name, subject, from := "N", "S", "a@"+fixtures.SendingDomainVerifiedDomain
	doc := json.RawMessage(`[{"type":"paragraph","content":[{"type":"text","text":"Hello","styles":{}}]}]`)

	// test writes: Create is the operation under test: the draft it stores carries the given fields.
	b, err := testhelper.Module[*broadcasts.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID),
		broadcasts.CreateInput{Name: &name, Content: broadcasts.EmailContentInput{Subject: &subject, Doc: doc, FromEmail: &from}})
	require.NoError(t, err)
	assert.Equal(t, sendstate.SendStateDraft, b.SendState)
	assert.Equal(t, "N", b.Name)
	assert.Equal(t, channels.Email, b.Channel)
	assert.Equal(t, "S", *b.Subject)
	assert.Contains(t, *b.Body, "Hello", "the render of the document")
	assert.JSONEq(t, string(doc), string(b.Doc))
	require.NotNil(t, b.FromEmail)
	assert.Equal(t, from, b.FromEmail.String())
}

// A Broadcast takes its Channel from its content (ADR 0210): one created with none has no Channel
// to take, and is refused before anything is stored.
func TestCreateRefusesABroadcastWithNoContent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	name := "No content yet"

	// test writes: Create is the operation under test: it refuses content-less input before storing anything.
	_, err := testhelper.Module[*broadcasts.Module](env).Create(ctx, s, broadcasts.CreateInput{Name: &name})
	require.ErrorIs(t, err, broadcasts.ErrNoChannel)

	stored := s.Broadcast().Query().Where(broadcast.NameEQ(name)).ExistX(ctx)
	assert.False(t, stored, "nothing is stored")
}

// A Broadcast keeps the Channel it was created on (ADR 0080): an edit that carries another
// Channel's content is refused and changes nothing.
func TestUpdateOnRefusesContentOfAnotherChannel(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID},
		broadcasts.UpdateInput{Content: broadcasts.SMSContentPatch{Text: patch.Set("Hello")}})
	require.ErrorIs(t, err, broadcasts.ErrChannelFixed)

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.Channel, after.Channel, "the Broadcast keeps its Channel")
	assert.Equal(t, before.Revision, after.Revision, "nothing is written")
}

func TestUpdateOnlyEditsDraftsAndKeepsUnsetFields(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	subject := "New subject"

	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	b, err := m.UpdateOn(ctx, env.DB.Scoped(fixtures.AcmeID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)), Content: broadcasts.EmailContentPatch{Subject: patch.Set(subject)}})
	require.NoError(t, err)
	assert.Equal(t, "New subject", *b.Subject)
	assert.Equal(t, before.Name, b.Name, "unset fields keep the stored value")

	_, err = m.UpdateOn(ctx, env.DB.Scoped(fixtures.AcmeID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastScheduledID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastScheduledID)), Content: broadcasts.EmailContentPatch{Subject: patch.Set(subject)}})
	require.ErrorIs(t, err, broadcasts.ErrNotDraft)
	_, err = m.UpdateOn(ctx, env.DB.Scoped(fixtures.GlobexID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.GlobexID), fixtures.BroadcastDraftID)), Content: broadcasts.EmailContentPatch{Subject: patch.Set(subject)}})
	require.ErrorIs(t, err, broadcasts.ErrNotFound)
	_, err = m.UpdateOn(canceled(), env.DB.Scoped(fixtures.AcmeID), broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(t.Context(), t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)), Content: broadcasts.EmailContentPatch{Subject: patch.Set(subject)}})
	assert.Error(t, err)
}

func TestSetSegment(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	seg := int64(fixtures.SegmentProPlanID)

	b, err := m.SetSegment(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID), SegmentID: seg})
	require.NoError(t, err)
	require.NotNil(t, b.SegmentID)
	assert.Equal(t, seg, *b.SegmentID)

	globexSeg := int64(fixtures.SegmentGlobexID)
	_, err = m.SetSegment(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID), SegmentID: globexSeg})
	require.ErrorIs(t, err, broadcasts.ErrSegmentNotFound, "another workspace's segment is not usable")

	_, err = m.SetSegment(ctx, env.DB.Scoped(fixtures.AcmeID), 987654, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), 987654), SegmentID: globexSeg})
	require.ErrorIs(t, err, broadcasts.ErrNotFound, "an unknown broadcast is reported before the segment")

	_, err = m.SetSegment(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastScheduledID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastScheduledID), SegmentID: seg})
	require.ErrorIs(t, err, broadcasts.ErrNotDraft)

	_, err = m.SetSegment(canceled(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(t.Context(), t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID), SegmentID: seg})
	require.Error(t, err, "segment lookup failure")
	_, err = m.SetSegment(canceled(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(t.Context(), t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID), SegmentID: seg})
	assert.Error(t, err, "update failure")
}

func TestReport(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()

	// The figures are the rows': 11 recipients of the sent Broadcast, all sent, 5 opened and 2
	// clicked in the fixtures, none unsubscribed.
	r, err := m.Report(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastSentID)
	require.NoError(t, err)
	assert.Equal(t, sendstate.SendStateSent, r.SendState)
	assert.Equal(t, 11, r.Recipients)
	assert.Equal(t, 11, r.Sent)
	assert.Equal(t, 5, *r.Opened)
	assert.Equal(t, 2, r.Clicked)
	assert.Zero(t, r.Unsubscribed)
	assert.InDelta(t, 5.0/11, *r.OpenRate, 1e-6)
	assert.InDelta(t, 2.0/11, r.ClickRate, 1e-6)

	// BcRelay's sent Broadcast has one of its three recipients unsubscribed through it.
	u, err := m.Report(ctx, env.DB.Scoped(fixtures.BcRelayID), fixtures.BroadcastBcRelaySentID)
	require.NoError(t, err)
	assert.Equal(t, 3, u.Recipients)
	assert.Equal(t, 1, u.Unsubscribed)

	zero, err := m.Report(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)
	require.NoError(t, err)
	assert.Zero(t, *zero.OpenRate, "no sends means a zero rate, not NaN")
	assert.Zero(t, zero.ClickRate)

	_, err = m.Report(ctx, env.DB.Scoped(fixtures.GlobexID), fixtures.BroadcastSentID)
	assert.ErrorIs(t, err, broadcasts.ErrNotFound)
}

func TestGetUnknownAndErrors(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)

	_, err := m.Get(t.Context(), env.DB.Scoped(fixtures.AcmeID), 987654)
	require.ErrorIs(t, err, broadcasts.ErrNotFound)
	_, err = m.Get(canceled(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)
	require.Error(t, err)
	assert.NotErrorIs(t, err, broadcasts.ErrNotFound)
}

func TestTransitionStoreErrors(t *testing.T) {
	ctx := t.Context()

	t.Run("claim update fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := testhelper.Module[*broadcasts.Module](env).Send(canceled(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID, testhelper.BroadcastRevisionIn(t.Context(), t, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID))
		assert.Error(t, err)
	})

	t.Run("unschedule update fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, err := testhelper.Module[*broadcasts.Module](env).Unschedule(canceled(), env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastScheduledID)
		assert.Error(t, err)
	})

	t.Run("unschedule existence check fails", func(t *testing.T) {
		env := testhelper.Setup(t)
		failBroadcastReads(env)
		_, err := testhelper.Module[*broadcasts.Module](env).Unschedule(ctx, env.DB.Scoped(fixtures.AcmeID), fixtures.BroadcastDraftID)
		assert.ErrorContains(t, err, "read refused")
	})
}

// Another Workspace's rows are invisible through the scoped client: a foreign
// Broadcast is not found, and a foreign Segment cannot become the Segment.
func TestAnotherWorkspacesBroadcastAndSegmentAreRefused(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.Get(ctx, acme, fixtures.BroadcastGlobexID)
	require.ErrorIs(t, err, broadcasts.ErrNotFound)
	_, err = m.Send(ctx, acme, fixtures.BroadcastGlobexID, testhelper.BroadcastRevisionIn(ctx, t, acme, fixtures.BroadcastGlobexID))
	require.ErrorIs(t, err, broadcasts.ErrNotFound)

	_, err = m.SetSegment(ctx, acme, fixtures.BroadcastDraftID, broadcasts.SetSegmentInput{Revision: testhelper.BroadcastRevisionIn(ctx, t, acme, fixtures.BroadcastDraftID), SegmentID: fixtures.SegmentGlobexID})
	assert.ErrorIs(t, err, broadcasts.ErrSegmentNotFound)
}

func TestArchiveKeepsABroadcastAddressableAndIsWorkspaceScoped(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	archived, err := m.Archive(ctx, s, fixtures.BroadcastFailedID)
	require.NoError(t, err)
	assert.NotNil(t, archived.ArchivedAt, "Archive returns the archived Broadcast")
	got, err := m.Get(ctx, s, fixtures.BroadcastFailedID)
	require.NoError(t, err, "an archived Broadcast is still addressable by id")
	assert.NotNil(t, got.ArchivedAt)

	_, err = m.Archive(ctx, env.DB.Scoped(fixtures.GlobexID), fixtures.BroadcastFailedID)
	require.ErrorIs(t, err, broadcasts.ErrNotFound, "another Workspace's Broadcast is not found")
	_, err = m.Archive(ctx, s, fixtures.BroadcastScheduledID)
	require.ErrorIs(t, err, broadcasts.ErrNotArchivable)
	_, err = m.Get(ctx, s, fixtures.BroadcastScheduledID)
	assert.NoError(t, err)
}

func TestArchiveAndUnarchiveReturnTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.Archive(ctx, s, fixtures.BroadcastFailedID)
	require.NoError(t, err)
	again, err := m.Archive(ctx, s, fixtures.BroadcastFailedID)
	require.NoError(t, err)
	assert.NotNil(t, again.ArchivedAt, "archiving an archived Broadcast returns it as it is")

	restored, err := m.Unarchive(ctx, s, fixtures.BroadcastFailedID)
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.BroadcastFailedID), restored.ID)
	assert.Nil(t, restored.ArchivedAt, "Unarchive returns the restored Broadcast")
}

func TestUpdatePatchClearsANullAndKeepsAnAbsentField(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	seg := int64(fixtures.SegmentProPlanID)
	_, err := m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)),
		Content: broadcasts.EmailContentPatch{FromName: patch.Set("Acme")}, SegmentID: patch.Set(seg),
	})
	require.NoError(t, err)

	b, err := m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)),
		Content: broadcasts.EmailContentPatch{FromName: patch.Clear[string](), Subject: patch.Set("Only the subject")},
	})
	require.NoError(t, err)
	assert.Nil(t, b.FromName, "a clear drops the stored value")
	require.NotNil(t, b.SegmentID, "an absent field keeps the stored value")
	assert.Equal(t, seg, *b.SegmentID)

	// A cleared Segment leaves the audience to be chosen again (ADR 0202).
	b, err = m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)),
		SegmentID: patch.Clear[int64](),
	})
	require.NoError(t, err)
	assert.Nil(t, b.SegmentID, "a cleared Segment unchooses the audience")
}

func TestCreateAndUpdateRefuseABlankName(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)

	for _, name := range []string{"", "  \t\n"} {
		// test writes: Create is the operation under test: it refuses a blank name.
		_, err := m.Create(ctx, s, broadcasts.CreateInput{Name: &name})
		require.ErrorIs(t, err, validation.ErrNameBlank)

		_, err = m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID}, broadcasts.UpdateInput{Revision: new(testhelper.BroadcastRevisionIn(ctx, t, s, fixtures.BroadcastDraftID)), Name: patch.Set(name)})
		require.ErrorIs(t, err, validation.ErrNameBlank)
		assert.Equal(t, fixtures.BroadcastDraftName, env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID).Name)
	}
}

// Telegram content that cannot be stored is refused field by field under `content`, in one form: a
// text whose Liquid does not render, an image that is no https URL and an unsubscribe label over the
// contract's bound each name their own field; too many buttons are the kernel's bound refusal.
func TestCreateRefusesTelegramContentByField(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	name := "Refused"
	button := telegram.Button{Label: "Go", URL: "https://example.com"}

	// test writes: Create is the operation under test: it refuses Telegram content field by field.
	_, err := m.Create(ctx, s, broadcasts.CreateInput{Name: &name, Content: broadcasts.TelegramContentInput{
		Text:              new("{% if %}"),
		ImageURL:          new("http://example.com/a.png"),
		UnsubscribeButton: new(strings.Repeat("x", telegramrenderbounds.TelegramUnsubscribeButtonMaxLength+1)),
	}})
	form, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, []string{"content.text", "content.imageUrl", "content.unsubscribeButton"},
		lo.Map(form.Fields, func(f validation.FieldRefusal, _ int) string { return f.Name }))
	assert.Contains(t, form.Detail(), "text, image and unsubscribe button")

	// test writes: Create is the operation under test: it refuses too many buttons by the kernel's bound.
	_, err = m.Create(ctx, s, broadcasts.CreateInput{Name: &name, Content: broadcasts.TelegramContentInput{
		Buttons: new(slices.Repeat([]telegram.Button{button}, telegramrenderbounds.TelegramButtonsMaxItems+1)),
	}})
	form, ok = errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, map[string][]string{"content.buttons": {validation.Message(validation.ErrTooMany.Args(map[string]any{"Field": "buttons", "Max": telegramrenderbounds.TelegramButtonsMaxItems}))}}, form.Messages())
}
