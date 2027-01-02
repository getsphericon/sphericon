package resources

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
)

// The parts of a Broadcast series (ADR 0135) goverter does not write: a version a series lacks, a value the
// contract has as null, and the content of each Channel (ADR 0210).

func nilSeriesVersionNumber(v *ent.BroadcastSeriesVersion) siteapi.NilInt32 {
	if v == nil {
		return siteapi.NilInt32{Null: true}
	}
	return siteapi.NewNilInt32(narrow.Int32(v.Version))
}

// shownSeriesSchedule is when the live version sends, or the draft of a series never published.
func shownSeriesSchedule(c Converter, v series.View) siteapi.BroadcastSeriesSchedule {
	return c.BroadcastSeriesScheduleToResource(v.Shown().Schedule)
}

// shownSeriesFeedURL is the feed the live version reads, or the draft of a series never published.
func shownSeriesFeedURL(v series.View) siteapi.NilBroadcastSeriesFeedURL {
	return nilSeriesFeedURL(v.Shown().FeedURL)
}

func seriesPublicationDecision(c Converter, v series.View) siteapi.SitePublicationDecision {
	return c.PublicationDecisionToResource(series.PublicationDecision(v.Series))
}

// nilSeriesLiveSegment is the Segment version the series sends to, null before the first Publish.
func nilSeriesLiveSegment(c Converter, v *series.LiveSegment) siteapi.NilSiteBroadcastSeriesLiveSegment {
	return convert.NilVia[siteapi.NilSiteBroadcastSeriesLiveSegment](v, c.BroadcastSeriesLiveSegmentToResource)
}

// nilIssue is the issue an occurrence made, null when it was skipped.
func nilIssue(c Converter, v *broadcasts.View) siteapi.NilSiteBroadcastSummary {
	return convert.NilVia[siteapi.NilSiteBroadcastSummary](v, c.BroadcastToSummary)
}

// nilSkipReason is why an occurrence was skipped, null when it made an issue.
func nilSkipReason(c Converter, v *seriesdef.SkipReason) siteapi.NilBroadcastSeriesSkipReason {
	return convert.NilVia[siteapi.NilBroadcastSeriesSkipReason](v, c.BroadcastSeriesSkipReasonToResource)
}

// weekdaysOut is the days of a weekly schedule, an empty list on a monthly one.
func weekdaysOut(c Converter, days []localcalendar.Weekday) []siteapi.Weekday {
	return lo.Map(days, func(d localcalendar.Weekday, _ int) siteapi.Weekday { return c.WeekdayToResource(d) })
}

// nilDayOfMonth is the day of a monthly schedule, null on a weekly one.
func nilDayOfMonth(day int) siteapi.NilBroadcastSeriesDayOfMonth {
	if day == 0 {
		return siteapi.NilBroadcastSeriesDayOfMonth{Null: true}
	}
	return siteapi.NewNilBroadcastSeriesDayOfMonth(siteapi.BroadcastSeriesDayOfMonth(narrow.Int32(day)))
}

// dayOfMonthIn is the day of a monthly schedule, 0 on a weekly one.
func dayOfMonthIn(o siteapi.NilBroadcastSeriesDayOfMonth) int { return int(o.Or(0)) }

// weekdaysIn is the days of a weekly schedule.
func weekdaysIn(c Inputs, days []siteapi.Weekday) []localcalendar.Weekday {
	return lo.Map(days, func(d siteapi.Weekday, _ int) localcalendar.Weekday { return c.WeekdayIn(d) })
}

func seriesMaxItems(n int) siteapi.BroadcastSeriesMaxItems {
	return siteapi.BroadcastSeriesMaxItems(narrow.Int32(n))
}

func seriesMaxItemsIn(n siteapi.BroadcastSeriesMaxItems) int { return int(n) }

// seriesRefIn is a row a series is pointed at, nil for none.
func seriesRefIn(o siteapi.NilEntityID) *int64 { return convert.KeyPtr[siteapi.EntityID](o) }

func nilSeriesFeedURL(v *string) siteapi.NilBroadcastSeriesFeedURL {
	return siteapi.NewNilBroadcastSeriesFeedURLFromPtr((*siteapi.BroadcastSeriesFeedURL)(v))
}

func seriesFeedURLIn(o siteapi.NilBroadcastSeriesFeedURL) *string { return (*string)(o.Ptr()) }

func seriesPageIn(p siteapi.SiteBroadcastSeriesListParams) pagination.Params {
	return pagination.ParamsOf(p.Page, p.PageSize)
}

