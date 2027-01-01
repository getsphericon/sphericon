package resources

import (
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The parts of a Broadcast series (ADR 0135) goverter does not write: a version a series lacks, a value the
// contract has as null, and the content of each Channel (ADR 0210).

func broadcastSeriesSummary(c Converter, v series.View) externalapi.BroadcastSeriesSummary {
	return c.BroadcastSeriesToSummary(v)
}

// seriesETag is the Revision of the series, which a later write names (ADR 0222).
func seriesETag(v series.View) string { return etag.Of(v.Series.Revision) }

// hasSeriesVersion says whether the series has the version.
func hasSeriesVersion(v *ent.BroadcastSeriesVersion) bool { return v != nil }

// nilIssue is the issue an occurrence made, null when it was skipped.
func nilIssue(c Converter, v *broadcasts.View) externalapi.NilBroadcastSummary {
	return convert.NilVia[externalapi.NilBroadcastSummary](v, c.BroadcastToSummary)
}

// nilSkipReason is why an occurrence was skipped, null when it made an issue.
func nilSkipReason(c Converter, v *seriesdef.SkipReason) externalapi.NilBroadcastSeriesSkipReason {
	return convert.NilVia[externalapi.NilBroadcastSeriesSkipReason](v, c.BroadcastSeriesSkipReasonToResource)
}

// weekdaysOut is the days of a weekly schedule, an empty list on a monthly one.
func weekdaysOut(c Converter, days []localcalendar.Weekday) []externalapi.Weekday {
	return lo.Map(days, func(d localcalendar.Weekday, _ int) externalapi.Weekday { return c.WeekdayToResource(d) })
}

// nilDayOfMonth is the day of a monthly schedule, null on a weekly one.
func nilDayOfMonth(day int) externalapi.NilBroadcastSeriesDayOfMonth {
	if day == 0 {
		return externalapi.NilBroadcastSeriesDayOfMonth{Null: true}
	}
	return externalapi.NewNilBroadcastSeriesDayOfMonth(externalapi.BroadcastSeriesDayOfMonth(narrow.Int32(day)))
}

// dayOfMonthIn is the day of a monthly schedule, 0 on a weekly one.
func dayOfMonthIn(o externalapi.NilBroadcastSeriesDayOfMonth) int { return int(o.Or(0)) }

// weekdaysIn is the days of a weekly schedule.
func weekdaysIn(c Inputs, days []externalapi.Weekday) []localcalendar.Weekday {
	return lo.Map(days, func(d externalapi.Weekday, _ int) localcalendar.Weekday { return c.WeekdayIn(d) })
}

func seriesMaxItems(n int) externalapi.BroadcastSeriesMaxItems {
	return externalapi.BroadcastSeriesMaxItems(narrow.Int32(n))
}

func seriesMaxItemsIn(n externalapi.BroadcastSeriesMaxItems) int { return int(n) }

func nilSeriesFeedURL(v *string) externalapi.NilBroadcastSeriesFeedURL {
	return externalapi.NewNilBroadcastSeriesFeedURLFromPtr((*externalapi.BroadcastSeriesFeedURL)(v))
}

func seriesFeedURLIn(o externalapi.OptNilBroadcastSeriesFeedURL) *string { return (*string)(o.Ptr()) }

func seriesPageIn(p externalapi.BroadcastSeriesListParams) pagination.Params {
	return pagination.ParamsOf(p.Page, p.PageSize)
}

func emailSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) externalapi.EmailBroadcastSeriesContent {
	return c.EmailBroadcastSeriesContentToResource(v.Content)
}

func emailSeriesContentChannel(seriesdef.Content) externalapi.EmailBroadcastSeriesContentChannel {
	return externalapi.EmailBroadcastSeriesContentChannelEmail
}

func emailSeriesChannel(series.View) externalapi.EmailBroadcastSeriesResourceChannel {
	return externalapi.EmailBroadcastSeriesResourceChannelEmail
}

func emailSeriesVersion(c Converter, v *ent.BroadcastSeriesVersion) externalapi.NilEmailBroadcastSeriesVersion {
	if v == nil {
		return externalapi.NilEmailBroadcastSeriesVersion{Null: true}
	}
	return externalapi.NewNilEmailBroadcastSeriesVersion(c.EmailBroadcastSeriesVersionToResource(v))
}

func emailSeriesResource(c Converter, v series.View) externalapi.EmailBroadcastSeriesResource {
	return c.EmailBroadcastSeriesToResource(v)
}

func emailSeriesLocation(v series.View) string {
	return apilinks.EmailBroadcastSeriesGet(convert.ID[string](v.Series.ID)).String()
}

func emailSeriesContentIn(c Inputs, in externalapi.EmailBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	content := c.EmailBroadcastVariantIn(in.Content)
	content.FromEmail = nilEmailPtrIn(in.FromEmail)
	return content
}

func emailSeriesCreateChannel(*externalapi.CreateEmailBroadcastSeriesInput) channels.Channel {
	return channels.Email
}

// emailSeriesDefinitionPtr is the draft an update writes, nil when it keeps the stored one.
func emailSeriesDefinitionPtr(c Inputs, o externalapi.OptEmailBroadcastSeriesDefinitionInput) *series.Definition {
	return convert.PtrVia(o, c.EmailBroadcastSeriesDefinition)
}

func smsSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) externalapi.SMSBroadcastSeriesContent {
	return c.SmsBroadcastSeriesContentToResource(v.Content)
}

func smsSeriesContentChannel(seriesdef.Content) externalapi.SMSBroadcastSeriesContentChannel {
	return externalapi.SMSBroadcastSeriesContentChannelSMS
}

