package broadcasts

import (
	"context"
	"errors"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/stateless/feedlist"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/orchestrationevents"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/feeditem"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// What a Broadcast series (ADR 0135) asks of Broadcasts: an issue is an ordinary Broadcast of one
// Variant, so the rules of its content, of the rows it names and of its arming are the ones a
// Broadcast written by hand meets, and only what makes and sends it is here.

// Message is what an issue of a series would send: everything of the Broadcast but its items.
type Message struct {
	Written

	Channel       channels.Channel
	TopicID       *int64
	IntegrationID *int64
}

// unsaved is the Broadcast the message would be, with its one Variant, for the rules a stored one is
// held to.
func (msg Message) unsaved() *ent.Broadcast {
	w := msg.Written
	return &ent.Broadcast{
		Channel: msg.Channel, TopicID: msg.TopicID, IntegrationID: msg.IntegrationID, FromEmail: w.FromEmail,
		Edges: ent.BroadcastEdges{Variants: []*ent.BroadcastVariant{{
			Subject: &w.Subject, PreviewText: &w.PreviewText, Style: w.Style, Body: &w.Body, Doc: w.Doc, FromName: w.FromName,
			Text: &w.Text, ImageURL: &w.ImageURL, Buttons: w.Buttons, LinkPreview: w.LinkPreview, UnsubscribeButton: &w.UnsubscribeButton,
			LinkTracking: w.LinkTracking, WhatsappContent: w.WhatsApp,
		}}},
	}
}

// WriteContentInput is the content a series is written with. Kept is the From the series holds already:
// written again it is not checked again, as a Broadcast's draft keeps one whose domain lost verification.
type WriteContentInput struct {
	Content ContentInput
	Kept    *emailaddress.Address
}

// WriteContent checks the content of a series as a new draft's is, and is what is stored of it. A
// refusal names a field under `content`.
func (m *Module) WriteContent(ctx context.Context, s *scoped.Scoped, in WriteContentInput) (Written, error) {
	at, kept := fieldname.Content, in.Kept
	email, ok := in.Content.(EmailContentInput)
	if !ok {
		return in.Content.write(ctx, m, s, at)
	}
	// A definition is written whole, so a blank From is none (ADR 0206).
	email.FromName = lo.EmptyableToPtr(strings.TrimSpace(lo.FromPtr(email.FromName)))
	from := strings.TrimSpace(lo.FromPtr(email.FromEmail))
	if from == "" || setsFrom(&from, kept) {
		email.FromEmail = &from
		return email.write(ctx, m, s, at)
	}
	email.FromEmail = nil
	written, err := email.write(ctx, m, s, at)
	written.FromEmail = kept
	return written, err
}

// CheckChannel refuses a Channel that no Integration of the Workspace sends on, as a new Broadcast's
// is.
func (m *Module) CheckChannel(ctx context.Context, s *scoped.Scoped, channel channels.Channel) error {
	return m.requireIntegration(ctx, s, channel)
}

// Blank is the content of a message not written yet, on each Channel.
func Blank(channel channels.Channel) ContentInput {
	switch channel {
	case channels.Email:
		return EmailContentInput{}
	case channels.Telegram:
		return TelegramContentInput{}
	case channels.SMS:
		return SMSContentInput{}
	case channels.WhatsApp:
		return WhatsAppContentInput{}
	}
	return nil
}

// Segment is the Segment a series' Publish pins the version of: ErrAudienceNotChosen for none, a
// refusal for one missing or archived.
func (m *Module) Segment(ctx context.Context, s *scoped.Scoped, id *int64) (*ent.Segment, error) {
	return keptAudience(ctx, m.segments, s, &ent.Broadcast{SegmentID: id})
}

// CheckMessage refuses a message that cannot go out as written, by the rules a Broadcast's Send
// stops at (armingRules): a series' Publish asks them under the Workspace lock.
func (m *Module) CheckMessage(ctx context.Context, l *scoped.WorkspaceLocked, msg Message) error {
	return contentRefusal(m.armable(ctx, l, msg.unsaved()))
}

// CheckMessageTemplate refuses a WhatsApp message whose template Meta does not offer as written. It
// calls Meta, so it runs outside any lock.
func (m *Module) CheckMessageTemplate(ctx context.Context, s *scoped.Scoped, msg Message) error {
	return contentRefusal(m.templateRefusal(ctx, s, msg.unsaved()))
}

// MessageHosts is every host the message reaches (ADR 0132), the feed's excepted: nobody knows those
// before the issue.
func MessageHosts(msg Message) ([]contenthosts.Host, error) { return hostsOf(msg.unsaved()) }

// Audience is the version of a Segment that a series pins, which its issues go to (ADR 0316).
type Audience struct {
	SegmentID      int64
	SegmentVersion int64
}

// Reach is how many Recipients an issue of the message to the audience would take now.
func (m *Module) Reach(ctx context.Context, s *scoped.Scoped, msg Message, audience Audience) (int, error) {
	b := msg.unsaved()
	b.WorkspaceID, b.SegmentID, b.SegmentVersion = s.WorkspaceID(), &audience.SegmentID, &audience.SegmentVersion
	count, err := m.audienceCount(ctx, s, b, false)
	return count.Recipients, err
}

// RecordArmed applies what the first marketing a Workspace arms on a Channel brings with it (ADR 0281):
// a series' Publish calls it once it has armed the message.
func (m *Module) RecordArmed(ctx context.Context, l *scoped.WorkspaceLocked, channel channels.Channel) error {
	return m.out.RecordMarketingArmedIn(ctx, l, channel)
}

// contentRefusal is a refusal of a field of the first Variant as one of `content`, where a series has it.
func contentRefusal(err error) error {
	refused, ok := errors.AsType[*validation.RefusalError](err)
	if !ok {
		return err
	}
	inVariant, ok := strings.CutPrefix(refused.Field(), variantAt+".")
	if !ok {
		return err
	}
	return refused.On(validation.Nested(fieldname.Content, inVariant))
}

// Hold is why a send of the message would be Held now, "" when it would not (ADR 0015).
func (m *Module) Hold(ctx context.Context, s *scoped.Scoped, msg Message) (holdreason.Reason, error) {
	content, err := contentOf(msg.unsaved())
	if err != nil {
		return "", err
	}
	return m.out.Preflight(ctx, s, content, msg.IntegrationID)
}

// Digest is the items of a feed as the message shows them, rendered once: ErrTextTooLong when the
// message with them is over its Channel's length limit. It is measured with no Contact, so a merge tag of
// one counts as its fallback, or as nothing.
func (m *Module) Digest(ctx context.Context, s *scoped.Scoped, msg Message, items []feeditem.Item) (feeditem.Digest, error) {
	digest := feedlist.Render(msg.Channel, items)
	content, err := contentOf(msg.unsaved())
	if err != nil {
		return feeditem.Digest{}, err
	}
	linkLength, err := m.out.ShortLinkLength(ctx, s)
	if err != nil {
		return feeditem.Digest{}, err
	}
	unsubscribe, err := m.out.LongestUnsubscribeURL(ctx, s, msg.Channel)
	if err != nil {
		return feeditem.Digest{}, err
	}
	vars := lo.Assign(feedlist.Bindings(msg.Channel, digest), map[string]any{emailrender.UnsubscribeURLTag: unsubscribe})
	if err := content.CheckRendered(vars, linkLength); err != nil {
		return feeditem.Digest{}, ErrTextTooLong.With(validation.TextOf(err))
	}
	return digest, nil
}

// IssueInput is an issue of a series: what it sends, its name, whom it goes to and the items it carries.
type IssueInput struct {
	Message
	Audience

	Name   string
	Digest feeditem.Digest
}

// Issue makes the Broadcast of a series' occurrence and sends it, in the transaction of the lock: an
// ordinary Broadcast from then on, which nobody can edit, since it is never a draft. It is armed as a
// Send arms one, so the refusals are CheckMessage's. No person confirmed what it reaches, so it makes
// no host known (ADR 0132).
func (m *Module) Issue(ctx context.Context, l *scoped.WorkspaceLocked, in IssueInput) (*ent.Broadcast, error) {
	s := l.Scope()
	q := s.Broadcast().Create().
		SetChannel(in.Channel).
		SetName(in.Name).
		SetSendState(sendstate.Draft).
		SetNillableTopicID(in.TopicID).
		SetSegmentID(in.SegmentID).
		SetNillableIntegrationID(in.IntegrationID).
		SetDigest(&in.Digest)
	variant := variantIn(s, 0)
	newDraft{broadcast: q, variant: variant}.set(in.Channel, in.Written)
	b, err := q.Save(ctx)
	if err != nil {
		return nil, err
	}
	if _, err := variant.SetBroadcastID(b.ID).Save(ctx); err != nil {
		return nil, err
	}
	userID, err := events.UserOf(s.Actor())
	if err != nil {
		return nil, err
	}
	if err := m.bus.PublishIn(ctx, l, &orchestrationevents.BroadcastCreated{
		WorkspaceID: b.WorkspaceID, BroadcastID: b.ID, UserID: userID, OccurredAt: b.CreatedAt,
	}); err != nil {
		return nil, err
	}
	send := change{trigger: triggerSend, segmentVersion: &in.SegmentVersion}
	if err := tableOn(m.bus, m.segments).fire(ctx, s, b.ID, send, m.now(), nil); err != nil {
		return nil, err
	}
	sent, err := load(ctx, s, b.ID)
	if err != nil {
		return nil, err
	}
	if err := m.armable(ctx, l, sent); err != nil {
		return nil, err
	}
	if err := m.bus.EnqueueIn(ctx, l, SendArgs{WorkspaceID: s.WorkspaceID(), BroadcastID: b.ID}, nil); err != nil {
		return nil, err
	}
	return sent, m.out.RecordMarketingArmedIn(ctx, l, in.Channel)
}
