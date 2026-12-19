package templateediting_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateuse"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/templateediting"
)

func TestATemplateATransactionalSendUsedIsRefusedToAnAgentConnectionWithoutMcpSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	id := int64(fixtures.TemplateWelcomeID)
	editing := testhelper.Module[*templateediting.UseCase](env)

	// test writes: the send's Latch, which an Outbound send sets
	require.NoError(t, templateuse.New().Referenced(t.Context(), s, id))

	_, err := editing.Update(events.SendLocked(t.Context()), s, id, emailtemplates.UpdateInput{Subject: patch.Set("Changed")})
	require.ErrorIs(t, err, templateuse.ErrSendLocked)

	got, err := editing.Update(t.Context(), s, id, emailtemplates.UpdateInput{Subject: patch.Set("Changed")})
	require.NoError(t, err)
	assert.Equal(t, "Changed", got.Subject, "a connection with mcp:send edits it")
}

func TestATemplateNoTransactionalSendUsedIsEditedThroughAnAgentConnectionWithoutMcpSend(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	editing := testhelper.Module[*templateediting.UseCase](env)

	got, err := editing.Update(events.SendLocked(t.Context()), s, fixtures.TemplateAuthoredID, emailtemplates.UpdateInput{Subject: patch.Set("Changed")})
	require.NoError(t, err)
	assert.Equal(t, "Changed", got.Subject)
}
