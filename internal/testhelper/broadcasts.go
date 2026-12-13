package testhelper

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// SiteSMSContent is the SMS content of a Broadcast create on the site API with the text given.
func SiteSMSContent(text string) siteapi.OptSmsBroadcastContentInput {
	return siteapi.NewOptSmsBroadcastContentInput(siteapi.SmsBroadcastContentInput{Channel: siteapi.SmsBroadcastContentInputChannelSMS, Text: siteapi.NewOptString(text)})
}

// SiteEmailContent is the email content of a Broadcast create on the site API's email endpoint
// (ADR 0210), its Channel set, so a test writes only the fields it is about.
func SiteEmailContent(c siteapi.EmailBroadcastContentInput) siteapi.OptEmailBroadcastContentInput {
	c.Channel = siteapi.EmailBroadcastContentInputChannelEmail
	return siteapi.NewOptEmailBroadcastContentInput(c)
}

// SiteEmailEdit is the update body of an email Broadcast on the site API's email endpoint
// (ADR 0210), as its editor writes it (ADR 0203): the Broadcast as that endpoint reads it, changed by
// edit. The update takes the read whole and ignores what it cannot write, the revision among it (ADR
// 0205, ADR 0206); a test changes only the fields it is about.
func SiteEmailEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateEmailBroadcastInput)) *siteapi.SiteUpdateEmailBroadcastInput {
	tb.Helper()
	b, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceId: EID[siteapi.EntityId](workspaceID), ID: EID[siteapi.EntityId](id)})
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
// its editor writes it: the Broadcast as that endpoint reads it, changed by edit, as SiteEmailEdit.
func SiteSMSEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateSmsBroadcastInput)) *siteapi.SiteUpdateSmsBroadcastInput {
	tb.Helper()
	b, err := c.SiteSmsBroadcastsGet(ctx, siteapi.SiteSmsBroadcastsGetParams{WorkspaceId: EID[siteapi.EntityId](workspaceID), ID: EID[siteapi.EntityId](id)})
	if err != nil {
		tb.Fatalf("read SMS broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateSmsBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// SiteTelegramEdit is SiteSMSEdit for Telegram's endpoint.
func SiteTelegramEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateTelegramBroadcastInput)) *siteapi.SiteUpdateTelegramBroadcastInput {
	tb.Helper()
	b, err := c.SiteTelegramBroadcastsGet(ctx, siteapi.SiteTelegramBroadcastsGetParams{WorkspaceId: EID[siteapi.EntityId](workspaceID), ID: EID[siteapi.EntityId](id)})
	if err != nil {
		tb.Fatalf("read Telegram broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateTelegramBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// PlaceRecipient moves the parked recipient of a Contact (Alice, Bob or Carol, parked on the archived
// Broadcast in the fixtures) onto the Broadcast and returns the recipient's id. A recipient's message
// (only Bob's has one) is made again on the Broadcast, so it takes a new id. A test that needs a
// Broadcast with exactly the recipients it names places them.
func (env *TestEnv) PlaceRecipient(ctx context.Context, broadcastID, contactID int64) int64 {
	s := env.DB.Scoped(fixtures.AcmeID)
	id := s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastArchivedID), broadcastrecipient.ContactID(contactID)).
		OnlyX(ctx).ID
	if err := s.BroadcastRecipient().UpdateOneID(id).SetBroadcastID(broadcastID).Exec(ctx); err != nil {
		panic(err)
	}
	parked, err := s.OutboundMessage().Query().Where(outboundmessage.BroadcastRecipientID(id)).Only(ctx)
	if ent.IsNotFound(err) {
		return id
	}
	if err != nil {
		panic(err)
	}
	// A message's Broadcast is written once, when the send makes the message, so the parked message
	// is made again on the Broadcast the recipient now belongs to.
	if err := s.OutboundMessage().DeleteOneID(parked.ID).Exec(ctx); err != nil {
		panic(err)
	}
	// test writes: a message's Broadcast is written once, so a recipient placed on a Broadcast,
	// a test's own among them, needs its message made there
	err = s.OutboundMessage().Create().
		SetKind(parked.Kind).
		SetIdempotencyKey(parked.IdempotencyKey).
		SetChannel(parked.Channel).
		SetDestination(parked.Destination).
		SetDeliveryState(parked.DeliveryState).
		SetNillableContactID(parked.ContactID).
		SetClaimedAt(parked.ClaimedAt).
		SetCreatedAt(parked.CreatedAt).
		SetBroadcastRecipientID(id).
		SetBroadcastID(broadcastID).
		Exec(ctx)
	if err != nil {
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

// ExternalEmailContent is the email content of a Broadcast write on the external API's email
// endpoints (ADR 0210), create and update alike, its Channel set, so a test writes only the fields
// it is about.
func ExternalEmailContent(c externalapi.EmailBroadcastContentInput) externalapi.OptEmailBroadcastContentInput {
	c.Channel = externalapi.EmailBroadcastContentInputChannelEmail
	return externalapi.NewOptEmailBroadcastContentInput(c)
}

// ExternalSMSContent is the SMS content of a Broadcast write on the external API's SMS endpoints
// (ADR 0210) with the text given.
func ExternalSMSContent(text string) externalapi.OptSmsBroadcastContentInput {
	return externalapi.NewOptSmsBroadcastContentInput(externalapi.SmsBroadcastContentInput{Channel: externalapi.SmsBroadcastContentInputChannelSMS, Text: externalapi.NewOptString(text)})
}

// ExternalTelegramContent is the Telegram content of a Broadcast write on the external API's
// Telegram endpoints (ADR 0210) with the text given.
func ExternalTelegramContent(text string) externalapi.OptTelegramBroadcastContentInput {
	return externalapi.NewOptTelegramBroadcastContentInput(externalapi.TelegramBroadcastContentInput{Channel: externalapi.TelegramBroadcastContentInputChannelTelegram, Text: externalapi.NewOptString(text)})
}
