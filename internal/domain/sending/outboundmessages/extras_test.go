package outboundmessages_test

import (
	"slices"
	"strings"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// receipt is a Transactional request to a@example.com, for a test to add extras to.
func receipt() outboundmessages.TransactionalRequest {
	return outboundmessages.TransactionalRequest{TemplateID: fixtures.TemplateWithVariablesID, Destination: "a@example.com"}
}

// One email goes to the destination and the copies, each address once, with the reply address and the
// files (ADR 0397).
func TestSendTransactionalCarriesItsExtras(t *testing.T) {
	env := testhelper.Setup(t)
	file := messaging.Attachment{Filename: "receipt.pdf", ContentType: "application/pdf", Content: []byte("%PDF-1.7")}
	req := receipt()
	req.ReplyTo = new("Support@Example.com")
	req.Cc = []string{"Books@example.com", "a@example.com"}
	req.Bcc = []string{"audit@example.com", "books@example.com"}
	req.Attachments = []messaging.Attachment{file}

	msg, err := newModule(env).SendTransactional(t.Context(), scoped.New(env.DB, fixtures.AcmeID), req)
	require.NoError(t, err)

	assert.Equal(t, "a@example.com", msg.Destination)
	assert.Empty(t, msg.Destinations, "the Message keeps no copy")
	require.Equal(t, []string{"a@example.com"}, sentTo(env))
	sent := env.CustomerMail.Messages()[0]
	assert.Equal(t, "support@example.com", sent.ReplyTo)
	assert.Equal(t, []string{"books@example.com"}, sent.Cc)
	assert.Equal(t, []string{"audit@example.com"}, sent.Bcc, "an address named twice gets the visible copy alone")
	assert.Equal(t, []messaging.Attachment{file}, sent.Attachments)
}

// Suppression is the floor for a copy as for the destination: a suppressed copy is left out, and a
// suppressed destination sends nothing to the copies either.
func TestSendTransactionalSendsNoCopyToASuppressedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	m := newModule(env)
	copies := receipt()
	copies.Cc = []string{fixtures.SuppressionGhostBounceDestination, "books@example.com"}
	copies.Bcc = []string{fixtures.SuppressionGhostBounceDestination}
	suppressed := receipt()
	suppressed.Destination = fixtures.SuppressionGhostBounceDestination
	suppressed.Cc = []string{"books@example.com"}

	_, err := m.SendTransactional(t.Context(), acme, copies)
	require.NoError(t, err)
	skipped, err := m.SendTransactional(t.Context(), acme, suppressed)
	require.NoError(t, err)

	assert.Equal(t, deliverystate.Skipped, skipped.DeliveryState)
	require.Equal(t, []string{"a@example.com"}, sentTo(env))
	sent := env.CustomerMail.Messages()[0]
	assert.Equal(t, []string{"books@example.com"}, sent.Cc)
	assert.Empty(t, sent.Bcc)
}

// What cannot go out is refused before anything is recorded, on the field that names it.
func TestSendTransactionalRefusesExtrasThatCannotBeSent(t *testing.T) {
	env := testhelper.Setup(t)
	m := newModule(env)
	acme := scoped.New(env.DB, fixtures.AcmeID)
	file := func(name string, size int) messaging.Attachment {
		return messaging.Attachment{Filename: name, Content: make([]byte, size)}
	}

	for name, c := range map[string]struct {
		extras func(*outboundmessages.TransactionalRequest)
		want   error
	}{
		"tracked copies": {want: outboundmessages.ErrTransactionalTrackedCopies, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Track, r.Bcc = true, []string{"audit@example.com"}
		}},
		"a program": {want: outboundmessages.ErrAttachmentTypeRefused, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = []messaging.Attachment{file("Setup.EXE", 1)}
		}},
		"a program with a trailing dot": {want: outboundmessages.ErrAttachmentTypeRefused, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = []messaging.Attachment{file("setup.exe. ", 1)}
		}},
		"a name one byte too long": {want: outboundmessages.ErrAttachmentNameTooLong, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = []messaging.Attachment{file(longestName+"a", 1)}
		}},
		"files too large together": {want: outboundmessages.ErrAttachmentsTooLarge, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = []messaging.Attachment{file("a.pdf", 2<<20), file("b.pdf", 1)}
		}},
		"more copies than an email takes": {want: validation.ErrTooMany, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Bcc = []string{"b1@example.com", "b2@example.com", "b3@example.com", "b4@example.com", "b5@example.com", "b6@example.com"}
		}},
		"more files than an email takes": {want: validation.ErrTooMany, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = slices.Repeat([]messaging.Attachment{file("a.pdf", 1)}, 11)
		}},
		"a media type that is none": {want: validation.ErrPatternMismatch, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Attachments = []messaging.Attachment{{Filename: "a.pdf", ContentType: "application/pdf\r\nBcc: x@example.com", Content: []byte("x")}}
		}},
		"a reply address that is none": {want: validation.ErrEmailInvalid, extras: func(r *outboundmessages.TransactionalRequest) {
			r.ReplyTo = new("not an address")
		}},
		"a copy to no address": {want: validation.ErrEmailInvalid, extras: func(r *outboundmessages.TransactionalRequest) {
			r.Cc = []string{"not an address"}
		}},
	} {
		req := receipt()
		c.extras(&req)
		_, err := m.SendTransactional(t.Context(), acme, req)
		require.ErrorIs(t, err, c.want, name)
	}

	left, err := env.Unscoped.OutboundMessage.Query().Where(outboundmessage.Destination("a@example.com")).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, left, "a refused request leaves no send record")
}

// longestName is a file name of 255 bytes, the most a file may have, in letters a header writes as six
// characters each.
var longestName = strings.Repeat("é", 125) + "a.pdf"

// RFC 5322 takes at most 998 characters in a line.
func TestTheLongestAttachmentNameFitsAHeaderLine(t *testing.T) {
	built, err := messaging.BuildSignedMessage(messaging.EmailMessage{
		Unsigned: true, From: "sender@example.com", To: "a@example.com", Subject: "s", Text: "hi",
		Attachments: []messaging.Attachment{{Filename: longestName, Content: []byte("%PDF-1.7")}},
	})
	require.NoError(t, err)

	assert.NotRegexp(t, `[^\r\n]{999}`, string(built.Bytes))
}

// The largest files the module takes, 2 MiB, fit the provider executor's bound on a built message.
func TestTheLargestAttachmentsFitTheExecutor(t *testing.T) {
	built, err := messaging.BuildSignedMessage(messaging.EmailMessage{
		Unsigned: true, From: "sender@example.com", To: "a@example.com", Subject: "s", Text: "hi",
		Attachments: []messaging.Attachment{{Filename: "a.pdf", Content: make([]byte, 2<<20)}},
	})
	require.NoError(t, err)

	// The bound is of the size itself, which the executor refuses a message by.
	// ast-grep-ignore: no-go-quantity-assertions
	fits := len(built.Bytes) < providerexec.MaxEmailMIMEBytes-200<<10
	assert.True(t, fits, "200 KiB are left for the body")
}
