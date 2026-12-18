package resources

import (
	"github.com/go-faster/jx"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

func editableOnsiteForm(c Converter, form *ent.OnsiteForm) siteapi.OptSiteOnsiteFormEditableDefinition {
	version := form.DraftVersion()
	if version == nil {
		version = form.LiveVersion()
	}
	if version == nil {
		return siteapi.OptSiteOnsiteFormEditableDefinition{}
	}
	rules := version.DisplayRules
	def := siteapi.SiteOnsiteFormEditableDefinition{
		Content:            jx.Raw(onsiteformdef.ContentJSON(version.Content)),
		Audience:           c.OnsiteFormAudience(version.Audience),
		Placement:          convert.OptNonZero[siteapi.OptString](rules.Placement),
		Priority:           convert.OptNonZero[siteapi.OptSiteOnsiteFormPriority](siteapi.SiteOnsiteFormPriority(rules.Priority)),
		CloseFrequency:     convert.OptNonZero[siteapi.OptSiteOnsiteFormCloseFrequency](siteapi.SiteOnsiteFormCloseFrequency(rules.CloseFrequency)),
		CloseFrequencyDays: convert.OptNonZero[siteapi.OptInt32](rules.CloseFrequencyDays),
		DelaySeconds:       convert.OptNonZero[siteapi.OptInt32](rules.DelaySeconds),
		UrlInclude:         editableFormURLRule(rules.URLInclude),
		UrlExclude:         editableFormURLRule(rules.URLExclude),
		Device:             convert.OptNonZero[siteapi.OptSiteOnsiteFormDevice](siteapi.SiteOnsiteFormDevice(rules.Device)),
		Visitor:            convert.OptNonZero[siteapi.OptFormVisitKind](siteapi.FormVisitKind(rules.Visitor)),
		EntryReferrer:      editableFormURLRule(rules.EntryReferrer),
		Manual:             convert.OptNonZero[siteapi.OptBool](rules.Manual),
		ShowPopupDirectly:  convert.OptNonZero[siteapi.OptBool](rules.ShowPopupDirectly),
		ScrollPercent:      convert.OptNonZero[siteapi.OptInt32](rules.ScrollPercent),
		ExitIntent:         convert.OptNonZero[siteapi.OptBool](rules.ExitIntent),
		ClickSelector:      convert.OptNonZero[siteapi.OptString](rules.ClickSelector),
		MinPages:           convert.OptNonZero[siteapi.OptInt32](rules.MinPages),
		Event:              convert.OptNonZero[siteapi.OptString](rules.Event),
	}
	if segment := version.SegmentID; segment != nil {
		def.SegmentId.SetTo(convert.ID[siteapi.EntityId](*segment))
	}
	if schedule := rules.Schedule; schedule != (onsiteformdef.Schedule{}) {
		def.Schedule.SetTo(siteapi.SiteOnsiteFormReadSchedule{StartsAt: schedule.StartsAt, EndsAt: schedule.EndsAt})
	}
	if campaign := rules.EntryCampaign; campaign != (onsiteformdef.EntryCampaign{}) {
		def.EntryCampaign.SetTo(siteapi.SiteOnsiteFormReadEntryCampaign{
			Source:   convert.OptNonZero[siteapi.OptString](campaign.Source),
			Medium:   convert.OptNonZero[siteapi.OptString](campaign.Medium),
			Term:     convert.OptNonZero[siteapi.OptString](campaign.Term),
			Content:  convert.OptNonZero[siteapi.OptString](campaign.Content),
			Campaign: convert.OptNonZero[siteapi.OptString](campaign.Campaign),
		})
	}
	return siteapi.NewOptSiteOnsiteFormEditableDefinition(def)
}

func editableFormURLRule(rule onsiteformdef.URLRule) siteapi.OptSiteOnsiteFormReadURLRule {
	return convert.OptNonZero[siteapi.OptSiteOnsiteFormReadURLRule](siteapi.SiteOnsiteFormReadURLRule{
		Operator: siteapi.SiteOnsiteFormURLMatch(rule.Operator),
		Value:    rule.Value,
	})
}
