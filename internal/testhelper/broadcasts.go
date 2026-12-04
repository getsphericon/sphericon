package testhelper

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// SiteEmail is the email content of a Broadcast write on the site API, its Channel set, so a test
// writes only the fields it is about instead of the generated union.
func SiteEmail(c siteapi.EmailBroadcastContentInput) siteapi.BroadcastContentInput {
	c.Channel = siteapi.EmailBroadcastContentInputChannelEmail
	return siteapi.BroadcastContentInput{OneOf: siteapi.NewEmailBroadcastContentInputBroadcastContentInputSum(c)}
}

// ExternalEmail is SiteEmail for the external API.
func ExternalEmail(c externalapi.EmailBroadcastContentInput) externalapi.BroadcastContentInput {
	c.Channel = externalapi.EmailBroadcastContentInputChannelEmail
	return externalapi.BroadcastContentInput{OneOf: externalapi.NewEmailBroadcastContentInputBroadcastContentInputSum(c)}
}

// ExternalEmailEdit is ExternalEmail as the content of an external API update.
func ExternalEmailEdit(c externalapi.EmailBroadcastContentInput) externalapi.OptBroadcastContentInput {
	return externalapi.NewOptBroadcastContentInput(ExternalEmail(c))
}

// SiteEmailOf is the email content of a site API Broadcast resource; the zero value when the
// Broadcast is on another Channel.
func SiteEmailOf(b interface {
	GetContent() siteapi.SiteBroadcastContent
}) siteapi.SiteEmailBroadcastContent {
	return b.GetContent().OneOf.SiteEmailBroadcastContent
}

// ExternalEmailOf is SiteEmailOf for the external API.
func ExternalEmailOf(b *externalapi.BroadcastResource) externalapi.EmailBroadcastContent {
	return b.Content.OneOf.EmailBroadcastContent
}

// SiteTelegram is the Telegram content of a Broadcast write on the site API with the text given.
func SiteTelegram(text string) siteapi.BroadcastContentInput {
	c := siteapi.TelegramBroadcastContentInput{Channel: siteapi.TelegramBroadcastContentInputChannelTelegram, Text: siteapi.NewOptString(text)}
	return siteapi.BroadcastContentInput{OneOf: siteapi.NewTelegramBroadcastContentInputBroadcastContentInputSum(c)}
}

// SiteTelegramContent is the Telegram content of a Broadcast write on the site API, its Channel set,
// for a test that writes more than the text.
func SiteTelegramContent(c siteapi.TelegramBroadcastContentInput) siteapi.BroadcastContentInput {
	c.Channel = siteapi.TelegramBroadcastContentInputChannelTelegram
	return siteapi.BroadcastContentInput{OneOf: siteapi.NewTelegramBroadcastContentInputBroadcastContentInputSum(c)}
}

// SiteTelegramOf is the Telegram content of a site API Broadcast resource; the zero value when the
// Broadcast is on another Channel.
func SiteTelegramOf(b interface {
	GetContent() siteapi.SiteBroadcastContent
}) siteapi.SiteTelegramBroadcastContent {
	return b.GetContent().OneOf.SiteTelegramBroadcastContent
}

// ExternalTelegram is SiteTelegram for the external API.
func ExternalTelegram(text string) externalapi.BroadcastContentInput {
	c := externalapi.TelegramBroadcastContentInput{Channel: externalapi.TelegramBroadcastContentInputChannelTelegram, Text: externalapi.NewOptString(text)}
	return externalapi.BroadcastContentInput{OneOf: externalapi.NewTelegramBroadcastContentInputBroadcastContentInputSum(c)}
}

// ExternalTelegramEdit is ExternalTelegram as the content of an external API update.
func ExternalTelegramEdit(text string) externalapi.OptBroadcastContentInput {
	return externalapi.NewOptBroadcastContentInput(ExternalTelegram(text))
}

// ExternalTelegramOf is SiteTelegramOf for the external API.
func ExternalTelegramOf(b *externalapi.BroadcastResource) externalapi.TelegramBroadcastContent {
	return b.Content.OneOf.TelegramBroadcastContent
}

// SiteSMS is the SMS content of a Broadcast write on the site API with the text given.
func SiteSMS(text string) siteapi.BroadcastContentInput {
	c := siteapi.SmsBroadcastContentInput{Channel: siteapi.SmsBroadcastContentInputChannelSMS, Text: siteapi.NewOptString(text)}
	return siteapi.BroadcastContentInput{OneOf: siteapi.NewSmsBroadcastContentInputBroadcastContentInputSum(c)}
}

// SiteSMSOf is the SMS content of a site API Broadcast resource; the zero value when the Broadcast
// is on another Channel.
func SiteSMSOf(b interface {
	GetContent() siteapi.SiteBroadcastContent
}) siteapi.SiteSmsBroadcastContent {
	return b.GetContent().OneOf.SiteSmsBroadcastContent
}

// ExternalSMS is SiteSMS for the external API.
func ExternalSMS(text string) externalapi.BroadcastContentInput {
	c := externalapi.SmsBroadcastContentInput{Channel: externalapi.SmsBroadcastContentInputChannelSMS, Text: externalapi.NewOptString(text)}
	return externalapi.BroadcastContentInput{OneOf: externalapi.NewSmsBroadcastContentInputBroadcastContentInputSum(c)}
}

// ExternalSMSOf is SiteSMSOf for the external API.
func ExternalSMSOf(b *externalapi.BroadcastResource) externalapi.SmsBroadcastContent {
	return b.Content.OneOf.SmsBroadcastContent
}

