package broadcasts_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/telegramrenderbounds"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
)

// A Broadcast takes its Channel from its content (ADR 0210): one created with none has no Channel
// to take, and is refused before anything is stored.
func TestCreateRefusesABroadcastWithNoContent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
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
	s := scoped.New(env.DB, fixtures.AcmeID)
	before := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)

	_, err := m.UpdateOn(ctx, s, broadcasts.OnChannel{Channel: channels.Email, ID: fixtures.BroadcastDraftID},
		broadcasts.UpdateInput{Content: broadcasts.SMSContentPatch{Text: patch.Set("Hello")}})
	require.ErrorIs(t, err, broadcasts.ErrChannelFixed)

	after := env.Unscoped.Broadcast.GetX(ctx, fixtures.BroadcastDraftID)
	assert.Equal(t, before.Channel, after.Channel, "the Broadcast keeps its Channel")
	assert.Equal(t, before.Revision, after.Revision, "nothing is written")
}

// Telegram content that cannot be stored is refused field by field under `content`, in one form: a
// text whose Liquid does not render, an image that is no https URL and an unsubscribe label over the
// contract's bound each name their own field; too many buttons are the kernel's bound refusal.
func TestCreateRefusesTelegramContentByField(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*broadcasts.Module](env)
	ctx := t.Context()
	s := scoped.New(env.DB, fixtures.AcmeID)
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
	assert.Equal(t, []string{"variants[0].text", "variants[0].imageUrl", "variants[0].unsubscribeButton"},
		lo.Map(form.Fields, func(f validation.FieldRefusal, _ int) string { return f.Name }))
	assert.Contains(t, form.Detail(), "text, image and unsubscribe button")

	// test writes: Create is the operation under test: it refuses too many buttons by the kernel's bound.
	_, err = m.Create(ctx, s, broadcasts.CreateInput{Name: &name, Content: broadcasts.TelegramContentInput{
		Buttons: new(slices.Repeat([]telegram.Button{button}, telegramrenderbounds.TelegramButtonsMaxItems+1)),
	}})
	form, ok = errors.AsType[*validation.FieldsError](err)
	require.True(t, ok, "%v", err)
	assert.Equal(t, map[string][]string{"variants[0].buttons": {validation.Message(validation.ErrTooMany.Args(map[string]any{"Field": "buttons", "Max": telegramrenderbounds.TelegramButtonsMaxItems}))}}, form.Messages())
}
