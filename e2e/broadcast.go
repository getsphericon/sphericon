//go:build e2e

package e2e

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Broadcast is what a scenario chooses about a Broadcast; the rest defaults.
type Broadcast struct {
	Subject string
	// PreviewText is the line an inbox shows after the subject; "" for none.
	PreviewText string
	// Doc is the document of Email blocks (Paragraph, ParagraphWithLink); the server renders the
	// body from it in the Brand kit's style (ADR 0218).
	Doc json.RawMessage
	// WithoutFrom leaves the From unset, as a Workspace with no verified Sending domain has to:
	// the Workspace's FromEmail is refused until its domain is verified.
	WithoutFrom bool
	// Topic is the Topic the Broadcast belongs to (ADR 0276); "" for none.
	Topic externalapi.EntityID
}

// SendBroadcast creates a Broadcast from the Workspace's FromEmail/FromName, sets its
// Segment to a Segment of all Contacts and schedules it for now. The send itself is an
// asynchronous job: observe it with Inbox.Wait. The returned ID identifies the scheduled Broadcast.
func (w *Workspace) SendBroadcast(b Broadcast) externalapi.EntityID {
	w.t.Helper()
	id := w.createBroadcast(b)
	w.ActivateBroadcast(id)
	return id
}

// RequireBroadcastSent waits for a scheduled Broadcast to finish sending. Delivery may be
// observed in the Inbox before the Broadcast leaves the Sending state.
func (w *Workspace) RequireBroadcastSent(id externalapi.EntityID) {
	w.t.Helper()
	require.EventuallyWithT(w.t, func(check *assert.CollectT) {
		result, err := w.api.BroadcastsGet(w.t.Context(), externalapi.BroadcastsGetParams{BroadcastID: id})
		if assert.NoError(check, err) {
			if read, ok := result.(*externalapi.BroadcastSummaryHeaders); assert.True(check, ok) {
				assert.Equal(check, externalapi.BroadcastSendStateSent, read.Response.SendState)
			}
		}
	}, 30*time.Second, 250*time.Millisecond)
}

// SendBroadcastTo is SendBroadcast to the Contacts of a Segment instead of all of them.
func (w *Workspace) SendBroadcastTo(segment Segment, b Broadcast) {
	w.t.Helper()
	w.activate(w.createBroadcast(b), externalapi.EntityID(segment.ID))
}

// ActivateBroadcast is a person's activation of a draft: it saves a Segment of all Contacts (the
// empty Condition: a Segment like any other, ADR 0202), sets it and schedules the Broadcast for now,
// with the Workspace's own token, which carries the send scope an agent's token does not.
func (w *Workspace) ActivateBroadcast(id externalapi.EntityID) {
	w.t.Helper()
	all := w.SaveSegment(`{"kind":"group","combinator":"and","entries":[]}`)
	w.activate(id, externalapi.EntityID(all.ID))
}

// activate sets the draft's Segment and schedules it for now.
func (w *Workspace) activate(id, segment externalapi.EntityID) {
	w.t.Helper()
	ctx := w.t.Context()
	// Each write names the revision it was made on (ADR 0119): the draft as read, then as the
	// segment change left it.
	read, err := w.api.BroadcastsGet(ctx, externalapi.BroadcastsGetParams{BroadcastID: id})
	draft := ok[externalapi.BroadcastSummaryHeaders](w.t, "read broadcast", read, err)
	aud, err := w.api.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: segment},
		externalapi.BroadcastsSetSegmentParams{IfMatch: draft.ETag, BroadcastID: id})
	targeted := ok[externalapi.BroadcastSummaryHeaders](w.t, "set segment", aud, err)

	sched, err := w.api.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{Schedule: externalapi.BroadcastScheduleInput{OneOf: externalapi.NewMomentScheduleInputBroadcastScheduleInputSum(externalapi.MomentScheduleInput{Kind: externalapi.MomentScheduleInputKindMoment, At: externalapi.Timestamp(w.env.now())})}},
		externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(targeted.Response.Revision)), BroadcastID: id})
	ok[externalapi.BroadcastSummaryHeaders](w.t, "schedule broadcast", sched, err)
}

// createBroadcast makes the email draft through the external API's email endpoint, from the Doc.
// Its audience is chosen later (ADR 0202): activate sets it.
func (w *Workspace) createBroadcast(b Broadcast) externalapi.EntityID {
	w.t.Helper()
	email := externalapi.EmailBroadcastContentInput{
		Channel:     externalapi.EmailBroadcastContentInputChannelEmail,
		Subject:     externalapi.NewOptString(b.Subject),
		PreviewText: externalapi.NewOptPreviewText(externalapi.PreviewText(b.PreviewText)),
		Doc:         emailDocument(w.t, b.Doc),
	}
	if !b.WithoutFrom {
		email.FromName = externalapi.NewOptNilString(w.FromName)
		email.FromEmail = externalapi.NewOptNilEmailAddress(externalapi.EmailAddress(w.FromEmail))
	}
	in := &externalapi.CreateEmailBroadcastInput{
		Name:    externalapi.Name("e2e broadcast " + uniq()),
		Content: externalapi.NewOptEmailBroadcastContentInput(email),
	}
	if b.Topic != "" {
		in.TopicID = externalapi.NewOptNilEntityID(b.Topic)
	}
	res, err := testhelper.CreateEmailBroadcast(w.t.Context(), w.api, in)
	return ok[testhelper.Made[externalapi.EmailBroadcastResource]](w.t, "create broadcast", res, err).Response.ID
}

// emailDocument is a document's JSON as the array of Email blocks the external API takes.
func emailDocument(tb testing.TB, doc json.RawMessage) []externalapi.EmailBlock {
	tb.Helper()
	var out []externalapi.EmailBlock
	require.NoError(tb, json.Unmarshal(doc, &out), "the document is a JSON array of blocks")
	return out
}
