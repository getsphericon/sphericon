package testhelper

import (
	"context"
	"testing"
	"time"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// SiteSMSContent is the SMS content of a Broadcast create on the site API with the text given.
func SiteSMSContent(text string) siteapi.OptSMSBroadcastContentInput {
	return siteapi.NewOptSMSBroadcastContentInput(siteapi.SMSBroadcastContentInput{Channel: siteapi.SMSBroadcastContentInputChannelSMS, Text: siteapi.NewOptString(text)})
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
	b, err := c.SiteEmailBroadcastsGet(ctx, siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: EID[siteapi.EntityID](workspaceID), BroadcastID: EID[siteapi.EntityID](id)})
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
func SiteSMSEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateSMSBroadcastInput)) *siteapi.SiteUpdateSMSBroadcastInput {
	tb.Helper()
	b, err := c.SiteSMSBroadcastsGet(ctx, siteapi.SiteSMSBroadcastsGetParams{WorkspaceID: EID[siteapi.EntityID](workspaceID), BroadcastID: EID[siteapi.EntityID](id)})
	if err != nil {
		tb.Fatalf("read SMS broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateSMSBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// SiteTelegramEdit is SiteSMSEdit for Telegram's endpoint.
func SiteTelegramEdit(ctx context.Context, tb testing.TB, c *siteapi.Client, workspaceID, id int64, edit func(*siteapi.SiteUpdateTelegramBroadcastInput)) *siteapi.SiteUpdateTelegramBroadcastInput {
	tb.Helper()
	b, err := c.SiteTelegramBroadcastsGet(ctx, siteapi.SiteTelegramBroadcastsGetParams{WorkspaceID: EID[siteapi.EntityID](workspaceID), BroadcastID: EID[siteapi.EntityID](id)})
	if err != nil {
		tb.Fatalf("read Telegram broadcast %d: %v", id, err)
	}
	in := Resend[siteapi.SiteUpdateTelegramBroadcastInput](tb, b)
	if edit != nil {
		edit(&in)
	}
	return &in
}

// RecipientOf is the id of the recipient a Contact has on a Broadcast of the fixtures: the Dispatch and
// Muted Workspaces hold sending Broadcasts whose recipients are already placed (BroadcastDispatchAC has
// Alice and Carol), so a test that needs exactly the recipients it names takes the Broadcast that has them.
func (env *TestEnv) RecipientOf(ctx context.Context, broadcastID, contactID int64) int64 {
	return env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(broadcastID), broadcastrecipient.ContactID(contactID)).
		OnlyX(ctx).ID
}

// SiteLocal is the local date and time the console schedules at (ADR 0206) for the moment t, as the
// clock of a Workspace with no time zone of its own reads it: UTC, in whole minutes.
func SiteLocal(t time.Time) siteapi.LocalDateTime {
	return siteapi.LocalDateTime(t.UTC().Format("2006-01-02T15:04"))
}

// SiteMoment is the console's schedule (ADR 0157) at the moment t, read as SiteLocal reads it.
func SiteMoment(t time.Time) siteapi.SiteBroadcastScheduleInput {
	return siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewSiteMomentScheduleInputSiteBroadcastScheduleInputSum(
		siteapi.SiteMomentScheduleInput{Kind: siteapi.SiteMomentScheduleInputKindMoment, At: SiteLocal(t)})}
}

// SiteLocalTime is the console's local-time schedule (ADR 0157): the time of day ("10:00") on the
// date of date, reached in each Recipient's time zone.
func SiteLocalTime(date time.Time, timeOfDay string) siteapi.SiteBroadcastScheduleInput {
	return siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewLocalTimeScheduleInputSiteBroadcastScheduleInputSum(
		siteapi.LocalTimeScheduleInput{Kind: siteapi.LocalTimeScheduleInputKindLocalTime, Date: date, Time: siteapi.LocalTime(timeOfDay)})}
}

// ExternalMoment is the External API's and MCP's schedule (ADR 0157) at the instant t.
func ExternalMoment(t time.Time) externalapi.BroadcastScheduleInput {
	return externalapi.BroadcastScheduleInput{OneOf: externalapi.NewMomentScheduleInputBroadcastScheduleInputSum(
		externalapi.MomentScheduleInput{Kind: externalapi.MomentScheduleInputKindMoment, At: externalapi.Timestamp(t)})}
}

// ExternalLocalTime is the External API's and MCP's local-time schedule (ADR 0157): the time of day
// ("10:00") on the date of t, reached in each Recipient's time zone.
func ExternalLocalTime(date time.Time, timeOfDay string) externalapi.BroadcastScheduleInput {
	return externalapi.BroadcastScheduleInput{OneOf: externalapi.NewLocalTimeScheduleInputBroadcastScheduleInputSum(
		externalapi.LocalTimeScheduleInput{Kind: externalapi.LocalTimeScheduleInputKindLocalTime, Date: date, Time: externalapi.LocalTime(timeOfDay)})}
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
func ExternalSMSContent(text string) externalapi.OptSMSBroadcastContentInput {
	return externalapi.NewOptSMSBroadcastContentInput(externalapi.SMSBroadcastContentInput{Channel: externalapi.SMSBroadcastContentInputChannelSMS, Text: externalapi.NewOptString(text)})
}

// ExternalTelegramContent is the Telegram content of a Broadcast write on the external API's
// Telegram endpoints (ADR 0210) with the text given.
func ExternalTelegramContent(text string) externalapi.OptTelegramBroadcastContentInput {
	return externalapi.NewOptTelegramBroadcastContentInput(externalapi.TelegramBroadcastContentInput{Channel: externalapi.TelegramBroadcastContentInputChannelTelegram, Text: externalapi.NewOptString(text)})
}
