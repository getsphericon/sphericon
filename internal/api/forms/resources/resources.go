// Package resources translates On-site form data to and from its generated HTTP contract.
package resources

import (
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	formsapi "github.com/getsphericon/sphericon/gen/forms"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/onsiteforms"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// Converter maps the published version and ALTCHA payload onto the generated contract.
//
// goverter:converter
// goverter:useEmptyOnNil:slice
// goverter:output:file ./converter_gen.go
// goverter:enum:unknown @panic
// goverter:extend formDocument
// goverter:extend entityKey
// goverter:extend formTimestamp
// goverter:extend formOptString
// goverter:extend optionalString
// goverter:extend formOptInt
// goverter:extend formOptBool
// goverter:extend formOptURLRule
// goverter:extend formOptDevice
// goverter:extend formOptPriority
// goverter:extend formOptFrequency
// goverter:extend formOptVisit
// goverter:extend formOptCampaign
// goverter:extend formOptTimestamp
// goverter:extend submittedFilling
// goverter:extend submittedEmail
// goverter:extend submittedFirstName
// goverter:extend submittedPermission
// goverter:extend submittedDevice
type Converter interface {
	PublishedForms(source []onsiteforms.PublicForm) []formsapi.PublishedForm
	// goverter:enum:transform value
	Format(source onsiteformdef.Format) formsapi.SiteOnsiteFormFormat
	// goverter:enum:transform value
	Device(source formsapi.SiteOnsiteFormDevice) onsiteformdef.FigureDevice
	// goverter:enum:transform value
	RuleDevice(source onsiteformdef.Device) formsapi.SiteOnsiteFormDevice
	// goverter:enum:transform value
	RuleVisit(source onsiteformdef.Visit) formsapi.FormVisitKind
	// goverter:enum:transform value
	RulePriority(source onsiteformdef.Priority) formsapi.SiteOnsiteFormPriority
	// goverter:enum:transform value
	RuleCloseFrequency(source onsiteformdef.CloseFrequency) formsapi.SiteOnsiteFormCloseFrequency
	// goverter:enum:transform value
	RuleURLMatch(source onsiteformdef.URLMatch) formsapi.SiteOnsiteFormURLMatch
	// goverter:enum:transform value
	Audience(source onsiteforms.PublicAudience) formsapi.FormPublicAudience
	DisplayRules(source onsiteformdef.Rules) formsapi.FormDisplayRules
	PublishedContent(source onsiteforms.PublicContent) formsapi.PublishedFormContent
	PreviewContent(source onsiteforms.PreviewContent) formsapi.FormPreviewContent
	// goverter:map SignedChallenge Parameters
	// goverter:map SignedChallenge.Signature Signature
	Challenge(source onsiteforms.Challenge) formsapi.FormChallenge
	// goverter:map . Data
	ChallengeParameters(source onsiteforms.SignedChallenge) formsapi.FormChallengeParameters
	// goverter:map SubmissionID FillingID
	Filling(source formsapi.FormChallengeCreateParams) onsiteforms.Filling
	// goverter:map Challenge SignedChallenge
	// goverter:autoMap Solution
	Proof(source formsapi.FormProof) onsiteforms.Proof
	// goverter:autoMap Parameters
	// goverter:autoMap Parameters.Data
	SignedChallenge(source formsapi.FormSignedChallenge) onsiteforms.SignedChallenge
	// goverter:map EntryCampaign.Value EntryCampaign
	ResponseContext(source formsapi.FormResponseContext) onsiteforms.ResponseContext
	// goverter:matchIgnoreCase
	// goverter:map . Filling | submittedFilling
	// goverter:map Context.Value Context
	Submission(source formsapi.FormSubmitInput) onsiteforms.Submission
}

func entityKey(id formsapi.EntityID) int64 { return convert.Key(id) }

func submittedFilling(source formsapi.FormSubmitInput) onsiteforms.Filling {
	return onsiteforms.Filling{ID: convert.Key(source.ID), Version: convert.Key(source.Version), FillingID: source.SubmissionID}
}

func submittedEmail(source formsapi.OptEmailAddress) string { return string(source.Or("")) }

func submittedFirstName(source formsapi.OptString) *string { return source.Ptr() }

func submittedPermission(source formsapi.OptBool) *bool { return source.Ptr() }

// submittedDevice is the Device the visitor reports, unknown (the zero value) when it reports none.
func submittedDevice(c Converter, source formsapi.OptSiteOnsiteFormDevice) onsiteformdef.FigureDevice {
	if value, ok := source.Get(); ok {
		return c.Device(value)
	}
	return ""
}

func formTimestamp(source time.Time) formsapi.Timestamp { return formsapi.Timestamp(source) }

func formOptString(source string) formsapi.OptString {
	return formsapi.OptString{Value: source, Set: source != ""}
}

func formOptInt(source int32) formsapi.OptInt32 {
	return formsapi.OptInt32{Value: source, Set: source != 0}
}

func formOptBool(source bool) formsapi.OptBool {
	return formsapi.OptBool{Value: source, Set: source}
}

func formOptURLRule(c Converter, source onsiteformdef.URLRule) formsapi.OptSiteOnsiteFormURLRule {
	var operator formsapi.SiteOnsiteFormURLMatch
	if source.Operator != "" {
		operator = c.RuleURLMatch(source.Operator)
	}
	return formsapi.OptSiteOnsiteFormURLRule{
		Value: formsapi.SiteOnsiteFormURLRule{Operator: operator, Value: source.Value},
		Set:   source != (onsiteformdef.URLRule{}),
	}
}

func formOptDevice(c Converter, source onsiteformdef.Device) formsapi.OptSiteOnsiteFormDevice {
	return convert.OptVia[formsapi.OptSiteOnsiteFormDevice](lo.EmptyableToPtr(source), c.RuleDevice)
}

func formOptPriority(c Converter, source onsiteformdef.Priority) formsapi.OptSiteOnsiteFormPriority {
	return convert.OptVia[formsapi.OptSiteOnsiteFormPriority](lo.EmptyableToPtr(source), c.RulePriority)
}

func formOptFrequency(c Converter, source onsiteformdef.CloseFrequency) formsapi.OptSiteOnsiteFormCloseFrequency {
	return convert.OptVia[formsapi.OptSiteOnsiteFormCloseFrequency](lo.EmptyableToPtr(source), c.RuleCloseFrequency)
}

func formOptVisit(c Converter, source onsiteformdef.Visit) formsapi.OptFormVisitKind {
	return convert.OptVia[formsapi.OptFormVisitKind](lo.EmptyableToPtr(source), c.RuleVisit)
}

func formOptCampaign(source onsiteformdef.EntryCampaign) formsapi.OptFormEntryCampaign {
	return formsapi.OptFormEntryCampaign{
		Value: formsapi.FormEntryCampaign{
			Source: formOptString(source.Source), Medium: formOptString(source.Medium), Campaign: formOptString(source.Campaign),
			Term: formOptString(source.Term), Content: formOptString(source.Content),
		},
		Set: source != (onsiteformdef.EntryCampaign{}),
	}
}

func formOptTimestamp(source *time.Time) formsapi.OptTimestamp {
	if source == nil {
		return formsapi.OptTimestamp{}
	}
	return formsapi.NewOptTimestamp(formTimestamp(*source))
}

func formDocument(content onsiteformdef.Content) jx.Raw {
	return jx.Raw(onsiteformdef.ContentJSON(content))
}

func optionalString(source formsapi.OptString) string { return source.Or("") }
