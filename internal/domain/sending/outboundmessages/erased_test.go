package outboundmessages_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bindings"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/unsubscribes"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
)

// A send queued before its Contact was erased must not leave (ADR 0021): the Request
// still carries the Contact as it was loaded, so the chokepoint re-checks that it
// exists, and records nothing that would keep the erased person's address.
func TestSendToAnErasedContactIsDroppedAtTheChokepoint(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	req := marketing(t, env, "bc:erased", fixtures.ContactAliceID)

	require.NoError(t, contacterasure.New(env.Bus, testhelper.Module[*broadcasts.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*unsubscribes.Module](env), testhelper.Module[*bindings.Chats](env), testhelper.Module[*engagementtracking.Module](env), testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*orders.Module](env), testhelper.Module[*automations.Module](env), time.Now).Erase(ctx, s, contacterasure.Identifier{ContactID: fixtures.ContactAliceID},
		contacterasure.Requester{Kind: contacterasure.RequesterAPIToken}))
	before := env.CustomerMail.Messages()

	res, err := newModule(env, time.Now).Send(ctx, s, req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, res.Outcome)
	assert.Equal(t, skipreason.ContactErased, res.SkippedReason)
	after := env.CustomerMail.Messages()
	assert.Equal(t, before, after, "nothing reached the provider")
	_, err = env.DB.OutboundMessage.Query().Where(outboundmessage.IdempotencyKey("bc:erased")).Only(ctx)
	assert.True(t, ent.IsNotFound(err), "no claim or record keeps the address")
}

// A send that names its Contact only by id (the Transactional path) cannot carry a
// stale row, so the chokepoint cannot tell an erased Contact from a foreign one: the
// claim refuses both the same way (the scoped client finds no such Contact in the
// Workspace). Nothing reaches the provider and nothing is recorded.
func TestSendToAnErasedContactIdIsRefusedAtTheClaim(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	s := env.DB.Scoped(fixtures.AcmeID)
	require.NoError(t, contacterasure.New(env.Bus, testhelper.Module[*broadcasts.Module](env), testhelper.Module[*contacts.Module](env), testhelper.Module[*unsubscribes.Module](env), testhelper.Module[*bindings.Chats](env), testhelper.Module[*engagementtracking.Module](env), testhelper.Module[*outboundmessages.Module](env), testhelper.Module[*orders.Module](env), testhelper.Module[*automations.Module](env), time.Now).Erase(ctx, s, contacterasure.Identifier{ContactID: fixtures.ContactAliceID},
		contacterasure.Requester{Kind: contacterasure.RequesterAPIToken}))
	before := env.CustomerMail.Messages()

	req := transactional("tx:erased-id", fixtures.ContactAliceEmail)
	req.ContactID = fixtures.ContactAliceID
	_, err := newModule(env, time.Now).Send(ctx, s, req)

	require.ErrorIs(t, err, ent.ErrNotInWorkspace)
	after := env.CustomerMail.Messages()
	assert.Equal(t, before, after, "nothing reached the provider")
	_, err = env.DB.OutboundMessage.Query().Where(outboundmessage.IdempotencyKey("tx:erased-id")).Only(ctx)
	assert.True(t, ent.IsNotFound(err))
}