func seriesStyleIn(c Inputs, style siteapi.MessageStyleInput) *emailblocks.Style {
	return new(c.MessageStyleIn(style))
}

func seriesPreviewTextIn(v siteapi.PreviewText) string { return string(v) }

func emailSeriesDefinition(c Converter, v series.View) siteapi.SiteEmailBroadcastSeriesDefinition {
	return c.EmailBroadcastSeriesDefinitionToResource(v.Edited())
}

func emailSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) siteapi.SiteEmailBroadcastSeriesContent {
	return c.EmailBroadcastSeriesContentToResource(v.Content)
}

func emailSeriesContentChannel(seriesdef.Content) siteapi.SiteEmailBroadcastSeriesContentChannel {
	return siteapi.SiteEmailBroadcastSeriesContentChannelEmail
}

func emailSeriesContentIn(c Inputs, in siteapi.SiteEmailBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	content := c.EmailBroadcastSeriesContent(in.Content)
	content.FromEmail = lo.EmptyableToPtr(in.FromEmail)
	return content
}

// emailSeriesDefinitionPtr is the definition a save writes whole.
func emailSeriesDefinitionPtr(c Inputs, in siteapi.SiteEmailBroadcastSeriesDefinitionInput) *series.Definition {
	return new(c.EmailBroadcastSeriesDefinition(in))
}

func smsSeriesDefinition(c Converter, v series.View) siteapi.SiteSMSBroadcastSeriesDefinition {
	return c.SmsBroadcastSeriesDefinitionToResource(v.Edited())
}

func smsSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) siteapi.SiteSMSBroadcastSeriesContent {
	return c.SmsBroadcastSeriesContentToResource(v.Content)
}

func smsSeriesContentChannel(seriesdef.Content) siteapi.SiteSMSBroadcastSeriesContentChannel {
	return siteapi.SiteSMSBroadcastSeriesContentChannelSMS
}

func smsSeriesContentIn(c Inputs, in siteapi.SiteSMSBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return c.SmsBroadcastSeriesContent(in.Content)
}

// smsSeriesDefinitionPtr is the definition a save writes whole.
func smsSeriesDefinitionPtr(c Inputs, in siteapi.SiteSMSBroadcastSeriesDefinitionInput) *series.Definition {
	return new(c.SmsBroadcastSeriesDefinition(in))
}

func whatsAppSeriesDefinition(c Converter, v series.View) siteapi.SiteWhatsAppBroadcastSeriesDefinition {
	return c.WhatsAppBroadcastSeriesDefinitionToResource(v.Edited())
}

func whatsAppSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) siteapi.SiteWhatsAppBroadcastSeriesContent {
	return c.WhatsAppBroadcastSeriesContentToResource(v.Content)
}

func whatsAppSeriesContentChannel(seriesdef.Content) siteapi.SiteWhatsAppBroadcastSeriesContentChannel {
	return siteapi.SiteWhatsAppBroadcastSeriesContentChannelWhatsapp
}

func whatsAppSeriesContentIn(c Inputs, in siteapi.SiteWhatsAppBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(in.Content.Content, c.WhatsAppContent)}
}

// whatsAppSeriesDefinitionPtr is the definition a save writes whole.
func whatsAppSeriesDefinitionPtr(c Inputs, in siteapi.SiteWhatsAppBroadcastSeriesDefinitionInput) *series.Definition {
	return new(c.WhatsAppBroadcastSeriesDefinition(in))
}

func telegramSeriesDefinition(c Converter, v series.View) siteapi.SiteTelegramBroadcastSeriesDefinition {
	return c.TelegramBroadcastSeriesDefinitionToResource(v.Edited())
}

func telegramSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) siteapi.SiteTelegramBroadcastSeriesContent {
	return c.TelegramBroadcastSeriesContentToResource(v.Content)
}

func telegramSeriesContentChannel(seriesdef.Content) siteapi.SiteTelegramBroadcastSeriesContentChannel {
	return siteapi.SiteTelegramBroadcastSeriesContentChannelTelegram
}

func telegramSeriesContentIn(c Inputs, in siteapi.SiteTelegramBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return c.TelegramBroadcastSeriesContent(in.Content)
}

// telegramSeriesDefinitionPtr is the definition a save writes whole.
func telegramSeriesDefinitionPtr(c Inputs, in siteapi.SiteTelegramBroadcastSeriesDefinitionInput) *series.Definition {
	return new(c.TelegramBroadcastSeriesDefinition(in))
}
