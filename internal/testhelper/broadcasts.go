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

// SiteSMSContent is the SMS content of a Broadcast create on the site API with the text given.
func SiteSMSContent(text string) siteapi.OptSmsBroadcastContentInput {
	return siteapi.NewOptSmsBroadcastContentInput(siteapi.SmsBroadcastContentInput{Channel: siteapi.SmsBroadcastContentInputChannelSMS, Text: siteapi.NewOptString(text)})
}

// ExternalSMS is the SMS content of a Broadcast write on the external API with the text given.
func ExternalSMS(text string) externalapi.BroadcastContentInput {
	c := externalapi.SmsBroadcastContentInput{Channel: externalapi.SmsBroadcastContentInputChannelSMS, Text: externalapi.NewOptString(text)}
	return externalapi.BroadcastContentInput{OneOf: externalapi.NewSmsBroadcastContentInputBroadcastContentInputSum(c)}
}

// ExternalSMSOf is the SMS content of an external API Broadcast resource; the zero value when the
// Broadcast is on another Channel.
func ExternalSMSOf(b *externalapi.BroadcastResource) externalapi.SmsBroadcastContent {
	return b.Content.OneOf.SmsBroadcastContent
}

// SiteEdit is the update body of a site API Broadcast as its editor writes it (ADR 0203): the
// Broadcast as the API reads it, changed by edit. The update takes the read whole and ignores what
// it cannot write, the revision among it (ADR 0205, ADR 0206); a test changes only the fields it is
// about, and SiteEmailIn and SiteTelegramIn reach the content of a Channel.
func SiteEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateBroadcastInput)) *siteapi.SiteUpdateBroadcastInput {
	tb.Helper()
	b, err := c.SiteBroadcastsGet(ctx, siteapi.SiteBroadcastsGetParams{WorkspaceId: siteapi.EntityId(workspaceID), ID: siteapi.EntityId(id)})
	if err != nil {
		tb.Fatalf("read broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// SiteEmailIn is the email content of a site API update body, for an edit to change.
func SiteEmailIn(in *siteapi.SiteUpdateBroadcastInput) *siteapi.SiteEmailBroadcastContentInput {
	return &in.Content.OneOf.SiteEmailBroadcastContentInput
}

// SiteTelegramIn is SiteEmailIn for Telegram.
func SiteTelegramIn(in *siteapi.SiteUpdateBroadcastInput) *siteapi.SiteTelegramBroadcastContentInput {
	return &in.Content.OneOf.SiteTelegramBroadcastContentInput
}

// SiteEmailContent is the email content of a Broadcast create on the site API's email endpoint
// (ADR 0210), its Channel set, so a test writes only the fields it is about.
func SiteEmailContent(c siteapi.EmailBroadcastContentInput) siteapi.OptEmailBroadcastContentInput {
	c.Channel = siteapi.EmailBroadcastContentInputChannelEmail
	return siteapi.NewOptEmailBroadcastContentInput(c)
}

// SiteEmailEdit is the update body of an email Broadcast on the site API's email endpoint
// (ADR 0210), as its editor writes it: the Broadcast as that endpoint reads it, changed by edit, as
// SiteEdit.
func SiteEmailEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateEmailBroadcastInput)) *siteapi.SiteUpdateEmailBroadcastInput {
	tb.Helper()
	b, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: siteapi.EntityId(workspaceID), ID: siteapi.EntityId(id)})
	if err != nil {
		tb.Fatalf("read email broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateEmailBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// SiteSMSEdit is the update body of an SMS Broadcast on the site API's SMS endpoint (ADR 0210), as
// its editor writes it: the Broadcast as that endpoint reads it, changed by edit, as SiteEdit.
func SiteSMSEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateSmsBroadcastInput)) *siteapi.SiteUpdateSmsBroadcastInput {
	tb.Helper()
	b, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: siteapi.EntityId(workspaceID), ID: siteapi.EntityId(id)})
	if err != nil {
		tb.Fatalf("read SMS broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateSmsBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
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

// SiteLocal is the local date and time the console schedules at (ADR 0206) for the moment t, as the
// clock of a Workspace with no time zone of its own reads it: UTC, in whole minutes.
func SiteLocal(t time.Time) siteapi.LocalDateTime {
	return siteapi.LocalDateTime(t.UTC().Format("2006-01-02T15:04"))
}