func smsSeriesChannel(series.View) externalapi.SMSBroadcastSeriesResourceChannel {
	return externalapi.SMSBroadcastSeriesResourceChannelSMS
}

func smsSeriesVersion(c Converter, v *ent.BroadcastSeriesVersion) externalapi.NilSMSBroadcastSeriesVersion {
	if v == nil {
		return externalapi.NilSMSBroadcastSeriesVersion{Null: true}
	}
	return externalapi.NewNilSMSBroadcastSeriesVersion(c.SmsBroadcastSeriesVersionToResource(v))
}

func smsSeriesResource(c Converter, v series.View) externalapi.SMSBroadcastSeriesResource {
	return c.SmsBroadcastSeriesToResource(v)
}

func smsSeriesLocation(v series.View) string {
	return apilinks.SMSBroadcastSeriesGet(convert.ID[string](v.Series.ID)).String()
}

func smsSeriesContentIn(c Inputs, in externalapi.SMSBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return c.SmsBroadcastVariantIn(in.Content)
}

func smsSeriesCreateChannel(*externalapi.CreateSMSBroadcastSeriesInput) channels.Channel {
	return channels.SMS
}

// smsSeriesDefinitionPtr is the draft an update writes, nil when it keeps the stored one.
func smsSeriesDefinitionPtr(c Inputs, o externalapi.OptSMSBroadcastSeriesDefinitionInput) *series.Definition {
	return convert.PtrVia(o, c.SmsBroadcastSeriesDefinition)
}

func whatsAppSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) externalapi.WhatsAppBroadcastSeriesContent {
	return c.WhatsAppBroadcastSeriesContentToResource(v.Content)
}

func whatsAppSeriesContentChannel(seriesdef.Content) externalapi.WhatsAppBroadcastSeriesContentChannel {
	return externalapi.WhatsAppBroadcastSeriesContentChannelWhatsapp
}

func whatsAppSeriesChannel(series.View) externalapi.WhatsAppBroadcastSeriesResourceChannel {
	return externalapi.WhatsAppBroadcastSeriesResourceChannelWhatsapp
}

func whatsAppSeriesVersion(c Converter, v *ent.BroadcastSeriesVersion) externalapi.NilWhatsAppBroadcastSeriesVersion {
	if v == nil {
		return externalapi.NilWhatsAppBroadcastSeriesVersion{Null: true}
	}
	return externalapi.NewNilWhatsAppBroadcastSeriesVersion(c.WhatsAppBroadcastSeriesVersionToResource(v))
}

func whatsAppSeriesResource(c Converter, v series.View) externalapi.WhatsAppBroadcastSeriesResource {
	return c.WhatsAppBroadcastSeriesToResource(v)
}

func whatsAppSeriesLocation(v series.View) string {
	return apilinks.WhatsappBroadcastSeriesGet(convert.ID[string](v.Series.ID)).String()
}

func whatsAppSeriesContentIn(c Inputs, in externalapi.WhatsAppBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return broadcasts.WhatsAppContentInput{Content: convert.PtrVia(in.Content.Content, c.WhatsAppContent)}
}

func whatsAppSeriesCreateChannel(*externalapi.CreateWhatsAppBroadcastSeriesInput) channels.Channel {
	return channels.WhatsApp
}

// whatsAppSeriesDefinitionPtr is the draft an update writes, nil when it keeps the stored one.
func whatsAppSeriesDefinitionPtr(c Inputs, o externalapi.OptWhatsAppBroadcastSeriesDefinitionInput) *series.Definition {
	return convert.PtrVia(o, c.WhatsAppBroadcastSeriesDefinition)
}

func telegramSeriesContent(c Converter, v *ent.BroadcastSeriesVersion) externalapi.TelegramBroadcastSeriesContent {
	return c.TelegramBroadcastSeriesContentToResource(v.Content)
}

func telegramSeriesContentChannel(seriesdef.Content) externalapi.TelegramBroadcastSeriesContentChannel {
	return externalapi.TelegramBroadcastSeriesContentChannelTelegram
}

func telegramSeriesChannel(series.View) externalapi.TelegramBroadcastSeriesResourceChannel {
	return externalapi.TelegramBroadcastSeriesResourceChannelTelegram
}

func telegramSeriesVersion(c Converter, v *ent.BroadcastSeriesVersion) externalapi.NilTelegramBroadcastSeriesVersion {
	if v == nil {
		return externalapi.NilTelegramBroadcastSeriesVersion{Null: true}
	}
	return externalapi.NewNilTelegramBroadcastSeriesVersion(c.TelegramBroadcastSeriesVersionToResource(v))
}

func telegramSeriesResource(c Converter, v series.View) externalapi.TelegramBroadcastSeriesResource {
	return c.TelegramBroadcastSeriesToResource(v)
}

func telegramSeriesLocation(v series.View) string {
	return apilinks.TelegramBroadcastSeriesGet(convert.ID[string](v.Series.ID)).String()
}

func telegramSeriesContentIn(c Inputs, in externalapi.TelegramBroadcastSeriesDefinitionInput) broadcasts.ContentInput {
	return c.TelegramBroadcastVariantIn(in.Content)
}

func telegramSeriesCreateChannel(*externalapi.CreateTelegramBroadcastSeriesInput) channels.Channel {
	return channels.Telegram
}

// telegramSeriesDefinitionPtr is the draft an update writes, nil when it keeps the stored one.
func telegramSeriesDefinitionPtr(c Inputs, o externalapi.OptTelegramBroadcastSeriesDefinitionInput) *series.Definition {
	return convert.PtrVia(o, c.TelegramBroadcastSeriesDefinition)
}
