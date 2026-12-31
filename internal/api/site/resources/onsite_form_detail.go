package resources

import (
	"github.com/go-faster/jx"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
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
		Priority:           convert.OptVia[siteapi.OptSiteOnsiteFormPriority](lo.EmptyableToPtr(rules.Priority), c.OnsiteFormPriority),
		CloseFrequency:     convert.OptVia[siteapi.OptSiteOnsiteFormCloseFrequency](lo.EmptyableToPtr(rules.CloseFrequency), c.OnsiteFormCloseFrequency),
		CloseFrequencyDays: convert.OptNonZero[siteapi.OptInt32](rules.CloseFrequencyDays),
		DelaySeconds:       convert.OptNonZero[siteapi.OptInt32](rules.DelaySeconds),
		URLInclude:         editableFormURLRule(c, rules.URLInclude),
		URLExclude:         editableFormURLRule(c, rules.URLExclude),
		Device:             convert.OptVia[siteapi.OptSiteOnsiteFormDevice](lo.EmptyableToPtr(rules.Device), c.OnsiteFormDevice),
		Visitor:            convert.OptVia[siteapi.OptFormVisitKind](lo.EmptyableToPtr(rules.Visitor), c.OnsiteFormVisit),
		EntryReferrer:      editableFormURLRule(c, rules.EntryReferrer),
		Manual:             convert.OptNonZero[siteapi.OptBool](rules.Manual),
		ShowPopupDirectly:  convert.OptNonZero[siteapi.OptBool](rules.ShowPopupDirectly),
		ScrollPercent:      convert.OptNonZero[siteapi.OptInt32](rules.ScrollPercent),
		ExitIntent:         convert.OptNonZero[siteapi.OptBool](rules.ExitIntent),
		ClickSelector:      convert.OptNonZero[siteapi.OptString](rules.ClickSelector),
		MinPages:           convert.OptNonZero[siteapi.OptInt32](rules.MinPages),
		Event:              convert.OptNonZero[siteapi.OptString](rules.Event),
		SegmentVersion:     nilVersionNumber(version.SegmentVersion),
	}
	if segment := version.SegmentID; segment != nil {
		def.SegmentID.SetTo(convert.ID[siteapi.EntityID](*segment))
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

// nilAfterSubmit is null for a form that asks for no email.
func nilAfterSubmit(c Converter, v *onsiteforms.AfterSubmit) siteapi.NilSiteOnsiteFormAfterSubmit {
	return convert.NilVia[siteapi.NilSiteOnsiteFormAfterSubmit](v, c.OnsiteFormAfterSubmitToResource)
}

// nilLiveSegment is the Segment version the live version of the form pinned at Publish, which a
// draft hides (ADR 0316): null while nothing is published or the audience selects no Segment.
func nilLiveSegment(form *ent.OnsiteForm) siteapi.NilSiteOnsiteFormLiveSegment {
	live := form.LiveVersion()
	if live == nil || live.SegmentID == nil || live.SegmentVersion == nil {
		return siteapi.NilSiteOnsiteFormLiveSegment{Null: true}
	}
	return siteapi.NewNilSiteOnsiteFormLiveSegment(siteapi.SiteOnsiteFormLiveSegment{
		SegmentID:      convert.ID[siteapi.EntityID](*live.SegmentID),
		SegmentVersion: siteapi.VersionNumber(*live.SegmentVersion),
	})
}

func editableFormURLRule(c Converter, rule onsiteformdef.URLRule) siteapi.OptSiteOnsiteFormReadURLRule {
	var operator siteapi.SiteOnsiteFormURLMatch
	if rule.Operator != "" {
		operator = c.OnsiteFormURLMatch(rule.Operator)
	}
	return convert.OptNonZero[siteapi.OptSiteOnsiteFormReadURLRule](siteapi.SiteOnsiteFormReadURLRule{
		Operator: operator,
		Value:    rule.Value,
	})
}