// SiteEdit is the update body of a site API Broadcast as its editor writes it (ADR 0203): the
// Broadcast as the API reads it, at the revision read, changed by edit. A test changes only the
// fields it is about; SiteEmailIn, SiteTelegramIn and SiteSMSIn reach the content of a Channel.
func SiteEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateBroadcastInput)) *siteapi.SiteUpdateBroadcastInput {
	tb.Helper()
	b, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: siteapi.EntityId(workspaceID), ID: siteapi.EntityId(id)})
	if err != nil {
		tb.Fatalf("read broadcast %d: %v", id, err)
	}
	in := &siteapi.SiteUpdateBroadcastInput{
		Revision: siteapi.NewOptRevision(b.Revision), Name: b.Name, Content: siteContentIn(b.Content),
		SegmentId: b.SegmentId, IntegrationId: b.IntegrationId,
	}
	if edit != nil {
		edit(in)
	}
	return in
}

// siteContentIn is a Broadcast's content as read, as an update writes it.
func siteContentIn(c siteapi.SiteBroadcastContent) siteapi.SiteBroadcastContentInput {
	switch c.OneOf.Type {
	case siteapi.SiteEmailBroadcastContentSiteBroadcastContentSum:
		e := c.OneOf.SiteEmailBroadcastContent
		return siteapi.SiteBroadcastContentInput{OneOf: siteapi.NewSiteEmailBroadcastContentInputSiteBroadcastContentInputSum(siteapi.SiteEmailBroadcastContentInput{
			Channel: siteapi.SiteEmailBroadcastContentInputChannelEmail, Subject: e.Subject, FromName: e.FromName,
			FromEmail: e.FromEmail, Body: e.Body, Doc: e.Doc,
		})}
	case siteapi.SiteTelegramBroadcastContentSiteBroadcastContentSum:
		g := c.OneOf.SiteTelegramBroadcastContent
		buttons := make([]siteapi.TelegramButtonInput, len(g.Buttons))
		for i, b := range g.Buttons {
			buttons[i] = siteapi.TelegramButtonInput(b)
		}
		return siteapi.SiteBroadcastContentInput{OneOf: siteapi.NewSiteTelegramBroadcastContentInputSiteBroadcastContentInputSum(siteapi.SiteTelegramBroadcastContentInput{
			Channel: siteapi.SiteTelegramBroadcastContentInputChannelTelegram, Text: g.Text, ImageUrl: g.ImageUrl,
			Buttons: buttons, LinkPreview: g.LinkPreview, UnsubscribeButton: g.UnsubscribeButton,
		})}
	default:
		m := c.OneOf.SiteSmsBroadcastContent
		return siteapi.SiteBroadcastContentInput{OneOf: siteapi.NewSiteSmsBroadcastContentInputSiteBroadcastContentInputSum(siteapi.SiteSmsBroadcastContentInput{
			Channel: siteapi.SiteSmsBroadcastContentInputChannelSMS, Text: m.Text, LinkTracking: m.LinkTracking,
		})}
	}
}

// SiteEmailIn is the email content of a site API update body, for an edit to change.
func SiteEmailIn(in *siteapi.SiteUpdateBroadcastInput) *siteapi.SiteEmailBroadcastContentInput {
	return &in.Content.OneOf.SiteEmailBroadcastContentInput
}

// SiteTelegramIn is SiteEmailIn for Telegram.
func SiteTelegramIn(in *siteapi.SiteUpdateBroadcastInput) *siteapi.SiteTelegramBroadcastContentInput {
	return &in.Content.OneOf.SiteTelegramBroadcastContentInput
}

// SiteSMSIn is SiteEmailIn for SMS.
func SiteSMSIn(in *siteapi.SiteUpdateBroadcastInput) *siteapi.SiteSmsBroadcastContentInput {
	return &in.Content.OneOf.SiteSmsBroadcastContentInput
}

// PlaceRecipient moves the parked recipient of a Contact (Alice, Bob or Carol, parked on the archived
// Broadcast in the fixtures) onto the Broadcast, with its message if it has one, and returns the
// recipient's id. A test that needs a Broadcast with exactly the recipients it names places them.
func (env *TestEnv) PlaceRecipient(ctx context.Context, broadcastID, contactID int64) int64 {
	s := env.DB.Scoped(fixtures.AcmeID)
	id := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastArchivedID), broadcastrecipient.ContactID(contactID)).
		OnlyX(ctx).ID
	if err := s.BroadcastRecipient().UpdateOneID(id).SetBroadcastID(broadcastID).Exec(ctx); err != nil {
		panic(err)
	}
	if err := s.OutboundMessage().Update().Where(outboundmessage.BroadcastRecipientID(id)).SetBroadcastID(broadcastID).Exec(ctx); err != nil {
		panic(err)
	}
	return id
}

// ClaimRecipient moves the claim of a placed recipient's message (only Bob's has one) to `age` ago:
// another attempt's claim, live while younger than the send lease.
func (env *TestEnv) ClaimRecipient(ctx context.Context, recipientID int64, age time.Duration) {
	err := env.DB.Scoped(fixtures.AcmeID).OutboundMessage().Update().
		Where(outboundmessage.BroadcastRecipientID(recipientID)).SetClaimedAt(time.Now().Add(-age)).Exec(ctx)
	if err != nil {
		panic(err)
	}
}
