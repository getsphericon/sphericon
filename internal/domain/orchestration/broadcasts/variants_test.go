package broadcasts_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
)

// The content of a Broadcast is its Variant's (ADR 0152): the columns it held on the Broadcast, which
// stay for one release (ADR 0368), are left empty by a new Broadcast.
func TestCreateWritesNoContentOnTheBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	subject, text := "Hello", "Hi"

	for channel, content := range map[channels.Channel]broadcasts.ContentInput{
		channels.Email:    broadcasts.EmailContentInput{Subject: &subject},
		channels.Telegram: broadcasts.TelegramContentInput{Text: &text},
		channels.SMS:      broadcasts.SMSContentInput{Text: &text},
	} {
		name := string(channel)
		// test writes: Create is the operation under test: what it stores on the Broadcast's row.
		b, err := testhelper.Module[*broadcasts.Module](env).Create(ctx, env.DB.Scoped(fixtures.AcmeID), broadcasts.CreateInput{Name: &name, Content: content})
		require.NoError(t, err, name)
		empty := env.Unscoped.Broadcast.Query().Where(broadcast.ID(b.ID),
			broadcast.SubjectIsNil(), broadcast.PreviewTextIsNil(), broadcast.StyleIsNil(), broadcast.FromNameIsNil(),
			broadcast.TextIsNil(), broadcast.ImageURLIsNil(), broadcast.ButtonsIsNil(), broadcast.LinkPreviewIsNil(),
			broadcast.UnsubscribeButtonIsNil(), broadcast.LinkTrackingIsNil(), broadcast.BodyIsNil(), broadcast.DocIsNil(),
		).ExistX(ctx)
		assert.True(t, empty, name)
		owners := lo.Map(b.Edges.Variants, func(v *ent.BroadcastVariant, _ int) int64 { return v.BroadcastID })
		assert.Equal(t, []int64{b.ID}, owners, name)
	}
}
