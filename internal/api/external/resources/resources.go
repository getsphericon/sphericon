// Package resources holds goverter-generated mappers from ent entities to
// external API resources, plus the custom conversions goverter cannot infer.
// The generated implementation (ConverterImpl) lives in converter_gen.go;
// consumers instantiate it (see internal/api/external).
package resources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/go-faster/jx"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/domain/contacts/condition"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactconsent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eligibility"
	"github.com/getsphericon/sphericon/internal/domain/contacts/engagementtracking"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/segments"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/adlinks"
	"github.com/getsphericon/sphericon/internal/domain/content/brandkits"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationpeople"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/domain/insights/auditlog"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/series"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/workspaceresults"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspend"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/businesseventdeliveries"
	"github.com/getsphericon/sphericon/internal/domain/sending/confirmationrequests"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/frequencycap"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/mailboxproviders"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingrules"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingwindow"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/domain/sending/syncedrecords"
	"github.com/getsphericon/sphericon/internal/domain/sending/trackingdomains"
	"github.com/getsphericon/sphericon/internal/infra/events/eventlogpage"
	"github.com/getsphericon/sphericon/internal/infra/httpcall"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/apilinks"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/contenthosts"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/emailrender"
	"github.com/getsphericon/sphericon/internal/kernel/etag"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/messagefailure"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/narrow"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/kernel/postaladdress"
	"github.com/getsphericon/sphericon/internal/kernel/ratio"
	"github.com/getsphericon/sphericon/internal/kernel/rulewords"
	"github.com/getsphericon/sphericon/internal/kernel/statistics"
	"github.com/getsphericon/sphericon/internal/usecase/analyticsreport"
	"github.com/getsphericon/sphericon/internal/usecase/consentview"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/usecase/organizationprovisioning"
	"github.com/getsphericon/sphericon/internal/usecase/segmentuses"
	"github.com/getsphericon/sphericon/internal/usecase/teammembers"
	"github.com/getsphericon/sphericon/internal/usecase/workspaceview"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/authorkind"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/createdvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/customerimportmode"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/deferralcause"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/entrypolicy"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/exactjson"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/httpspec"
	"github.com/getsphericon/sphericon/internal/vocabulary/imagetype"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/seriesdef"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/telegram"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingconsent"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackinghost"
	"github.com/getsphericon/sphericon/internal/vocabulary/unsubscribevia"
	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptoutcome"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
	"github.com/getsphericon/sphericon/internal/vocabulary/whatsappmessage"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnermetric"
	"github.com/getsphericon/sphericon/internal/vocabulary/winnerverdict"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
	"github.com/getsphericon/sphericon/libs/calendar/window"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocks"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// hasAutomationVersion says whether the Automation has the version.
func hasAutomationVersion(v *ent.AutomationVersion) bool { return v != nil }

// automationVersionOrNull is a version of the Automation, or null when it has none.
func automationVersionOrNull(c Converter, v *ent.AutomationVersion) (externalapi.NilAutomationVersion, error) {
	if v == nil {
		return externalapi.NilAutomationVersion{Null: true}, nil
	}
	res, err := c.AutomationVersionToResource(v)
	if err != nil {
		return externalapi.NilAutomationVersion{}, err
	}
	return externalapi.NewNilAutomationVersion(res), nil
}

func automationStructuralWarnings(c Converter, v *ent.AutomationVersion) []externalapi.AutomationStructuralWarning {
	return c.AutomationStructuralWarningsToResources(automations.StructuralWarnings(v))
}

func structuralWarningSetting(c Converter, setting automations.WarningSetting) externalapi.OptAutomationWarningSetting {
	return convert.OptVia[externalapi.OptAutomationWarningSetting](lo.EmptyableToPtr(setting), c.AutomationWarningSetting)
}

// automationPath maps a version's steps into the typed path DTO, through the automations module's
// masked view of each step.
func automationPath(c Converter, steps automationstep.Path) (externalapi.AutomationPath, error) {
	view, err := automations.View(steps)
	if err != nil {
		return externalapi.AutomationPath{}, err
	}
	return c.AutomationPathToResource(view)
}

// stepViews wraps each Step's view in the arm of its kind (stepSum), and wrap puts the arm in the
// union of the path the Steps are on.
func stepViews[T any](c Converter, views []automations.StepView, wrap func(externalapi.AutomationStepSum) T) ([]T, error) {
	return lo.MapErr(views, func(v automations.StepView, _ int) (T, error) {
		sum, err := stepSum(c, v)
		if err != nil {
			var none T
			return none, err
		}
		return wrap(sum), nil
	})
}

// automationStepViews wraps each Step's view of the root path.
func automationStepViews(c Converter, views []automations.StepView) ([]externalapi.AutomationStep, error) {
	return stepViews(c, views, func(sum externalapi.AutomationStepSum) externalapi.AutomationStep {
		return externalapi.AutomationStep{OneOf: sum}
	})
}

// pathStepViews wraps each Step's view of a fork's path: the contract's union of a fork's path has
// the arms of the root's.
func pathStepViews(c Converter, views []automations.StepView) ([]externalapi.PathStep, error) {
	return stepViews(c, views, func(sum externalapi.AutomationStepSum) externalapi.PathStep {
		return externalapi.PathStep{OneOf: c.PathStepSum(sum)}
	})
}

// splitPathStepViews wraps each Step's view of a Split's path: the contract's union of a Split's
// path has the arms of the root's.
func splitPathStepViews(c Converter, views []automations.StepView) ([]externalapi.SplitPathStep, error) {
	return stepViews(c, views, func(sum externalapi.AutomationStepSum) externalapi.SplitPathStep {
		return externalapi.SplitPathStep{OneOf: c.SplitPathStepSum(sum)}
	})
}

// stepSum is the arm of the Step's view: a oneOf is beyond goverter, so only the switch is written
// here. A view with no arm fails the response, never shown as an empty Step.
func stepSum(c Converter, v automations.StepView) (externalapi.AutomationStepSum, error) {
	switch v := v.(type) {
	case automations.EmailView:
		return externalapi.NewEmailStepAutomationStepSum(c.EmailStepToResource(v)), nil
	case automations.TelegramView:
		return externalapi.NewTelegramStepAutomationStepSum(c.TelegramStepToResource(v)), nil
	case automations.SMSView:
		return externalapi.NewSMSStepAutomationStepSum(c.SmsStepToResource(v)), nil
	case automations.WhatsAppView:
		return externalapi.NewWhatsAppStepAutomationStepSum(c.WhatsAppStepToResource(v)), nil
	case automations.WaitView:
		return externalapi.NewWaitStepAutomationStepSum(c.WaitStepToResource(v)), nil
	case automations.WaitUntilView:
		w, err := c.WaitUntilStepToResource(v)
		if err != nil {
			return externalapi.AutomationStepSum{}, err
		}
		return externalapi.NewWaitUntilStepAutomationStepSum(w), nil
	case automations.TagView:
		// The module shows both tag kinds as one view; the union has an arm for each.
		switch v.Type {
		case automationstep.KindApplyTag:
			return externalapi.NewApplyTagStepAutomationStepSum(c.ApplyTagStepToResource(v)), nil
		case automationstep.KindRemoveTag:
			return externalapi.NewRemoveTagStepAutomationStepSum(c.RemoveTagStepToResource(v)), nil
		default:
			return externalapi.AutomationStepSum{}, fmt.Errorf("a tag step view of kind %q has no arm", v.Type)
		}
	case automations.HTTPView:
		return externalapi.NewHTTPStepAutomationStepSum(c.HttpStepToResource(v)), nil
	case automations.EndView:
		return externalapi.NewEndStepAutomationStepSum(c.EndStepToResource(v)), nil
	case automations.EnrollView:
		return externalapi.NewEnrollStepAutomationStepSum(c.EnrollStepToResource(v)), nil
	case automations.SetFieldView:
		return setFieldStepSum(v), nil
	case automations.NotifyView:
		return notifyStepSum(v), nil
	case automations.OptOutView:
		return optOutStepSum(c, v), nil
	case automations.BranchView:
		b, err := c.BranchStepToResource(v)
		if err != nil {
			return externalapi.AutomationStepSum{}, err
		}
		return externalapi.NewBranchStepAutomationStepSum(b), nil
	case automations.SplitView:
		sp, err := c.SplitStepToResource(v)
		if err != nil {
			return externalapi.AutomationStepSum{}, err
		}
		return externalapi.NewSplitStepAutomationStepSum(sp), nil
	case automations.WaitForEventView:
		w, err := c.WaitForEventStepToResource(v)
		if err != nil {
			return externalapi.AutomationStepSum{}, err
		}
		return externalapi.NewWaitForEventStepAutomationStepSum(w), nil
	default:
		return externalapi.AutomationStepSum{}, fmt.Errorf("the step view %T has no arm", v)
	}
}

// optAutomationPath is a Branch's unknown path, absent for none.
func optAutomationPath(c Converter, v *automations.PathView) (externalapi.OptAutomationPath, error) {
	if v == nil {
		return externalapi.OptAutomationPath{}, nil
	}
	p, err := c.AutomationPathToResource(*v)
	if err != nil {
		return externalapi.OptAutomationPath{}, err
	}
	return externalapi.NewOptAutomationPath(p), nil
}

// branchCondition maps a Branch path's Condition into the typed DTO.
func branchCondition(g conditiontree.Branch) (externalapi.BranchCondition, error) {
	return convert.Document[externalapi.BranchCondition](g)
}

// The discriminators of the Step arms.
func emailStepType(automationstep.Kind) externalapi.EmailStepType {
	return externalapi.EmailStepTypeEmail
}
func telegramStepType(automationstep.Kind) externalapi.TelegramStepType {
	return externalapi.TelegramStepTypeTelegram
}
func smsStepType(automationstep.Kind) externalapi.SMSStepType { return externalapi.SMSStepTypeSMS }
func whatsAppStepType(automationstep.Kind) externalapi.WhatsAppStepType {
	return externalapi.WhatsAppStepTypeWhatsapp
}
func waitStepType(automationstep.Kind) externalapi.WaitStepType { return externalapi.WaitStepTypeWait }
func waitUntilStepType(automationstep.Kind) externalapi.WaitUntilStepType {
	return externalapi.WaitUntilStepTypeWaitUntil
}
func waitUntilTimeOfDayForm(automationstep.TimeOfDay) externalapi.WaitUntilTimeOfDayForm {
	return externalapi.WaitUntilTimeOfDayFormTimeOfDay
}

// waitUntilMoment is the arm of a Wait until's moment: a oneOf is beyond goverter, so only the
// switch is written here. A moment with no arm fails the response.
func waitUntilMoment(c Converter, u automationstep.Until) (externalapi.WaitUntilMoment, error) {
	switch u := u.(type) {
	case automationstep.TimeOfDay:
		return externalapi.WaitUntilMoment{OneOf: externalapi.NewWaitUntilTimeOfDayWaitUntilMomentSum(c.WaitUntilTimeOfDayToResource(u))}, nil
	case automationstep.OnDate:
		return externalapi.WaitUntilMoment{OneOf: externalapi.NewWaitUntilDateWaitUntilMomentSum(c.WaitUntilDateToResource(u.Date))}, nil
	case nil:
		return externalapi.WaitUntilMoment{}, errors.New("a wait until without a moment")
	}
	return externalapi.WaitUntilMoment{}, fmt.Errorf("the moment %T has no arm", u)
}

func applyTagStepType(automationstep.Kind) externalapi.ApplyTagStepType {
	return externalapi.ApplyTagStepTypeApplyTag
}
func removeTagStepType(automationstep.Kind) externalapi.RemoveTagStepType {
	return externalapi.RemoveTagStepTypeRemoveTag
}
func httpStepType(automationstep.Kind) externalapi.HTTPStepType { return externalapi.HTTPStepTypeHTTP }
func enrollStepType(automationstep.Kind) externalapi.EnrollStepType {
	return externalapi.EnrollStepTypeEnroll
}
func endStepType(automationstep.Kind) externalapi.EndStepType { return externalapi.EndStepTypeEnd }
func branchStepType(automationstep.Kind) externalapi.BranchStepType {
	return externalapi.BranchStepTypeBranch
}
func splitStepType(automationstep.Kind) externalapi.SplitStepType {
	return externalapi.SplitStepTypeSplit
}
func waitForEventStepType(automationstep.Kind) externalapi.WaitForEventStepType {
	return externalapi.WaitForEventStepTypeWaitForEvent
}

// waitForEventAwaits is the arm of what a Wait for event waits for: a oneOf is beyond goverter, so
// only the switch is written here. One with no arm fails the response.
func waitForEventAwaits(c Converter, a automationstep.Awaits) (externalapi.WaitForEventAwaits, error) {
	switch a := a.(type) {
	case automationstep.AwaitedEvent:
		ev, err := awaitedEvent(a)
		if err != nil {
			return externalapi.WaitForEventAwaits{}, err
		}
		return externalapi.WaitForEventAwaits{OneOf: externalapi.NewAwaitedEventWaitForEventAwaitsSum(ev)}, nil
	case automationstep.AwaitedMessage:
		m := externalapi.AwaitedMessage{Kind: externalapi.AwaitedMessageKindMessage, Step: externalapi.StepID(a.Step), Engagement: c.MessageEngagementToResource(a.Engagement)}
		return externalapi.WaitForEventAwaits{OneOf: externalapi.NewAwaitedMessageWaitForEventAwaitsSum(m)}, nil
	case nil:
	}
	return externalapi.WaitForEventAwaits{}, errors.New("a wait for event that awaits nothing")
}

// awaitedEvent maps a Wait for event's Event matchers and its Condition into the typed DTO, each
// checked as a stored Condition is (convert.Document).
func awaitedEvent(a automationstep.AwaitedEvent) (externalapi.AwaitedEvent, error) {
	ev := externalapi.AwaitedEvent{Kind: externalapi.AwaitedEventKindEvent, Matchers: make([]externalapi.WaitEventMatcher, len(a.Matchers))}
	for i, m := range a.Matchers {
		selection, err := convert.Document[externalapi.AutomationWaitSelection](m.Selection())
		if err != nil {
			return externalapi.AwaitedEvent{}, err
		}
		filter, err := eventFilter(m.Filter)
		if err != nil {
			return externalapi.AwaitedEvent{}, err
		}
		ev.Matchers[i] = externalapi.WaitEventMatcher{Selection: selection, Filter: filter}
	}
	if a.Condition != nil {
		cond, err := convert.Document[externalapi.WaitForEventCondition](*a.Condition)
		if err != nil {
			return externalapi.AwaitedEvent{}, err
		}
		ev.Condition = externalapi.NewOptWaitForEventCondition(cond)
	}
	return ev, nil
}

// Converter maps ent entities to external API resources. goverter generates the
// implementation; the extends below cover the conversions it can't infer.
//
// goverter:converter
// goverter:useEmptyOnNil:slice
// goverter:annotate:unmapped
// goverter:output:file ./converter_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend automationPublicName
// goverter:extend EntityID
// goverter:extend providerIDOut
// goverter:extend EntityKey
// goverter:extend timestamp
// goverter:extend moneyAmount
// goverter:extend nilMoneyAmount
// goverter:extend nilCampaignOverlap
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewNilInt64FromPtr
// goverter:extend nilVersionNumber
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewNilFloat32FromPtr
// goverter:extend revision
// goverter:extend versionNumber
// goverter:extend controlGroupShare
// goverter:extend nilFrequencyCapMaxMessages
// goverter:extend nilFrequencyCapPeriodMinutes
// goverter:extend minuteOfDay
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewNilStringFromPtr
// goverter:extend nilStepID
// goverter:extend nilSendCap
// goverter:extend nilOptOutVia
// goverter:extend nilEmailVerifiedVia
// goverter:extend nilDestinationConfirmation
// goverter:extend nilDestinationSuppression
// goverter:extend nilOptOutMessage
// goverter:extend nilStandingOptOut
// goverter:extend nilConfirmationProvenance
// goverter:extend nilSuppressionReason
// goverter:extend nilSourceToResource
// goverter:extend nilEngagementTrackingProvenance
// goverter:extend nilSuppressionResource
// goverter:extend nilConfirmationResource
// goverter:extend nilContactResource
// goverter:extend nilAnalyticsResult
// goverter:extend nilHoldReason
// goverter:extend optHoldReason
// goverter:extend nilAddress
// goverter:extend nilAddressString
// goverter:extend addressPtrString
// goverter:extend nilTimeZone
// goverter:extend nilCountry
// goverter:extend nilLocale
// goverter:extend nilContactName
// goverter:extend nilContactCity
// goverter:extend nilImageURL
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewNilDateFromPtr
// goverter:extend nilAttentionObject
// goverter:extend nilAbuseWarning
// goverter:extend nilAttentionBounces
// goverter:extend optAttentionContentRefusals
// goverter:extend optAttentionProviderLimit
// goverter:extend optReviewWarningConnection
// goverter:extend optSplitTestSampleSize
// goverter:extend nilTimestamp
// goverter:extend nilSchedule
// goverter:extend nilEntityID
// goverter:extend optEntityID
// goverter:extend optStepID
// goverter:extend jsonObject
// goverter:extend customFieldValues
// goverter:extend segmentCondition
// goverter:extend ruleCondition
// goverter:extend ruleActions
// goverter:extend emailBlocks
// goverter:extend broadcastStyle
// goverter:extend openCount
// goverter:extend nilWinnerMetric
// goverter:extend nilWinnerVerdict
// goverter:extend automationChannelFigure
// goverter:extend analyticsChannel
// goverter:extend automationEmailFiguresChannel
// goverter:extend automationSmsFiguresChannel
// goverter:extend automationTelegramFiguresChannel
// goverter:extend openRate
// goverter:extend nilOpenCount
// goverter:extend nilOpenRate
// goverter:extend nilInt32
// goverter:extend count
// goverter:extend maxPerDay
// goverter:extend workspaceTimezone
// goverter:extend omitEmpty
// goverter:extend providerLimitSource
// goverter:extend optTimestamp
// goverter:extend optSyncRunError
// goverter:extend optSkippedRecord
// goverter:extend optInt32
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewOptStringFromPtr
// goverter:extend optTrackingReason
// goverter:extend nilSkippedReason
// goverter:extend nilMailboxProvider
// goverter:extend nilRate
// goverter:extend optDeferralCause
// goverter:extend optEnrollmentExitReason
// goverter:extend auditDiff
// goverter:extend nilAuditCredential
// goverter:extend optWebhookDisabledReason
// goverter:extend nilCurrencyCode
// goverter:extend durationSeconds
// goverter:extend eventAction
// goverter:extend github.com/getsphericon/sphericon/gen/external:NewNilFloat64FromPtr
// goverter:extend emailResourceChannel
// goverter:extend optStoredWhatsAppVariable
// goverter:extend optStoredWhatsAppMedia
// goverter:extend smsResourceChannel
// goverter:extend whatsAppResourceChannel
// goverter:extend telegramResourceChannel
// goverter:extend automationPath
// goverter:extend automationStepViews
// goverter:extend emailStepType
// goverter:extend telegramStepType
// goverter:extend smsStepType
// goverter:extend whatsAppStepType
// goverter:extend waitStepType
// goverter:extend waitUntilStepType
// goverter:extend waitUntilMoment
// goverter:extend dateField
// goverter:extend dateOffsetDays
// goverter:extend dateTriggerKind
// goverter:extend waitUntilDateForm
// goverter:extend waitUntilTimeOfDayForm
// goverter:extend applyTagStepType
// goverter:extend removeTagStepType
// goverter:extend httpStepType
// goverter:extend endStepType
// goverter:extend enrollStepType
// goverter:extend branchStepType
// goverter:extend splitStepType
// goverter:extend waitForEventStepType
// goverter:extend waitForEventAwaits
// goverter:extend splitPathStepViews
// goverter:extend pathStepViews
// goverter:extend optAutomationPath
// goverter:extend branchCondition
// goverter:extend attentionBroadcastType
// goverter:extend attentionBroadcastSeriesType
// goverter:extend seriesMaxItems
// goverter:extend nilSeriesFeedURL
// goverter:extend attentionSendingDomainType
// goverter:extend attentionSendingDomainEnvelopeType
// goverter:extend attentionIntegrationType
// goverter:extend attentionConnectionType
// goverter:extend attentionAutomationType
// goverter:extend attentionWebhookEndpointType
// goverter:extend attentionEventSourceType
// goverter:extend nilWhatsAppHeader
// goverter:extend nilWhatsAppMediaKind
type Converter interface {
	// An approved marketing template of a WhatsApp number's Messaging account, as Meta keeps it.
	WhatsAppTemplateToResource(source messaging.WhatsAppTemplate) externalapi.WhatsAppTemplate
	// goverter:useEmptyOnNil:slice
	WhatsAppTemplatesToResources(source []messaging.WhatsAppTemplate) []externalapi.WhatsAppTemplate
	WhatsAppTemplatesListPage(source pagination.Page[messaging.WhatsAppTemplate]) *externalapi.WhatsAppTemplateList
	// goverter:autoMap WhatsAppTemplateText
	WhatsAppHeaderToResource(source messaging.WhatsAppTemplateHeader) externalapi.WhatsAppTemplateHeader
	// goverter:enum:transform value
	WhatsAppButtonKindToResource(source messaging.WhatsAppButtonKind) externalapi.WhatsAppButtonKind
	// goverter:enum:transform value
	WhatsAppMediaKindToResource(source messaging.WhatsAppMediaKind) externalapi.WhatsAppMediaKind
	// goverter:autoMap Connection
	// goverter:map Connection.ProviderID ProviderID
	// goverter:map . Standing | connectionStanding
	// goverter:map . ProviderLimit | connectionProviderLimit
	ConnectionToResource(source connections.Account) externalapi.ConnectionResource
	// goverter:map AccountBalance | connectionAccountBalance
	// goverter:map Issue | optCheckIssue
	// goverter:map Setting | optNonEmpty
	ConnectionCheckReport(source connections.CheckReport) *externalapi.ConnectionCheck
	// goverter:map Issue | optCheckIssue
	ConnectionSenderCheckToResource(source connections.SenderCheck) externalapi.ConnectionSenderCheck
	// goverter:map Issue | optCheckIssue
	// goverter:map HookState | optHookState
	// goverter:map ForeignTables | optForeignTables
	// goverter:map MissingRights | optMissingRights
	// goverter:map Setting | optNonEmpty
	ConnectionFeatureCheckToResource(source connections.FeatureCheck) externalapi.ConnectionFeatureCheck
	// goverter:enum:transform value
	ConnectionCheckStateToResource(source connections.CheckState) externalapi.ConnectionCheckState
	SenderWarningToResource(source connections.CheckWarning) externalapi.SenderWarning
	// goverter:enum:transform value
	SenderWarningCodeToResource(source connections.WarningCode) externalapi.SenderWarningCode
	// goverter:enum:transform value
	ConnectionCheckIssueToResource(source connections.CheckIssue) externalapi.ConnectionCheckIssue
	// goverter:enum:transform value
	ConnectionHookStateToResource(source connections.HookState) externalapi.ConnectionHookState
	// goverter:enum:transform value
	ProviderCapabilityToResource(source providercatalog.Capability) externalapi.ProviderCapability
	// goverter:enum:transform value
	ProviderSetupToResource(source providercatalog.SetupStatus) externalapi.ProviderSetup
	// goverter:enum:transform value
	ProviderMaturityToResource(source providercatalog.Maturity) externalapi.ProviderMaturity
	// goverter:enum:transform value
	ProviderSchemaProblemToResource(source providercatalog.SchemaProblem) externalapi.ProviderSchemaProblem
	// goverter:map Property Property | optNonEmpty
	ProviderUnsupportedToResource(source providercatalog.Unsupported) externalapi.ProviderUnsupported
	// goverter:enum:transform value
	ProviderCategoryToResource(source providercatalog.Category) externalapi.ProviderCategory
	// goverter:enum:transform value
	CustomerImportModeToResource(source customerimportmode.Mode) externalapi.CustomerImportMode
	CustomerImportPreviewToResource(source connections.CustomerPreview) externalapi.CustomerImportPreview
	// goverter:map State State | streamImportState
	// goverter:useEmptyOnNil:map
	// goverter:useEmptyOnNil:slice
	StreamImportToResource(source connections.StreamImport) externalapi.StreamImport
	SyncRunToResource(source connections.SyncRun) externalapi.SyncRun
	// goverter:enum:transform value
	SyncRunKindToResource(source syncrun.Kind) externalapi.SyncRunKind
	// goverter:enum:transform value
	SyncRunStateToResource(source syncrun.State) externalapi.SyncRunState
	// goverter:enum:transform value
	SyncRunErrorCodeToResource(source syncrun.ErrorCode) externalapi.SyncRunErrorCode
	// goverter:enum:transform value
	WarehouseFeedIntervalToResource(source warehousefeedstate.Interval) externalapi.WarehouseFeedInterval
	// goverter:enum:transform value
	WarehouseFeedTableNameToResource(source warehousefeedstate.Table) externalapi.WarehouseFeedTableName
	// goverter:enum:transform value
	// goverter:enum:map LoadClosing WarehouseFeedLoadStateAgain
	// goverter:enum:map LoadSwapping WarehouseFeedLoadStateAgain
	WarehouseFeedLoadStateToResource(source warehousefeedstate.LoadState) externalapi.WarehouseFeedLoadState
	// goverter:enum:transform value
	WarehouseFeedStartOverReasonToResource(source warehousefeedstate.StartOverReason) externalapi.WarehouseFeedStartOverReason
	// goverter:map TableName Name
	// goverter:map LoadState State
	// goverter:map StartOverReason | nilStartOverReason
	// goverter:map LastLoadedAt | nilTimestamp
	// goverter:map . NextLoadAt | nextLoadAt
	// goverter:map StoppedAt | nilTimestamp
	// goverter:map ErrorCode Error | nilSyncRunErrorCode
	WarehouseFeedTableToResource(source *ent.WarehouseFeedTable) externalapi.WarehouseFeedTable
	// goverter:map Paused State | warehouseFeedState
	WarehouseFeedToResource(source warehousefeeds.Feed) externalapi.WarehouseFeedSettings
	// goverter:enum:transform value
	SyncRunActionToResource(source syncrun.Action) externalapi.SyncRunAction
	// goverter:enum:transform value
	SyncRunSkipReasonToResource(source syncrun.SkipReason) externalapi.SyncRunSkipReason
	// A page of a stream's Sync runs read by number (ADR 0342).
	SyncRunPage(source pagination.Page[connections.SyncRun]) *externalapi.SyncRunPage
	// goverter:map . Kind | businessEventDeliveryKind
	// goverter:map ProcessingState Outcome
	// goverter:map CreatedAt ReceivedAt
	// goverter:map ConflictAcknowledgedAt AcknowledgedAt | optTimestamp
	// goverter:map ConflictAcknowledgedBy AcknowledgedBy | optEntityID
	BusinessEventDeliveryToResource(source *ent.BusinessEventDelivery) externalapi.BusinessEventDeliveryResource
	// An operation that left nothing out has no leftOut.
	// goverter:useEmptyOnNil:slice no
	// goverter:map PropertiesAsOf PropertiesAsOf | optTimestamp
	BusinessOperationToResource(source businesseventprocessing.Operation) externalapi.BusinessOperation
	// goverter:enum:transform value
	BusinessOperationKindToResource(source businesseventprocessing.OperationKind) externalapi.BusinessOperationKind
	// goverter:enum:transform value
	BusinessOperationOutcomeToResource(source businesseventprocessing.OperationOutcome) externalapi.BusinessOperationOutcome
	// goverter:enum:transform value
	BusinessOperationLeftOutToResource(source businesseventprocessing.LeftOut) externalapi.BusinessOperationLeftOut
	// goverter:enum:transform value
	BusinessEventDeliveryOutcomeToResource(source businesseventprocessing.State) externalapi.BusinessEventDeliveryOutcome
	BusinessEventDeliveriesToResources(source []*ent.BusinessEventDelivery) []externalapi.BusinessEventDeliveryResource
	ConnectionsToResources(source []connections.Account) []externalapi.ConnectionResource
	ConnectionSenderToResource(source *ent.Integration) externalapi.ConnectionSender
	ConnectionDependenciesToResource(source connections.Dependencies) *externalapi.ConnectionDependencies
	// goverter:map Maturity | optProviderMaturity
	// goverter:map Unsupported | optProviderUnsupported
	// goverter:map IconURL IconURL | optNonEmpty
	// goverter:map SetupInstructions SetupInstructions | optNonEmpty
	ProviderCatalogEntryToResource(source providercatalog.Entry) externalapi.ProviderCatalogEntry
	ProviderCatalogToResources(source []providercatalog.Entry) []externalapi.ProviderCatalogEntry
	OptionPageToResource(source providercatalog.OptionsPage) externalapi.ConnectionOptionsPage
	OptionToResource(source providercatalog.ResourceOption) externalapi.ConnectionOption
	ConnectionPage(source pagination.Page[connections.Account]) externalapi.ConnectionPage
	// A page of a Connection's Business event deliveries read by number (ADR 0342).
	BusinessEventDeliveryPage(source pagination.Page[*ent.BusinessEventDelivery]) *externalapi.BusinessEventDeliveryPage
	// A Confirmation request's status as the contract words its outcome.
	// goverter:enum:map Accepted ConfirmationRequestOutcomeSent
	// goverter:enum:map Confirmed ConfirmationRequestOutcomeAlreadyConfirmed
	ConfirmationRequestOutcomeToResource(source confirmationrequests.Status) externalapi.ConfirmationRequestOutcome
	ProviderCatalogListPage(source pagination.Page[providercatalog.Entry]) *externalapi.ProviderCatalogList
	// A Connection a read or a write answers: its Revision is the ETag (ADR 0222).
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map . Response
	ConnectionETagged(source externalapi.ConnectionResource) externalapi.ConnectionsGetOKHeaders
	// goverter:map . Response
	// goverter:map ID Location | connectionLocation
	// goverter:map Revision ETag | revisionETag
	// goverter:skipCopySameType
	ConnectionCreated(source externalapi.ConnectionResource) externalapi.ConnectionResourceHeaders

	AttentionItemsToResources(source []needsattentionreport.Item) []externalapi.AttentionItem
	AttentionListPage(source pagination.Page[needsattentionreport.Item]) *externalapi.AttentionList
	// goverter:useEmptyOnNil:slice no
	// goverter:map Subject Object
	// goverter:map StreamID StreamID | optNonEmpty
	// goverter:map StreamName StreamName | optNonEmpty
	// goverter:map TopicName TopicName | optNonEmpty
	// goverter:map TopicID TopicID | optNonEmpty
	// goverter:map EstimatedCompletionAt | optTimestamp
	AttentionItemToResource(source needsattentionreport.Item) externalapi.AttentionItem
	// The rate behind a deliverability warning and the hard bounces behind a held Broadcast, the facts
	// the frontend's item carries too.
	// goverter:map . Rate | warningRate
	// goverter:map Numerator Count | github.com/getsphericon/sphericon/internal/kernel/narrow:Int32
	// goverter:map Denominator Total | github.com/getsphericon/sphericon/internal/kernel/narrow:Int32
	AbuseWarningToResource(source reputation.Warning) externalapi.AbuseWarning
	AttentionBouncesToResource(source needsattentionreport.Bounces) externalapi.AttentionBounces
	AttentionContentRefusalsToResource(source needsattentionreport.ContentRefusals) externalapi.AttentionContentRefusals
	AttentionProviderLimitToResource(source needsattentionreport.ProviderLimit) externalapi.AttentionProviderLimit
	ReviewWarningConnectionToResource(source broadcasts.WarningConnection) externalapi.ReviewWarningConnection
	// goverter:map Needed | optInt32
	SplitTestSampleSizeToResource(source broadcasts.SampleSize) externalapi.SplitTestSampleSize
	// goverter:enum:transform value
	AbuseMetricToResource(source reputation.Metric) externalapi.AbuseMetric
	// The arms of the object an item is about, the one of its type that attentionObject wraps; a
	// Broadcast's carries its Channel.
	AttentionBroadcastObjectToResource(source needsattentionreport.Subject) externalapi.AttentionBroadcastObject
	AttentionBroadcastSeriesObjectToResource(source needsattentionreport.Subject) externalapi.AttentionBroadcastSeriesObject
	AttentionSendingDomainObjectToResource(source needsattentionreport.Subject) externalapi.AttentionSendingDomainObject
	AttentionSendingDomainEnvelopeObjectToResource(source needsattentionreport.Subject) externalapi.AttentionSendingDomainEnvelopeObject
	AttentionIntegrationObjectToResource(source needsattentionreport.Subject) externalapi.AttentionIntegrationObject
	AttentionConnectionObjectToResource(source needsattentionreport.Subject) externalapi.AttentionConnectionObject
	AttentionAutomationObjectToResource(source needsattentionreport.Subject) externalapi.AttentionAutomationObject
	AttentionWebhookEndpointObjectToResource(source needsattentionreport.Subject) externalapi.AttentionWebhookEndpointObject
	AttentionEventSourceObjectToResource(source needsattentionreport.Subject) externalapi.AttentionEventSourceObject
	// goverter:enum:transform value
	DeliveryStateToResource(source outboundmessages.DeliveryState) externalapi.MessageDeliveryState
	// goverter:enum:transform value
	MessageKindToResource(source messagekind.Kind) externalapi.MessageKind
	// goverter:enum:transform value
	AttentionKindToResource(source needsattentionreport.Kind) externalapi.AttentionKind
	// goverter:enum:transform value
	AttentionSeverityToResource(source needsattentionreport.Severity) externalapi.AttentionSeverity

	// A batch of Events the module recorded each on its own: a failed one carries the problem it alone
	// would have been answered with, so the converter takes the request's context.
	// goverter:context ctx
	// goverter:map Items Results | eventResults
	EventsRecordedToResult(source batch.Result[eventrecording.Outcome], ctx context.Context) externalapi.RecordEventsResult
	// goverter:enum:transform value
	EventWarning(source eventrecording.Warning) externalapi.EventWarning
	EventWarnings(source []eventrecording.Warning) []externalapi.EventWarning
	// A batch of Contacts the module upserted each on its own, like the Events above.
	// goverter:context ctx
	// goverter:map Items Results | contactBatchResults
	ContactsUpsertedToResult(source batch.Result[contacts.Result], ctx context.Context) externalapi.UpsertContactsResult
	// What an HTTP step's dry run answered: the body when it rendered, else the error kind and its detail.
	// goverter:map Body | optNonEmpty
	// goverter:map ErrorKind | optDryRunErrorKind
	// goverter:map Detail | optNonEmpty
	DryRunHttpStepToResult(source automations.DryRunResult) externalapi.DryRunHTTPStepResult
	// goverter:enum:transform value
	DryRunErrorKindToResource(source httpcall.ErrorKind) externalapi.AutomationHTTPErrorKind
	// What a test send answered: the status and the failure kind are left out when there are none.
	// goverter:map Status | optStatus
	// goverter:map Kind | optWebhookErrorKindOf
	WebhookTestResultToResource(source webhookendpoints.TestResult) externalapi.WebhookTestResult
	// The lint's errors and warnings of a message that is not saved.
	// goverter:map . Errors | lintErrors
	LintReportToResult(source emailrender.Report) externalapi.LintEmailResult
	// What a retype to a type leaves out: the Contacts whose stored value the type does not read.
	CustomFieldUnreadCountToResource(source contacts.UnreadCount) externalapi.CustomFieldUnreadCount
	// The counts of a Segment's unsaved rule: the Recipients are the Channel's, absent for none.
	SegmentPreviewToResource(source segments.Counts) externalapi.PreviewSegmentResult
	// goverter:map . EmailVerified | contactEmailVerified
	// goverter:map . FirstSource | firstSource
	// goverter:map . LastSource | lastSource
	ContactToResource(source *ent.Contact) externalapi.ContactResource
	// A Contact a read or an update answers: its Revision is the ETag (ADR 0222). The server-written headers (RateLimit, Sphericon-Version, Idempotent-Replayed) are not fields of the wrappers (openapi/ogen-server.jq).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | contactResource
	ContactETagged(source *ent.Contact) externalapi.ContactResourceHeaders
	// A Contact a create answers: where it is read and its Revision as the ETag.
	// goverter:map Contact ETag | contactETag
	// goverter:map Contact Location | contactLocation
	// goverter:map . Response | createdContact
	ContactCreated(source contacts.Creation) externalapi.CreatedContactHeaders
	// A created contact, with what of it is worth a look.
	// goverter:autoMap Contact
	// goverter:map Contact EmailVerified | contactEmailVerified
	// goverter:map Contact FirstSource | firstSource
	// goverter:map Contact LastSource | lastSource
	// goverter:map . Warnings | contactCreateWarnings
	// goverter:map AddressTraits.SuggestedEmail SuggestedEmail | nilSuggestedEmail
	ContactCreationToResource(source contacts.Creation) externalapi.CreatedContact
	ContactsToResources(source []*ent.Contact) []externalapi.ContactResource
	// What a lookup by alias key answers: the Contact, or null.
	ContactLookupToResource(source contacts.Found) externalapi.LookupContactResult
	// A Broadcast of any Channel as the list and the operations every Channel shares answer it (ADR
	// 0210): the row by name, and beside it the View's figures, the Recipients counted by Schedule
	// (ADR 0149) and the unsent counted by Cancel (ADR 0150).
	// goverter:autoMap Broadcast
	// goverter:map Broadcast Schedule | nilSchedule
	// goverter:map Stats | broadcastFigures
	// goverter:map Segment | nilSegmentRef
	// goverter:map Broadcast WinnerVariantID | winnerVariantID
	BroadcastToSummary(source broadcasts.View) externalapi.BroadcastSummary
	// A Segment as a use names it (ADR 0316): live, with its latest version.
	SegmentRefToResource(source segments.Ref) externalapi.SegmentRef
	// The delivery figures every Channel reports of a Broadcast. The rates are ratios in [0,1].
	// goverter:map Recipients RecipientsTotal
	// goverter:map Sent SentCount
	// goverter:map Skipped SkippedCount
	// goverter:map Pending PendingCount
	// goverter:map Clicked ClickedCount
	// goverter:map Unsubscribed UnsubscribedCount
	// goverter:map Failed FailedCount
	// goverter:map Unconfirmed UnconfirmedCount
	// goverter:map Cancelled CancelledCount
	// goverter:map Untracked UntrackedCount
	BroadcastFiguresToResource(source broadcasts.Figures) externalapi.BroadcastFigures
	// What one Variant of a Split test did (ADR 0152), counted as the Broadcast's figures are.
	// goverter:autoMap Figures
	// goverter:autoMap Earned
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Opened OpenedCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map Figures.Untracked UntrackedCount
	BroadcastVariantFiguresToResource(source broadcasts.VariantFigures) externalapi.BroadcastVariantFigures
	// The figure of one Result of the Results list, as a report shows it (ADR 0404).
	// goverter:autoMap Figure
	WorkspaceResultFigureToResource(source workspaceresults.ResultFigure) externalapi.WorkspaceResultNamedFigure
	// The result of an email Broadcast's Test send: the address it went out from and whether a Test
	// inbox captured it.
	EmailTestSendResultToResource(source outboundmessages.Result) externalapi.TestSendEmailBroadcastResult
	// goverter:enum:transform value
	TestSenderToResource(source outboundmessages.TestSender) externalapi.TestSendSender
	// The Variants of a Broadcast, which its resource carries (ADR 0152): on email with its document of
	// Email blocks and its style (ADR 0218, emailBlocks and broadcastStyle).
	// goverter:map . Channel | emailVariantChannel
	EmailBroadcastVariantToResource(source *ent.BroadcastVariant) externalapi.EmailBroadcastVariant
	// goverter:map . Channel | telegramVariantChannel
	TelegramBroadcastVariantToResource(source *ent.BroadcastVariant) externalapi.TelegramBroadcastVariant
	// goverter:map . Channel | smsVariantChannel
	SmsBroadcastVariantToResource(source *ent.BroadcastVariant) externalapi.SMSBroadcastVariant
	// goverter:map . Channel | whatsAppVariantChannel
	// goverter:map WhatsappContent Content | nilStoredWhatsAppContent
	WhatsAppBroadcastVariantToResource(source *ent.BroadcastVariant) externalapi.WhatsAppBroadcastVariant
	StoredWhatsAppContentToResource(source whatsappmessage.Content) externalapi.StoredWhatsAppContent
	StoredWhatsAppVariableToResource(source whatsappmessage.Variable) externalapi.StoredWhatsAppVariable
	StoredWhatsAppMediaToResource(source whatsappmessage.Media) externalapi.StoredWhatsAppHeaderMedia
	// A Broadcast as `/<channel>-broadcasts/{broadcastId}` answers it: its Variants are its Channel's.
	// goverter:map Edges.Variants Variants
	// goverter:map . Schedule | nilSchedule
	// goverter:map . WinnerVariantID | winnerVariantID
	EmailBroadcastToResource(source *ent.Broadcast) externalapi.EmailBroadcastResource
	// goverter:map Edges.Variants Variants
	// goverter:map . Schedule | nilSchedule
	// goverter:map . WinnerVariantID | winnerVariantID
	SmsBroadcastToResource(source *ent.Broadcast) externalapi.SMSBroadcastResource
	// goverter:map Edges.Variants Variants
	// goverter:map . Schedule | nilSchedule
	// goverter:map . WinnerVariantID | winnerVariantID
	WhatsAppBroadcastToResource(source *ent.Broadcast) externalapi.WhatsAppBroadcastResource
	// goverter:map Edges.Variants Variants
	// goverter:map . Schedule | nilSchedule
	// goverter:map . WinnerVariantID | winnerVariantID
	TelegramBroadcastToResource(source *ent.Broadcast) externalapi.TelegramBroadcastResource
	// An email Broadcast a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | emailBroadcastResource
	EmailBroadcastETagged(source *ent.Broadcast) externalapi.EmailBroadcastsGetOKHeaders
	// An email Broadcast a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Location | emailBroadcastLocation
	// goverter:map . Response | emailBroadcastResource
	EmailBroadcastCreated(source *ent.Broadcast) externalapi.EmailBroadcastResourceHeaders
	// An SMS Broadcast a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | smsBroadcastResource
	SmsBroadcastETagged(source *ent.Broadcast) externalapi.SMSBroadcastsGetOKHeaders
	// An SMS Broadcast a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Location | smsBroadcastLocation
	// goverter:map . Response | smsBroadcastResource
	SmsBroadcastCreated(source *ent.Broadcast) externalapi.SMSBroadcastResourceHeaders
	// A WhatsApp Broadcast a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | whatsAppBroadcastResource
	WhatsAppBroadcastETagged(source *ent.Broadcast) externalapi.WhatsappBroadcastsGetOKHeaders
	// A WhatsApp Broadcast a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Location | whatsAppBroadcastLocation
	// goverter:map . Response | whatsAppBroadcastResource
	WhatsAppBroadcastCreated(source *ent.Broadcast) externalapi.WhatsAppBroadcastResourceHeaders
	// A Telegram Broadcast a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | telegramBroadcastResource
	TelegramBroadcastETagged(source *ent.Broadcast) externalapi.TelegramBroadcastsGetOKHeaders
	// A Telegram Broadcast a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Location | telegramBroadcastLocation
	// goverter:map . Response | telegramBroadcastResource
	TelegramBroadcastCreated(source *ent.Broadcast) externalapi.TelegramBroadcastResourceHeaders
	// A Broadcast summary a write answers: its Revision is the ETag a later write names (ADR 0222).
	// goverter:map Revision ETag | revisionETag
	// goverter:map . Response | keepSummary
	BroadcastSummarized(source *externalapi.BroadcastSummary) externalapi.BroadcastSummaryHeaders
	// A Broadcast series of any Channel as the list and every action answer it (ADR 0135): without its
	// definition, which its Channel's own read answers.
	// goverter:autoMap Series
	// goverter:map Series.LiveVersion HasLive | hasSeriesVersion
	// goverter:map Series.DraftVersion HasDraft | hasSeriesVersion
	BroadcastSeriesToSummary(source series.View) externalapi.BroadcastSeriesSummary
	// goverter:map . ETag | seriesETag
	// goverter:map . Response | broadcastSeriesSummary
	BroadcastSeriesSummarized(source series.View) externalapi.BroadcastSeriesSummaryHeaders
	BroadcastSeriesPage(source pagination.Page[series.View]) *externalapi.BroadcastSeriesPage
	BroadcastSeriesOccurrencePage(source pagination.Page[series.Occurrence]) *externalapi.BroadcastSeriesOccurrencePage
	// goverter:map Issue | nilIssue
	// goverter:map SkipReason | nilSkipReason
	BroadcastSeriesOccurrenceToResource(source series.Occurrence) externalapi.BroadcastSeriesOccurrence
	// goverter:autoMap Review
	BroadcastSeriesReviewToResource(source series.Review) externalapi.BroadcastSeriesReview
	// goverter:map Weekdays | weekdaysOut
	// goverter:map DayOfMonth | nilDayOfMonth
	BroadcastSeriesScheduleToResource(source seriesdef.Schedule) externalapi.BroadcastSeriesSchedule
	// goverter:enum:transform value
	BroadcastSeriesRecurrenceToResource(source seriesdef.Recurrence) externalapi.BroadcastSeriesRecurrence
	// goverter:enum:transform value
	BroadcastSeriesActivityStateToResource(source definitionstate.ActivityState) externalapi.BroadcastSeriesActivityState
	// goverter:enum:transform value
	BroadcastSeriesSkipReasonToResource(source seriesdef.SkipReason) externalapi.BroadcastSeriesSkipReason
	// A version of the series on this Channel, and the series with its live one and its draft.
	// goverter:map . Content | emailSeriesContent
	EmailBroadcastSeriesVersionToResource(source *ent.BroadcastSeriesVersion) externalapi.EmailBroadcastSeriesVersion
	// goverter:map . Channel | emailSeriesContentChannel
	EmailBroadcastSeriesContentToResource(source seriesdef.Content) externalapi.EmailBroadcastSeriesContent
	// goverter:autoMap Series
	// goverter:map . Channel | emailSeriesChannel
	// goverter:map Series.LiveVersion Live | emailSeriesVersion
	// goverter:map Series.DraftVersion Draft | emailSeriesVersion
	EmailBroadcastSeriesToResource(source series.View) externalapi.EmailBroadcastSeriesResource
	// goverter:map . ETag | seriesETag
	// goverter:map . Response | emailSeriesResource
	EmailBroadcastSeriesETagged(source series.View) externalapi.EmailBroadcastSeriesGetOKHeaders
	// goverter:map . ETag | seriesETag
	// goverter:map . Location | emailSeriesLocation
	// goverter:map . Response | emailSeriesResource
	EmailBroadcastSeriesCreated(source series.View) externalapi.EmailBroadcastSeriesResourceHeaders
	// A version of the series on this Channel, and the series with its live one and its draft.
	// goverter:map . Content | smsSeriesContent
	SmsBroadcastSeriesVersionToResource(source *ent.BroadcastSeriesVersion) externalapi.SMSBroadcastSeriesVersion
	// goverter:map . Channel | smsSeriesContentChannel
	SmsBroadcastSeriesContentToResource(source seriesdef.Content) externalapi.SMSBroadcastSeriesContent
	// goverter:autoMap Series
	// goverter:map . Channel | smsSeriesChannel
	// goverter:map Series.LiveVersion Live | smsSeriesVersion
	// goverter:map Series.DraftVersion Draft | smsSeriesVersion
	SmsBroadcastSeriesToResource(source series.View) externalapi.SMSBroadcastSeriesResource
	// goverter:map . ETag | seriesETag
	// goverter:map . Response | smsSeriesResource
	SmsBroadcastSeriesETagged(source series.View) externalapi.SMSBroadcastSeriesGetOKHeaders
	// goverter:map . ETag | seriesETag
	// goverter:map . Location | smsSeriesLocation
	// goverter:map . Response | smsSeriesResource
	SmsBroadcastSeriesCreated(source series.View) externalapi.SMSBroadcastSeriesResourceHeaders
	// A version of the series on this Channel, and the series with its live one and its draft.
	// goverter:map . Content | whatsAppSeriesContent
	WhatsAppBroadcastSeriesVersionToResource(source *ent.BroadcastSeriesVersion) externalapi.WhatsAppBroadcastSeriesVersion
	// goverter:map . Channel | whatsAppSeriesContentChannel
	// goverter:map WhatsApp Content | nilStoredWhatsAppContent
	WhatsAppBroadcastSeriesContentToResource(source seriesdef.Content) externalapi.WhatsAppBroadcastSeriesContent
	// goverter:autoMap Series
	// goverter:map . Channel | whatsAppSeriesChannel
	// goverter:map Series.LiveVersion Live | whatsAppSeriesVersion
	// goverter:map Series.DraftVersion Draft | whatsAppSeriesVersion
	WhatsAppBroadcastSeriesToResource(source series.View) externalapi.WhatsAppBroadcastSeriesResource
	// goverter:map . ETag | seriesETag
	// goverter:map . Response | whatsAppSeriesResource
	WhatsAppBroadcastSeriesETagged(source series.View) externalapi.WhatsappBroadcastSeriesGetOKHeaders
	// goverter:map . ETag | seriesETag
	// goverter:map . Location | whatsAppSeriesLocation
	// goverter:map . Response | whatsAppSeriesResource
	WhatsAppBroadcastSeriesCreated(source series.View) externalapi.WhatsAppBroadcastSeriesResourceHeaders
	// A version of the series on this Channel, and the series with its live one and its draft.
	// goverter:map . Content | telegramSeriesContent
	TelegramBroadcastSeriesVersionToResource(source *ent.BroadcastSeriesVersion) externalapi.TelegramBroadcastSeriesVersion
	// goverter:map . Channel | telegramSeriesContentChannel
	TelegramBroadcastSeriesContentToResource(source seriesdef.Content) externalapi.TelegramBroadcastSeriesContent
	// goverter:autoMap Series
	// goverter:map . Channel | telegramSeriesChannel
	// goverter:map Series.LiveVersion Live | telegramSeriesVersion
	// goverter:map Series.DraftVersion Draft | telegramSeriesVersion
	TelegramBroadcastSeriesToResource(source series.View) externalapi.TelegramBroadcastSeriesResource
	// goverter:map . ETag | seriesETag
	// goverter:map . Response | telegramSeriesResource
	TelegramBroadcastSeriesETagged(source series.View) externalapi.TelegramBroadcastSeriesGetOKHeaders
	// goverter:map . ETag | seriesETag
	// goverter:map . Location | telegramSeriesLocation
	// goverter:map . Response | telegramSeriesResource
	TelegramBroadcastSeriesCreated(source series.View) externalapi.TelegramBroadcastSeriesResourceHeaders
	// An Automation a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | automationResource
	AutomationETagged(source *ent.Automation) (externalapi.AutomationsGetOKHeaders, error)
	// An Automation a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | automationLocation
	// goverter:map . Response | automationResource
	AutomationCreated(source *ent.Automation) (externalapi.AutomationResourceHeaders, error)
	// A Rule a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | ruleResource
	RuleETagged(source *ent.Rule) (externalapi.RulesGetOKHeaders, error)
	// A Rule a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | ruleLocation
	// goverter:map . Response | ruleResource
	RuleCreated(source *ent.Rule) (externalapi.RuleResourceHeaders, error)
	// A Segment a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | segmentResource
	SegmentETagged(source *ent.Segment) (externalapi.SegmentsGetOKHeaders, error)
	// A Segment a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | segmentLocation
	// goverter:map . Response | segmentResource
	SegmentCreated(source *ent.Segment) (externalapi.SegmentResourceHeaders, error)
	// A Workspace as an Organization token reads it (ADR 0412); eraseAt follows the deletion.
	// goverter:map DiscardedAt EraseAt | eraseAt
	OrganizationWorkspaceToResource(source *ent.Workspace) externalapi.OrganizationWorkspaceResource
	OrganizationWorkspacesToResources(source []*ent.Workspace) []externalapi.OrganizationWorkspaceResource
	OrganizationWorkspacePage(source pagination.Page[*ent.Workspace]) *externalapi.OrganizationWorkspacePage
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | organizationWorkspaceResource
	OrganizationWorkspaceETagged(source *ent.Workspace) externalapi.OrganizationWorkspaceResourceHeaders
	// The answer of a creation, with the API token asked for and its secret.
	// goverter:autoMap Workspace
	// goverter:map Workspace.DiscardedAt EraseAt | eraseAt
	// goverter:map APIToken | nilMintedResponse
	CreatedOrganizationWorkspaceToResource(source organizationprovisioning.Created) externalapi.CreatedOrganizationWorkspace
	// goverter:map . ETag | createdOrganizationWorkspaceETag
	// goverter:map . Location | organizationWorkspaceLocation
	// goverter:map . Response | createdOrganizationWorkspace
	CreatedOrganizationWorkspaceETagged(source organizationprovisioning.Created) externalapi.CreatedOrganizationWorkspaceHeaders
	// The people of an Organization (ADR 0411), with each Workspace they are in or invited to.
	OrganizationPersonPage(source pagination.Page[organizationpeople.Person]) *externalapi.OrganizationPersonPage
	// goverter:map OrganizationRole OrganizationRole | nilPersonOrganizationRole
	OrganizationPersonToResource(source organizationpeople.Person) externalapi.OrganizationPersonResource
	// goverter:map Edges.Workspace Workspace
	// goverter:map DeactivatedAt DeactivatedAt | nilTimestamp
	OrganizationMembershipToResource(source *ent.Membership) externalapi.OrganizationMembershipResource
	// goverter:map InvitationID ID | EntityID
	// goverter:map Edges.Workspace Workspace
	OrganizationPersonInvitationToResource(source *ent.InvitationWorkspace) externalapi.OrganizationPersonInvitation
	// goverter:map DiscardedAt DeletedAt | nilTimestamp
	OrganizationPersonWorkspaceToResource(source *ent.Workspace) externalapi.OrganizationPersonWorkspace
	// What an invite came to: no link, which is the invited address's alone.
	// goverter:map Issued Invitations
	CreatedOrganizationInvitations(source invitations.OrganizationInvited) externalapi.CreatedOrganizationInvitations
	// goverter:enum:transform value
	OrganizationInvitationSkipReason(source invitations.SkipReason) externalapi.OrganizationInvitationSkipReason
	// goverter:enum:transform value
	OrganizationPersonRole(source memberrole.Role) externalapi.OrganizationPersonRole
	// goverter:enum:transform value
	OrganizationGrantedRole(source memberrole.Invited) externalapi.OrganizationGrantedRole
	// goverter:autoMap Invitation
	// goverter:map Invitation.Email Email | invitedAddress
	OrganizationInvitationToResource(source invitations.Issued) externalapi.OrganizationInvitationResource
	// A Membership whose Role changed, with its Workspace.
	// goverter:autoMap Membership
	// goverter:map Workspace Workspace
	// goverter:map Membership.DeactivatedAt DeactivatedAt | nilTimestamp
	OrganizationRoleChanged(source teammembers.OrganizationRoleChange) externalapi.OrganizationMembershipResource
	// A Topic a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | topicResource
	TopicETagged(source *ent.Topic) (externalapi.TopicsGetOKHeaders, error)
	// A Topic a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | topicLocation
	// goverter:map . Response | topicResource
	TopicCreated(source *ent.Topic) (externalapi.TopicResourceHeaders, error)
	TopicToResource(source *ent.Topic) externalapi.TopicResource

	// goverter:map AccountID | adSpendText
	// goverter:map CampaignID | adSpendText
	// goverter:map CampaignName | adSpendText
	// goverter:map . Spend | adSpendAmount
	// goverter:map Impressions | adSpendCount
	// goverter:map Clicks | adSpendCount
	// goverter:map Day | adSpendDay
	AdSpendToResource(source *ent.AdSpend) externalapi.AdSpendResource
	// goverter:enum:transform value
	AdSpendOriginToResource(source adspendorigin.Origin) externalapi.AdSpendOrigin
	AdSpendPage(source pagination.Page[*ent.AdSpend]) *externalapi.AdSpendPage
	// goverter:map RowCount | count
	// goverter:map RowsLeft | count
	// goverter:map ReplacedRows | count
	AdSpendLoadToResource(source adspend.Load) externalapi.AdSpendLoadResource
	AdSpendLoadPage(source pagination.Page[adspend.Load]) *externalapi.AdSpendLoadPage
	// goverter:map AccountID | adSpendText
	AdSpendOverlapToResource(source adspend.Elsewhere) externalapi.AdSpendOverlap
	// goverter:enum:transform value
	AdSpendReadingStateToResource(source adspendreadings.State) externalapi.AdSpendReadingState
	// goverter:map LastReadAt | nilTimestamp
	// goverter:map NextReadAt | nilTimestamp
	// goverter:map ErrorCode Error | nilSyncRunErrorCode
	AdSpendReadingToResource(source adspendreadings.Reading) externalapi.AdSpendReadingSettings
	// The rows of a batch, each kept or refused on its own.
	// goverter:context ctx
	// goverter:map Items Results | adSpendBatchResults
	AdSpendUpserted(source batch.Result[struct{}], ctx context.Context) externalapi.UpsertAdSpendResult
	// A Result a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | workspaceResultResource
	WorkspaceResultETagged(source *ent.WorkspaceResult) (externalapi.WorkspaceResultsGetOKHeaders, error)
	// A Result a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | workspaceResultLocation
	// goverter:map . Response | workspaceResultResource
	WorkspaceResultCreated(source *ent.WorkspaceResult) (externalapi.WorkspaceResultResourceHeaders, error)
	// goverter:map Matcher | resultMatcher
	// goverter:map . Counting | resultCounting
	WorkspaceResultToResource(source *ent.WorkspaceResult) (externalapi.WorkspaceResultResource, error)
	WorkspaceResultsToResources(source []*ent.WorkspaceResult) ([]externalapi.WorkspaceResultResource, error)
	// A Template a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | templateResource
	TemplateETagged(source *ent.EmailTemplate) externalapi.TemplatesGetOKHeaders
	// A Template a create answers: where it is read and its Revision as the ETag.
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map ID Location | templateLocation
	// goverter:map . Response | templateResource
	TemplateCreated(source *ent.EmailTemplate) externalapi.TemplateResourceHeaders
	// A Custom field a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response | customFieldResource
	CustomFieldETagged(source *ent.CustomField) externalapi.CustomFieldResourceHeaders
	// The Brand kit a read answers: its Revision is the ETag (ADR 0222).
	// goverter:map Revision ETag | github.com/getsphericon/sphericon/internal/kernel/etag:Of
	// goverter:map . Response
	BrandKitETagged(source brandkits.Kit) externalapi.BrandKitResourceHeaders
	// A Suppression a create answers: where it is read.
	// goverter:map ID Location | suppressionLocation
	// goverter:map . Response
	SuppressionCreated(source *ent.Suppression) externalapi.SuppressionResourceHeaders
	// An Unsubscribe a create answers: where it is read.
	// goverter:map ID Location | unsubscribeLocation
	// goverter:map . Response | unsubscribeResource
	UnsubscribeCreated(source *ent.Unsubscribe) externalapi.UnsubscribeResourceHeaders
	// A Confirmation a create answers: where it is read.
	// goverter:map ID Location | confirmationLocation
	// goverter:map . Response
	ConfirmationCreated(source *ent.Confirmation) externalapi.ConfirmationResourceHeaders
	// An Engagement tracking consent a create answers: where it is read.
	// goverter:map Consent.ID Location | engagementTrackingLocation
	// goverter:map . Response
	EngagementTrackingCreated(source engagementtracking.Recorded) externalapi.RecordedEngagementTrackingConsentHeaders
	// A minted token a create answers, with its secret, once, and where it is read.
	// goverter:map Token Location | tokenLocation
	// goverter:map . Response
	TokenMinted(source apitokens.Minted) externalapi.CreateAPITokenResponseHeaders
	// goverter:map Value Token
	// goverter:map Token TokenInfo
	MintedToResponse(source apitokens.Minted) externalapi.CreateAPITokenResponse
	// A Webhook a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map . Response
	WebhookETagged(source externalapi.WebhookResource) externalapi.WebhooksGetOKHeaders
	// A Webhook a create answers: where it is read and its Revision as the ETag.
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map ID Location | webhookLocation
	// goverter:map . Response
	WebhookCreated(source externalapi.WebhookResource) externalapi.WebhookResourceHeaders
	// An Integration a read or an update answers: its Revision is the ETag (ADR 0222).
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map . Response
	IntegrationETagged(source externalapi.IntegrationResource) externalapi.IntegrationsGetOKHeaders
	// An Integration a create answers: where it is read and its Revision as the ETag.
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map ID Location | integrationLocation
	// goverter:map . Response
	IntegrationCreated(source externalapi.IntegrationResource) externalapi.IntegrationResourceHeaders
	// The Workspace a read answers: its Revision is the ETag (ADR 0222).
	// goverter:skipCopySameType
	// goverter:map Revision ETag | revisionETag
	// goverter:map . Response
	WorkspaceETagged(source externalapi.WorkspaceResource) externalapi.WorkspaceResourceHeaders
	// A Sending domain a create answers: where it is read.
	// goverter:skipCopySameType
	// goverter:map ID Location | sendingDomainLocation
	// goverter:map . Response
	SendingDomainCreated(source externalapi.SendingDomainResource) externalapi.SendingDomainResourceHeaders
	// A Tracking domain a create answers: where it is read.
	// goverter:skipCopySameType
	// goverter:map ID Location | trackingDomainLocation
	// goverter:map . Response
	TrackingDomainCreated(source externalapi.TrackingDomainResource) externalapi.TrackingDomainResourceHeaders

	// The figures are the report's Figures, as the Broadcast's Channel reports them: one it does not
	// report is null.
	// goverter:map Figures.Recipients RecipientsTotal
	// goverter:map Figures.Sent SentCount
	// goverter:map Figures.Skipped SkippedCount
	// goverter:map Figures.Pending PendingCount
	// goverter:map Figures.Failed FailedCount
	// goverter:map Figures.Unconfirmed UnconfirmedCount
	// goverter:map Figures.Cancelled CancelledCount
	// goverter:map MachineOpens.MachineOpenedCount MachineOpenedCount
	// goverter:map Figures.Opened OpenedCount
	// goverter:map Figures.Clicked ClickedCount
	// goverter:map Figures.Unsubscribed UnsubscribedCount
	// goverter:map Figures.Delivered DeliveredCount
	// goverter:map Figures.Undelivered UndeliveredCount
	// goverter:map Figures.Read ReadCount
	// goverter:map Figures.Bounced BouncedCount
	// goverter:map Figures.Complained ComplainedCount
	// goverter:map Figures.Captured CapturedCount
	// goverter:map Figures.Untracked UntrackedCount
	// goverter:map Figures.SingleZone SingleZoneCount
	// goverter:map Figures.OpenRate OpenRate
	// goverter:map Figures.ClickRate ClickRate
	// goverter:map Figures.SkippedByReason SkippedByReason
	// goverter:map Figures.WaitingByCause WaitingByCause
	// goverter:map Due.FirstDueAt FirstDueAt
	// goverter:map Due.LastDueAt LastDueAt
	// goverter:map Due.NotYetDueCount NotYetDueCount
	// goverter:map Earned.Revenue Revenue
	// goverter:map Earned.RevenuePerRecipient RevenuePerRecipient
	BroadcastReportToResource(source broadcasts.Report) externalapi.BroadcastReport

	// The review of a Broadcast (ADR 0132): the revision it was read on, its unapproved authors, its
	// Segment's last author and the hosts its message reaches.
	// goverter:map SegmentAuthor SegmentAuthor | optAuthor
	// goverter:map SegmentVersion | optVersionNumber
	// goverter:map Recipients | optInt32
	// goverter:map Refusals | reviewRefusals
	BroadcastReviewToResource(source broadcasts.Review) externalapi.BroadcastReview
	// The warnings a review lists (ADR 0272): each with its code, message and the figures behind it,
	// and for a Content check the lint finding.
	// goverter:map Finding | optLintFinding
	ReviewWarningToResource(source broadcasts.Warning) externalapi.ReviewWarning
	// goverter:enum:transform value
	ReviewWarningCodeToResource(source broadcasts.WarningCode) externalapi.ReviewWarningCode
	// goverter:map Recipients | optInt32
	// goverter:map PerDay | optInt32
	// goverter:map FinishesAt | optTimestamp
	// goverter:map SendingDomain | optNonEmpty
	// goverter:map BusiestDay | optInt32
	// goverter:map SmallAudience | optInt32
	ReviewWarningFiguresToResource(source broadcasts.WarningFigures) externalapi.ReviewWarningFigures
	// An author's User, token and client are columns of its row, nested in the contract, each only
	// when the author has one.
	// goverter:map Author.Kind Kind
	// goverter:map . User | authorUser
	// goverter:map . Token | authorToken
	// goverter:map . Client | authorClient
	AuthorToResource(source ent.AuthorRecord) externalapi.Author
	AuthorsToResources(source []ent.AuthorRecord) []externalapi.Author
	// goverter:map UserID ID | optEntityID
	// goverter:map UserName Name
	AuthorUserToResource(source ent.Author) externalapi.AuthorUser
	// goverter:map TokenID ID | optEntityID
	// goverter:map TokenName Name
	AuthorTokenToResource(source ent.Author) externalapi.AuthorToken
	// goverter:map ClientName Name
	// goverter:map ClientHost Host | omitEmpty
	AuthorClientToResource(source ent.Author) externalapi.AuthorClient
	// goverter:enum:transform value
	TemplatePurposeToResource(source templatepurpose.Purpose) externalapi.TemplatePurpose
	// goverter:enum:transform value
	AuthorKindToResource(source authorkind.Kind) externalapi.AuthorKind
	// The review of an Automation's draft (ADR 0132): the revision it was read on, its unapproved
	// authors and the hosts the version would reach.
	// goverter:autoMap Review
	AutomationDraftReviewToResource(source automations.Review) externalapi.AutomationDraftReview
	// The review of a Rule's draft (ADR 0132), as an Automation's.
	RuleDraftReviewToResource(source rules.Review) externalapi.RuleDraftReview
	// A reviewed host's name and URL are fields of its contenthosts.Host, each only when it has one.
	// goverter:map Host.Host Host | optNonEmpty
	// goverter:map Host.URL URL | optNonEmpty
	// goverter:map Host.Uses Uses
	ReviewHostToResource(source knownhosts.Reviewed) externalapi.ReviewHost
	// goverter:enum:transform value
	HostUseToResource(source contenthosts.Use) externalapi.HostUse
	// The Reporting currency is the Workspace's, null until chosen.
	// goverter:autoMap Credited
	// goverter:map Currency ReportingCurrency
	MessageRevenueToResource(source orders.Revenue) externalapi.MessageRevenue
	// Revenue per recipient (ADR 0191) with the figures it is computed from: the value is in the
	// main unit, unrounded, and null with no Reporting currency or no tracked message.
	// goverter:map Currency ReportingCurrency
	RevenuePerRecipientToResource(source orders.PerRecipient) externalapi.RevenuePerRecipient
	AutomationReportToResource(source automations.Report) externalapi.AutomationReport
	// goverter:autoMap AutomationFigure
	// goverter:autoMap AutomationFigure.ResultFigure
	// goverter:autoMap AutomationFigure.ResultFigure.Figure
	AutomationWorkspaceResultToResource(source automations.WorkspaceResultFigures) externalapi.AutomationWorkspaceResult
	// goverter:autoMap Figure
	AutomationChannelResultToResource(source automations.ChannelResultFigure) externalapi.AutomationChannelResult
	// goverter:map Channel | automationEmailFiguresChannel
	AutomationEmailFiguresToResource(source automations.ChannelFigures) externalapi.AutomationEmailFigures
	// goverter:map Channel | automationSmsFiguresChannel
	AutomationSmsFiguresToResource(source automations.ChannelFigures) externalapi.AutomationSMSFigures
	// goverter:map Channel | automationTelegramFiguresChannel
	AutomationTelegramFiguresToResource(source automations.ChannelFigures) externalapi.AutomationTelegramFigures
	// goverter:map Channel | automationWhatsAppFiguresChannel
	AutomationWhatsAppFiguresToResource(source automations.ChannelFigures) externalapi.AutomationWhatsAppFigures
	// goverter:autoMap StepFigures
	AutomationVersionStepFiguresToResource(source automations.VersionStepFigures) externalapi.AutomationVersionStepFigures
	// A comparison's interval bounds are absent while they are infinite (the domain holds nil), and
	// its direction while it is not significant.
	// goverter:map ResultComparison.Lower Lower | github.com/getsphericon/sphericon/gen/external:NewOptFloat64FromPtr
	// goverter:map ResultComparison.Upper Upper | github.com/getsphericon/sphericon/gen/external:NewOptFloat64FromPtr
	// goverter:map Direction Direction | optComparisonDirection
	// goverter:autoMap ResultComparison
	PathComparisonToResource(source automations.PathComparison) externalapi.PathComparison
	// A Result's comparison has no status (ADR 0404); its bounds are absent as a PathComparison's are.
	// goverter:map Lower Lower | github.com/getsphericon/sphericon/gen/external:NewOptFloat64FromPtr
	// goverter:map Upper Upper | github.com/getsphericon/sphericon/gen/external:NewOptFloat64FromPtr
	ResultComparisonToResource(source automations.ResultComparison) externalapi.WorkspaceResultComparison
	// goverter:enum:transform value
	ComparedFigureToResource(source automations.Figure) externalapi.ComparedFigure
	// goverter:enum:transform value
	AbsentFigureReasonToResource(source automations.AbsentReason) externalapi.AbsentFigureReason
	// goverter:enum:transform value
	ComparisonStatusToResource(source statistics.Status) externalapi.ComparisonStatus
	// goverter:enum:transform value
	// goverter:enum:map NoDirection @ignore
	ComparisonDirectionToResource(source statistics.Direction) externalapi.ComparisonDirection
	// goverter:autoMap ResultCounts
	// goverter:map AverageDuration AverageDurationSeconds
	AutomationPeriodResultsToResource(source automations.PeriodResults) externalapi.AutomationPeriodResults
	// goverter:autoMap ResultCounts
	AutomationResultsPointToResource(source automations.ResultsPoint) externalapi.AutomationResultsPoint
	AutomationResultsToResource(source automations.Results) externalapi.AutomationResults

	// The Overview (ADR 0370): the Results of the Workspace. Its figures are nested in the module as
	// the frontend's reports hold them, and flat in the contract. A series nobody asked for stays absent.
	// goverter:map Current Period
	// goverter:map Previous PreviousPeriod
	// goverter:map . Contacts
	AnalyticsOverviewToResource(source *analyticsreport.Results) externalapi.AnalyticsOverviewResource
	AnalyticsDaysToResource(source analyticsreport.Period) externalapi.AnalyticsDays
	// goverter:map . Period
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	AdLinksToResource(source *analyticsreport.AdLinks) externalapi.AdLinksResource
	// goverter:enum:transform value
	AdLinkStepToResource(source adlinks.Step) externalapi.AdLinkStep

	// The report of campaigns (ADR 0427).
	// goverter:autoMap Rows
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	CampaignReportToResource(source *analyticsreport.Campaigns) *externalapi.CampaignReport
	// goverter:autoMap CampaignFigures
	CampaignRowToResource(source analyticsreport.CampaignRow) externalapi.CampaignRow
	// goverter:enum:transform value
	CampaignRowKindToResource(source analyticsreport.CampaignRowKind) externalapi.CampaignRowKind
	CampaignOverlapToResource(source analyticsreport.CampaignOverlap) externalapi.CampaignOverlap
	// goverter:map . Currency | currencyOf
	// goverter:map . Amount
	CampaignAmountToResource(source money.Amount) externalapi.CampaignAmount
	// goverter:map Contacts.Total Total
	// goverter:map Current.NewContacts Created
	// goverter:map Previous.NewContacts PreviousCreated
	AnalyticsContactsToResource(source analyticsreport.Results) externalapi.AnalyticsContacts
	// goverter:useEmptyOnNil:slice no
	// goverter:map Currency ReportingCurrency
	// goverter:autoMap Compared
	AnalyticsRevenueToResource(source analyticsreport.RevenueResults) externalapi.AnalyticsRevenue
	// goverter:map Total Revenue
	// goverter:map Credited AttributedRevenue
	// goverter:map CreditedOrders AttributedOrders
	AnalyticsRevenueFiguresToResource(source analyticsreport.RevenueFigures) externalapi.AnalyticsRevenueFigures
	// goverter:useEmptyOnNil:slice no
	// goverter:map Channel | analyticsEmailChannel
	// goverter:autoMap Email
	AnalyticsEmailRowToResource(source analyticsreport.ChannelResults) externalapi.AnalyticsEmailRow
	// goverter:useEmptyOnNil:slice no
	// goverter:map Channel | analyticsSMSChannel
	// goverter:autoMap SMS
	AnalyticsSMSRowToResource(source analyticsreport.ChannelResults) externalapi.AnalyticsSMSRow
	// goverter:useEmptyOnNil:slice no
	// goverter:map Channel | analyticsTelegramChannel
	// goverter:autoMap Telegram
	AnalyticsTelegramRowToResource(source analyticsreport.ChannelResults) externalapi.AnalyticsTelegramRow
	// goverter:useEmptyOnNil:slice no
	// goverter:map Channel | analyticsWhatsAppChannel
	// goverter:autoMap WhatsApp
	AnalyticsWhatsAppRowToResource(source analyticsreport.ChannelResults) externalapi.AnalyticsWhatsAppRow
	// goverter:autoMap EmailPeriod
	// goverter:autoMap EmailPeriod.ChannelPeriod
	// goverter:autoMap Flow
	AnalyticsEmailFiguresToResource(source analyticsreport.EmailFigures) externalapi.AnalyticsEmailFigures
	// goverter:autoMap SMSPeriod
	// goverter:autoMap SMSPeriod.ChannelPeriod
	// goverter:map Flow.Subscribed Subscribed
	// goverter:map Flow.Unsubscribed Unsubscribed
	AnalyticsSMSFiguresToResource(source analyticsreport.SMSFigures) externalapi.AnalyticsSMSFigures
	// goverter:autoMap TelegramPeriod
	// goverter:autoMap TelegramPeriod.ChannelPeriod
	// goverter:map Flow.Subscribed Subscribed
	// goverter:map Flow.Unsubscribed Unsubscribed
	AnalyticsTelegramFiguresToResource(source analyticsreport.TelegramFigures) externalapi.AnalyticsTelegramFigures
	// goverter:autoMap WhatsAppPeriod
	// goverter:autoMap WhatsAppPeriod.ChannelPeriod
	// goverter:map Flow.Subscribed Subscribed
	// goverter:map Flow.Unsubscribed Unsubscribed
	AnalyticsWhatsAppFiguresToResource(source analyticsreport.WhatsAppFigures) externalapi.AnalyticsWhatsAppFigures
	// goverter:useEmptyOnNil:slice no
	// goverter:autoMap Compared
	// goverter:map VisitorsDeletedUpTo | nilTimestamp
	AnalyticsResultToResource(source analyticsreport.ResultSummary) externalapi.AnalyticsResult
	AnalyticsResultCountsToResource(source analyticsreport.ResultCounts) externalapi.AnalyticsResultCounts
	AnalyticsResultChannelToResource(source analyticsreport.ResultChannel) externalapi.AnalyticsResultChannel
	// goverter:enum:transform value
	AnalyticsResultChannelNameToResource(source channels.Channel) externalapi.AnalyticsResultChannelName
	WorkspaceResultMessagesFigureToResource(source workspaceresults.Figure) externalapi.WorkspaceResultFigure
	APITokenToInfo(source *ent.APIToken) externalapi.APITokenInfo
	APITokensToInfos(source []*ent.APIToken) []externalapi.APITokenInfo
	APITokenPage(source pagination.Page[*ent.APIToken]) *externalapi.APITokenPage
	// The Segment is read with its authors loaded (`WithAuthors`, ADR 0132).
	// goverter:map Edges.Authors Authors | segmentAuthors
	SegmentToResource(source *ent.Segment) (externalapi.SegmentResource, error)
	// An armed use of a Segment (ADR 0316): the version it pinned, and a Broadcast's Channel.
	// goverter:map Version SegmentVersion
	// goverter:map Channel | nilUseChannel
	SegmentUseToResource(source segmentuses.Use) externalapi.SegmentUse
	// goverter:enum:transform value
	UsedByKindToResource(source segmentuses.Kind) externalapi.UsedByKind
	SegmentUsesToResources(source []segmentuses.Use) []externalapi.SegmentUse
	SegmentUseListPage(source pagination.Page[segmentuses.Use]) *externalapi.SegmentUseList
	// A Segment as the list answers it, without its Condition.
	// goverter:map Edges.Authors Authors | segmentAuthors
	SegmentToSummary(source *ent.Segment) externalapi.SegmentSummary
	SegmentsToSummaries(source []*ent.Segment) []externalapi.SegmentSummary
	// A version's author is the one that made it, with both its times the version's (ADR 0316).
	// goverter:map . Author | versionAuthor
	SegmentVersionToResource(source *ent.SegmentVersion) (externalapi.SegmentVersionResource, error)
	// A list read by number (ADR 0342) is the module's pagination.Page, which maps whole.
	SegmentVersionPage(source pagination.Page[*ent.SegmentVersion]) (*externalapi.SegmentVersionPage, error)
	// The Template is read with its authors loaded (`WithAuthors`, ADR 0132).
	// goverter:map Edges.Authors Authors | templateAuthors
	EmailTemplateToResource(source *ent.EmailTemplate) externalapi.TemplateResource
	MessageStyleToResource(source emailblocks.Style) externalapi.MessageStyle
	// A Template as the list answers it, without its document.
	// goverter:map Edges.Authors Authors | templateAuthors
	EmailTemplateToSummary(source *ent.EmailTemplate) externalapi.TemplateSummary
	EmailTemplatesToSummaries(source []*ent.EmailTemplate) []externalapi.TemplateSummary

	// The traits of a batch item worth a look (ADR 0117, ADR 0138, ADR 0265); goverter checks each
	// member.
	// goverter:enum:transform value
	ContactBatchWarning(source contacts.Warning) externalapi.ContactBatchWarning
	ContactBatchWarnings(source []contacts.Warning) []externalapi.ContactBatchWarning

	// A lint finding (ADR 0040) names its element and detail only when the check has one.
	// goverter:map Element Element | optNonEmpty
	// goverter:map Detail Detail | optNonEmpty
	LintFindingToResource(source emailrender.Finding) externalapi.LintFinding
	LintFindingsToResource(source []emailrender.Finding) []externalapi.LintFinding

	// The email's document and style described to an agent (ADR 0218): two JSON Schemas as opaque
	// objects and the example as an array of opaque blocks.
	// goverter:map Document Document | schemaObject
	// goverter:map Style Style | schemaObject
	EmailSchemaToResource(source emailblocksrender.Description) externalapi.EmailSchemaResult
	ConditionTestsToResource(source condition.Tests) externalapi.CustomFieldConditionTests
	// goverter:enum:transform value
	TextOperatorToResource(source conditiontree.TextOperator) externalapi.TextOperator
	// goverter:enum:transform value
	MessageEngagementToResource(source conditiontree.Engagement) externalapi.MessageEngagement
	// goverter:enum:transform value
	NumberOperatorToResource(source conditiontree.NumberOperator) externalapi.NumberOperator
	// goverter:enum:transform value
	MomentOperatorToResource(source conditiontree.MomentOperator) externalapi.MomentOperator
	// goverter:enum:transform value
	PresenceOperatorToResource(source conditiontree.PresenceOperator) externalapi.PresenceOperator
	// goverter:map Type ConditionTests | customFieldConditionTests
	CustomFieldToResource(source *ent.CustomField) externalapi.CustomFieldResource
	CustomFieldsToResources(source []*ent.CustomField) []externalapi.CustomFieldResource
	TagToResource(source *ent.Tag) externalapi.TagResource
	StartLinkToResource(source integrations.StartLink) externalapi.TelegramStartLinkResource
	WhatsAppStartLinkToResource(source integrations.StartLink) externalapi.WhatsAppStartLinkResource
	PreferenceLinkToResource(source messagetoken.NarrowingLink) externalapi.PreferenceLinkResource
	TagsToResources(source []*ent.Tag) []externalapi.TagResource
	// The live version and the draft are the edges the automations module loads (ADR 0065).
	// goverter:map LiveVersion Live | automationVersionOrNull
	// goverter:map DraftVersion Draft | automationVersionOrNull
	// Only a Deactivate answers the Enrollments it ended (AutomationDeactivatedToResource).
	// goverter:map Ended | noEnded
	AutomationToResource(source *ent.Automation) (externalapi.AutomationResource, error)
	// An Automation Deactivate answers, with how many Enrollments it ended (ADR 0212).
	// goverter:autoMap Automation
	// goverter:map Automation.LiveVersion Live | automationVersionOrNull
	// goverter:map Automation.DraftVersion Draft | automationVersionOrNull
	// goverter:map Ended | endedCount
	AutomationDeactivatedToResource(source automations.Deactivated) (externalapi.AutomationResource, error)
	// An Automation a Deactivate answers: its Revision is the ETag (ADR 0222).
	// goverter:map . ETag | deactivatedETag
	// goverter:map . Response | automationDeactivatedResource
	AutomationDeactivated(source automations.Deactivated) (externalapi.AutomationsGetOKHeaders, error)
	// An Automation as the list answers it: which versions it has, without them.
	// goverter:map LiveVersion HasLive | hasAutomationVersion
	// goverter:map DraftVersion HasDraft | hasAutomationVersion
	AutomationToSummary(source *ent.Automation) externalapi.AutomationSummary
	AutomationsToSummaries(source []*ent.Automation) []externalapi.AutomationSummary
	// The stored definition string (the executor's JSON format) is decoded into the typed steps
	// DTO at this boundary. The contract names the version "number".
	// goverter:map Version Number | count
	// goverter:map Steps | automationPath
	// goverter:map . Trigger | automationTrigger
	// goverter:map . ExitEvents | automationExits
	// goverter:map Goal GoalEvent | automationGoal
	// goverter:map . StructuralWarnings | automationStructuralWarnings
	AutomationVersionToResource(source *ent.AutomationVersion) (externalapi.AutomationVersion, error)
	AutomationExitsToResources(source []eventmatcher.Matcher) ([]externalapi.AutomationExitMatcher, error)
	// goverter:map . Selection | automationExitSelection
	// goverter:map Filter | eventFilter
	// goverter:map CoversAutomationEmail | optTrue
	AutomationExitToResource(source eventmatcher.Matcher) (externalapi.AutomationExitMatcher, error)
	// goverter:enum:transform value
	AutomationWarningCode(source automations.WarningCode) externalapi.AutomationStructuralWarningCode
	// goverter:enum:transform value
	AutomationWarningSetting(source automations.WarningSetting) externalapi.AutomationWarningSetting
	// goverter:map Setting | structuralWarningSetting
	// goverter:map StepID StepID | optStepID
	AutomationStructuralWarningToResource(source automations.StructuralWarning) externalapi.AutomationStructuralWarning
	AutomationStructuralWarningsToResources(source []automations.StructuralWarning) []externalapi.AutomationStructuralWarning
	// goverter:map Steps | automationStepViews
	AutomationPathToResource(source automations.PathView) (externalapi.AutomationPath, error)
	// The arms of a Step, the module's masked view of each kind, which automationStepViews wraps.
	EmailStepToResource(source automations.EmailView) externalapi.EmailStep
	// An unsubscribe button or an image the Step has none of reads empty (ADR 0206).
	// goverter:useZeroValueOnPointerInconsistency
	TelegramStepToResource(source automations.TelegramView) externalapi.TelegramStep
	SmsStepToResource(source automations.SMSView) externalapi.SMSStep
	// goverter:map Content Content | nilStoredWhatsAppContent
	WhatsAppStepToResource(source automations.WhatsAppView) externalapi.WhatsAppStep
	WaitStepToResource(source automations.WaitView) externalapi.WaitStep
	WaitUntilStepToResource(source automations.WaitUntilView) (externalapi.WaitUntilStep, error)
	// goverter:map . Form | waitUntilTimeOfDayForm
	WaitUntilTimeOfDayToResource(source automationstep.TimeOfDay) externalapi.WaitUntilTimeOfDay
	// goverter:enum:transform value
	WeekdayToResource(source localcalendar.Weekday) externalapi.Weekday
	ApplyTagStepToResource(source automations.TagView) externalapi.ApplyTagStep
	RemoveTagStepToResource(source automations.TagView) externalapi.RemoveTagStep
	// The URL and the signing secret are never read back: they read blank (ADR 0206).
	// goverter:map URL | blank
	// goverter:map Secret | blank
	HttpStepToResource(source automations.HTTPView) externalapi.HTTPStep
	EndStepToResource(source automations.EndView) externalapi.EndStep
	EnrollStepToResource(source automations.EnrollView) externalapi.EnrollStep
	BranchStepToResource(source automations.BranchView) (externalapi.BranchStep, error)
	BranchPathToResource(source automations.BranchPathView) (externalapi.BranchPath, error)
	// A Step of the root's union as a Step of a fork's path: the two unions have the same arms, so
	// an arm one of them lacks fails generation (pathStepViews).
	// goverter:skipCopySameType
	PathStepSum(source externalapi.AutomationStepSum) externalapi.PathStepSum
	// goverter:enum:transform value
	PathStepType(source externalapi.AutomationStepSumType) externalapi.PathStepSumType
	// A Step of the root's union as a Step of a Split's path, as PathStepSum (splitPathStepViews).
	// goverter:skipCopySameType
	SplitPathStepSum(source externalapi.AutomationStepSum) externalapi.SplitPathStepSum
	// goverter:enum:transform value
	SplitPathStepType(source externalapi.AutomationStepSumType) externalapi.SplitPathStepSumType
	SplitStepToResource(source automations.SplitView) (externalapi.SplitStep, error)
	WaitForEventStepToResource(source automations.WaitForEventView) (externalapi.WaitForEventStep, error)
	SplitPathToResource(source automations.SplitPathView) (externalapi.SplitPath, error)
	// A header's value is never read back: it reads blank (ADR 0206).
	// goverter:map Value | blank
	AutomationHttpHeaderToResource(source automations.HeaderName) externalapi.AutomationHTTPHeader
	TelegramButtonToResource(source telegram.Button) externalapi.TelegramButton

	// The Integration's View: the row by name, and beside it what the integrations module built (the
	// Inbound adapter, the hook URL and the Provider limit). The
	// config is a oneOf, which integrationConfig wraps.
	// goverter:autoMap Row
	// goverter:map ProviderID Provider
	// goverter:map Config | integrationConfig
	// goverter:map Inbound | inboundResource
	// goverter:map InboundAdapters | inboundAdapterNames
	// goverter:map ConnectionHold | connectionHold
	// goverter:map SenderHold | connectionHold
	// goverter:map PerSecond ThroughputPerSecond
	IntegrationToResource(source integrations.View) (externalapi.IntegrationResource, error)

	// A Message is the delivery record of one send: its delivery state folds in what the provider reported.
	// goverter:map ClaimedAt CreatedAt
	// goverter:map TemplateID TemplateID | nilEntityID
	// goverter:map . DeliveryState | messageDeliveryState
	// goverter:map . Tracked | github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages:IsTracked
	// goverter:map ContactID ContactID | nilEntityID
	// goverter:map BroadcastID BroadcastID | nilEntityID
	// goverter:map AutomationID AutomationID | nilEntityID
	// goverter:map Subject Subject | github.com/getsphericon/sphericon/gen/external:NewNilStringFromPtr
	// goverter:map Failure Failure | messageFailure
	// goverter:map UndeliveredCode UndeliveredCode | github.com/getsphericon/sphericon/gen/external:NewNilStringFromPtr
	MessageToResource(source *ent.OutboundMessage) externalapi.MessageResource

	ImageToResource(source *ent.Image) externalapi.ImageResource
	// An Image an upload answers: where it is read.
	// goverter:map ID Location | imageLocation
	// goverter:map . Response | imageResource
	ImageCreated(source *ent.Image) externalapi.ImageResourceHeaders
	// goverter:enum:transform value
	ImageType(source imagetype.Type) externalapi.ImageType

	// A Captured message names its From as the contract does, and the nullable parts as null.
	// goverter:map FromEmail From
	// goverter:map OutboundMessageID OutboundMessageID | nilEntityID
	// goverter:map FromName FromName | github.com/getsphericon/sphericon/gen/external:NewNilStringFromPtr
	// goverter:map . SendingSource | capturedMessageSendingSource
	CapturedMessageToResource(source *ent.CapturedMessage) externalapi.CapturedMessageResource
	// The list leaves the content out.
	// goverter:map FromEmail From
	// goverter:map OutboundMessageID OutboundMessageID | nilEntityID
	// goverter:map FromName FromName | github.com/getsphericon/sphericon/gen/external:NewNilStringFromPtr
	// goverter:map . SendingSource | capturedMessageSendingSource
	CapturedMessageToSummary(source *ent.CapturedMessage) externalapi.CapturedMessageSummary
	CapturedMessagesToSummaries(source []*ent.CapturedMessage) []externalapi.CapturedMessageSummary
	// goverter:enum:transform value
	EntryPolicyToResource(source entrypolicy.Policy) externalapi.EntryPolicy
	// goverter:enum:transform value
	DateRecurrenceToResource(source localcalendar.Recurrence) externalapi.DateRecurrence
	// A date Trigger and a Wait until on a date show the same occurrence of a date (ADR 0126).
	// goverter:map . Kind | dateTriggerKind
	DateTriggerToResource(source datetrigger.Date) externalapi.DateTrigger
	// goverter:map . Form | waitUntilDateForm
	WaitUntilDateToResource(source datetrigger.Date) externalapi.WaitUntilDate
	// goverter:map Sent24h SentLast24h
	ProviderLimitToStatus(source providerlimit.Status) externalapi.ProviderLimitStatus
	// goverter:map Sent24h SentLast24h
	SendCapToResource(source providerlimit.SendCapStatus) externalapi.SendCap

	// The numeric key stays internal: the contract's id is the Workspace id.
	// The Send cap shown is the one the send path enforces (outboundmessages.Module.SendCapStatus),
	// which the Summary carries beside the row.
	// goverter:autoMap Workspace
	// goverter:map SendCap SendCap
	// goverter:map Workspace PostalAddress | workspaceAddress
	WorkspaceToResource(source workspaceview.Summary) externalapi.WorkspaceResource
	// goverter:map Line2 Line2 | optNonEmpty
	// goverter:map Line3 Line3 | optNonEmpty
	// goverter:map Sublocality Sublocality | optNonEmpty
	// goverter:map Locality Locality | optNonEmpty
	// goverter:map Region Region | optNonEmpty
	// goverter:map PostalCode PostalCode | optNonEmpty
	AddressToResource(source postaladdress.Address) externalapi.PostalAddress

	// The periods of the Control group report, the running one first (ADR 0163).
	ControlGroupPeriodsToResource(source []workspaceresults.ControlGroupPeriod) []externalapi.ControlGroupPeriodReport
	// The Control group report is its periods.
	// goverter:map Items Periods
	ControlGroupReportPage(source pagination.Page[workspaceresults.ControlGroupPeriod]) *externalapi.ControlGroupReport
	// The Reporting currency is the Workspace's, null until chosen.
	// goverter:map ControlGroupPeriod.Currency ReportingCurrency
	// goverter:autoMap ControlGroupPeriod
	ControlGroupPeriodToResource(source workspaceresults.ControlGroupPeriod) externalapi.ControlGroupPeriodReport
	ControlGroupComparisonToResource(source orders.Comparison) externalapi.ControlGroupComparison
	// The Workspace's sending rules (ADR 0134, ADR 0137), read only on this surface.
	SendingRulesToResource(source sendingrules.Rules) externalapi.SendingRules
	FrequencyCapToResource(source frequencycap.Setting) externalapi.FrequencyCap
	SendingWindowToResource(source sendingwindow.Setting) externalapi.SendingWindow
	SendingWindowHoursToResource(source window.OpenHours) externalapi.SendingWindowHours
	// goverter:enum:transform value
	FrequencyCapChannelToResource(source channels.Channel) externalapi.FrequencyCapChannel
	// Only SMS and WhatsApp have a Sending window (channels.Channel.HasSendingWindow).
	// goverter:enum:transform value
	// goverter:enum:map Email @panic
	// goverter:enum:map Telegram @panic
	SendingWindowChannelToResource(source channels.Channel) externalapi.SendingWindowChannel

	// The live version and the draft are the edges the rules module loads (ADR 0065).
	// goverter:map LiveVersion Live | ruleVersionOrNull
	// goverter:map DraftVersion Draft | ruleVersionOrNull
	RuleToResource(source *ent.Rule) (externalapi.RuleResource, error)
	// A Rule as the list answers it: which versions it has, without them.
	// goverter:map LiveVersion HasLive | hasRuleVersion
	// goverter:map DraftVersion HasDraft | hasRuleVersion
	RuleToSummary(source *ent.Rule) externalapi.RuleSummary
	RulesToSummaries(source []*ent.Rule) []externalapi.RuleSummary

	// The contract numbers a version; its Trigger events are the rows of its `triggers` edge,
	// loaded with it, and the stored actions JSON is decoded into the typed Actions.
	// goverter:map Version Number
	// goverter:map . TriggerEvents | ruleTriggerEvents
	RuleVersionToResource(source *ent.RuleVersion) (externalapi.RuleVersion, error)

	// The store names the Event's source id; the contract says whose it is.
	// goverter:map SourceID EventSourceID
	RuleFiringToResource(source *ent.RuleFiring) externalapi.RuleFiringResource
	RuleFiringsToResources(source []*ent.RuleFiring) []externalapi.RuleFiringResource

	RuleDryRunToResource(source rules.DryRun) externalapi.RuleDryRunResource

	// goverter:map . Failure | enrollmentFailure
	// goverter:map Occurrence | enrollmentOccurrence
	// goverter:map . Awaited | enrollmentAwaited
	// goverter:map . HTTP | enrollmentHTTP
	// goverter:map . Timeline | enrollmentTimeline
	EnrollmentToResource(source *ent.AutomationRun) externalapi.EnrollmentResource
	// goverter:map . Timeline | enrollmentTimeline
	// goverter:map . Failure | enrollmentFailure
	EnrollmentTimelineToResource(source *ent.AutomationRun) externalapi.EnrollmentTimeline
	// goverter:map HTTPStatus HTTPStatus | github.com/getsphericon/sphericon/gen/external:NewOptInt32FromPtr
	// goverter:map BranchOutcomes | timelineBranchOutcomes
	// goverter:map WentOn | optWentOn
	// goverter:map Outcome | optStepOutcome
	// goverter:map MessageState | optStepMessageState
	// goverter:map SkipReason | optStepSkipReason
	// goverter:map HTTPFailure HTTPFailure | optHTTPFailure
	// goverter:map EntryVerdict | optEntryVerdict
	// goverter:map RecipientIDs RecipientIds
	// goverter:map FieldValue | keptBody
	// goverter:map Failure Failure | stepFailure
	TimelineStepToResource(source automations.TimelineStep) externalapi.EnrollmentTimelineStep
	TimelineStepsToResources(source []automations.TimelineStep) []externalapi.EnrollmentTimelineStep
	PathPreviewToResource(source automations.PathPreviewResult) externalapi.PathPreviewResult
	PreviewStepsToResources(source []automations.PathPreviewStep) []externalapi.PathPreviewStep
	// goverter:map RecipientIDs RecipientIds
	// goverter:map FieldValue | keptBody
	// goverter:map BranchOutcomes | previewBranchOutcomes
	// goverter:map Send | previewSend
	// goverter:map EffectReason | optStepSkipReason
	// goverter:map WentOn | optWentOn
	// goverter:map EntryVerdict | optEntryVerdict
	PreviewStepToResource(source automations.PathPreviewStep) externalapi.PathPreviewStep
	// goverter:enum:transform value
	// goverter:enum:map SkipMissed @panic
	// goverter:enum:map SkipSendLocked @panic
	StepSkipReasonToResource(source automationstep.SkipReason) externalapi.StepSkipReason
	// goverter:enum:transform value
	AutomationStepKindToResource(source automationstep.Kind) externalapi.AutomationStepKind
	// goverter:enum:transform value
	WaitUntilWentOnToResource(source automationstep.WentOn) externalapi.WaitUntilWentOn
	// goverter:enum:transform value
	ConditionTruthToResource(source conditiontree.Truth) externalapi.ConditionTruth
	// goverter:enum:transform value
	EntryVerdictToResource(source automations.EntryVerdict) externalapi.EntryVerdict
	// goverter:enum:transform value
	StepOutcomeToResource(source automationstep.Outcome) externalapi.StepOutcome
	// goverter:enum:transform value
	StepMessageStateToResource(source deliverystate.State) externalapi.StepMessageState
	// goverter:map SkippedReason | optSkippedReason
	// goverter:map HoldReason | optHoldReason
	// goverter:map DeferralCause | optDeferralCause
	// goverter:map . RenderError | previewRenderError
	// goverter:map WhatsApp Whatsapp | previewWhatsApp
	PreviewSendToResource(source outboundmessages.PreviewSend) externalapi.PathPreviewSend
	// goverter:autoMap WhatsAppPreview
	PreviewWhatsAppToResource(source outboundmessages.PreviewWhatsAppMessage) externalapi.PathPreviewWhatsApp
	// goverter:enum:transform value
	PreviewVerdictToResource(source outboundmessages.PreviewVerdict) externalapi.PreviewSendVerdict
	PreviewMessageButtonToResource(source messaging.TelegramButton) externalapi.PreviewMessageButton
	// goverter:map Properties | awaitedProperties
	KeptEventToResource(source automations.KeptEvent) externalapi.KeptEvent
	KeptEventsToResources(source []automations.KeptEvent) []externalapi.KeptEvent
	// goverter:map Body | keptBody
	// goverter:map Dropped | keptDropped
	KeptResponseToResource(source automations.KeptResponse) externalapi.KeptResponse
	KeptResponsesToResources(source []automations.KeptResponse) []externalapi.KeptResponse
	// goverter:enum:transform value
	BodyDroppedToResource(source automationstep.BodyDropped) externalapi.HTTPBodyDropped
	// The store names the triggering Event's source id; the contract says whose it is.
	// goverter:map SourceID EventSourceID
	SkippedEntryToResource(source *ent.AutomationSkippedEntry) externalapi.SkippedEntryResource
	EnrollmentsToResources(source []*ent.AutomationRun) []externalapi.EnrollmentResource

	// An attempt says whether it was delivered by its failure kind, which a delivered one has none of.
	// goverter:map WebhookEndpointID WebhookID
	// goverter:map HTTPStatus Status | optInt32
	// goverter:map ErrorKind Kind | optWebhookAttemptKind
	// goverter:map ErrorKind Outcome | webhookAttemptOutcome
	WebhookAttemptToResource(source *ent.WebhookAttempt) externalapi.WebhookAttemptResource
	// goverter:enum:transform value
	WebhookAttemptOutcomeToResource(source webhookattemptoutcome.Outcome) externalapi.WebhookAttemptOutcome
	// goverter:enum:transform value
	WebhookAttemptOriginToResource(source webhookattemptorigin.Origin) externalapi.WebhookAttemptOrigin
	// A page of a Webhook endpoint's attempts read by number (ADR 0342).
	WebhookAttemptPage(source pagination.Page[*ent.WebhookAttempt]) *externalapi.WebhookAttemptPage

	// The new signing secret is shown once, as the answer to the rotation that made it.
	// goverter:map Endpoint.Secret Secret
	WebhookSecretRotationToResource(source webhookendpoints.SecretRotation) externalapi.WebhookSecretRotation

	// The signing secret is deliberately never part of an /api response; the failure state
	// is derived from the failure columns and a nil event filter renders as an empty list.
	// goverter:autoMap WebhookEndpoint
	// goverter:map WebhookEndpoint Failure | webhookFailure
	// goverter:map WebhookEndpoint Enabled | github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints:IsEnabled
	// goverter:map WebhookEndpoint EventTypes | webhookSelections
	// goverter:map WaitingDeliveries WaitingDeliveries | optInt32
	WebhookToResource(source webhookendpoints.Endpoint) (externalapi.WebhookResource, error)

	// The View carries the row, the DNS records its owner publishes and the envelopes its checks
	// read. The private key is never exposed.
	// goverter:autoMap Domain
	// goverter:map Domain.Domain Domain
	// goverter:map Records.DKIM DkimRecord
	// goverter:map Records.DMARC DmarcRecord
	// goverter:map Domain Verified | sendingDomainVerified
	// goverter:map Domain.DefaultReplyTo DefaultReplyTo | nilAddress
	SendingDomainToResource(source sendingdomains.View) externalapi.SendingDomainResource
	SendingDomainEnvelopesToResource(source []sendingdomains.Envelope) []externalapi.SendingDomainEnvelope
	MailFromRecordsToResource(source []sendingdomains.MailFromRecord) []externalapi.MailFromRecord
	// goverter:map Found | github.com/getsphericon/sphericon/gen/external:NewNilBoolFromPtr
	MailFromRecordToResource(source sendingdomains.MailFromRecord) externalapi.MailFromRecord
	// goverter:map MailFrom | envelopeMailFrom
	SendingDomainEnvelopeToResource(source sendingdomains.Envelope) externalapi.SendingDomainEnvelope
	// goverter:map OnMXFailure OnMxFailure
	SendingDomainMailFromToResource(source messaging.MailFrom) externalapi.SendingDomainMailFrom
	// goverter:map . Type | dnsRecordType
	DnsRecordToResource(source sendingdomains.Record) externalapi.DNSRecord

	// The View carries the row and the records the module builds for it.
	// goverter:autoMap Domain
	// goverter:map Domain.CheckedAt LastCheckedAt
	TrackingDomainToResource(source trackingdomains.View) externalapi.TrackingDomainResource
	TrackingDomainsToResources(source []trackingdomains.View) []externalapi.TrackingDomainResource
	TrackingDomainListPage(source pagination.Page[trackingdomains.View]) *externalapi.TrackingDomainList
	// goverter:map . Type | cnameRecordType
	CnameRecordToResource(source trackingdomains.Record) externalapi.CnameRecord
	// goverter:map . Type | ownershipRecordType
	OwnershipRecordToResource(source trackingdomains.OwnershipRecord) externalapi.DNSRecord

	// A Workspace that has not saved a Brand kit has no row to convert, so the mapper
	// takes the module's Kit.
	// goverter:map . UpdatedAt | brandKitUpdatedAt
	// goverter:map . Footer | brandKitFooter
	// goverter:map . DefaultFooter | brandKitDefaultFooter
	BrandKitToResource(source brandkits.Kit) externalapi.BrandKitResource

	// An action is mapped value by value: one the contract does not declare fails the generation.
	// goverter:enum:transform value
	AuditAction(source auditaction.Action) externalapi.AuditAction

	// goverter:map . Actor
	// goverter:map . Target
	AuditEntryToResource(source auditlog.View) externalapi.AuditEntryResource
	AuditEntriesToResources(source []auditlog.View) []externalapi.AuditEntryResource
	// A page of the Audit log by number (ADR 0342): the module's page of the customer's views.
	AuditEntryPage(source pagination.Page[auditlog.View]) *externalapi.AuditEntryPage
	// An entry's actor and target are columns of the entry, nested in the contract.
	// goverter:map ActorKind Kind
	// goverter:map ActorID ID
	// goverter:map ActorName Name
	AuditActorToResource(source auditlog.View) externalapi.AuditActor
	AuditCredentialToResource(source auditlog.Credential) externalapi.AuditCredential
	// goverter:map TargetType Type
	// goverter:map TargetID ID
	// goverter:map TargetName Name
	AuditTargetToResource(source auditlog.View) externalapi.AuditTarget

	SuppressionToResource(source *ent.Suppression) externalapi.SuppressionResource
	// goverter:map . SendingSource | unsubscribeSendingSource
	UnsubscribeToResource(source *ent.Unsubscribe) externalapi.UnsubscribeResource
	ConfirmationToResource(source *ent.Confirmation) externalapi.ConfirmationResource

	// The Engagement tracking consent of a Destination (ADR 0120), and what an observation did.
	// goverter:map Captured CapturedGrant
	EngagementTrackingConsentToResource(source engagementtracking.Consent) externalapi.EngagementTrackingConsent
	// goverter:map Consent.ID ID
	EngagementTrackingRecordedToResource(source engagementtracking.Recorded) externalapi.RecordedEngagementTrackingConsent
	// The Engagement tracking consent as it is recorded, read by id and listed.
	EngagementTrackingConsentRowToResource(source *ent.EngagementTrackingConsent) externalapi.EngagementTrackingConsentResource
	// goverter:enum:transform value
	EngagementTrackingStateToResource(source trackingconsent.State) externalapi.EngagementTrackingState
	// What the app holds about one Destination (the lookup), whether or not a Contact holds it.
	// goverter:map OptOuts Unsubscribes
	// goverter:map Tracking EngagementTracking
	DestinationStateToResource(source contactconsent.Destination) externalapi.DestinationState
	// A Contact's consent on every Channel it has a Destination on (ADR 0141, ADR 0213).
	// goverter:map Consent.Channels Channels
	ContactConsentToResource(source consentview.View) externalapi.ContactConsent
	ConsentAutomationToResource(source *ent.Automation) externalapi.ConsentAutomation
	ConsentBroadcastToResource(source *ent.Broadcast) externalapi.ConsentBroadcast
	ConsentTopicToResource(source *ent.Topic) externalapi.ConsentTopic
	ChannelConsentToResource(source contactconsent.Channel) externalapi.ChannelConsent
	// A Channel state is Send eligibility's (ADR 0213): the two enums hold the same members, so one
	// added on either side alone fails generation.
	// goverter:enum:transform value
	ChannelStateToResource(source eligibility.State) externalapi.ChannelState
	// goverter:enum:transform value
	ChannelStateChannelToResource(source channels.Channel) externalapi.ChannelStateChannel
	// goverter:map At ConfirmedAt
	DestinationConfirmationToResource(source eligibility.ConfirmationFact) externalapi.DestinationConfirmation
	// goverter:map At SuppressedAt
	DestinationSuppressionToResource(source eligibility.SuppressionFact) externalapi.DestinationSuppression
	// goverter:map Source SendingSource | sourceToResource
	// goverter:map At OptedOutAt
	StandingOptOutToResource(source contactconsent.OptOut) externalapi.StandingOptOut
	OptOutMessageToResource(source contactconsent.Message) externalapi.OptOutMessage
	// A Destination's Consent history (ADR 0141), past Destinations included.
	DestinationConsentHistoryToResource(source contactconsent.DestinationHistory) externalapi.DestinationConsentHistory
	// goverter:map EvidenceSource Source
	// goverter:map ReturnVia | nilConsentReturnVia
	// goverter:map LiftedRefusal | github.com/getsphericon/sphericon/gen/external:NewNilBoolFromPtr
	ConsentHistoryEntryToResource(source contactconsent.HistoryEntry) externalapi.ConsentHistoryEntry
	// goverter:enum:transform value
	ConsentHistoryKindToResource(source contactconsent.HistoryKind) externalapi.ConsentHistoryKind
	// goverter:enum:transform value
	EngagementTrackingChannelToResource(source channels.Channel) externalapi.EngagementTrackingChannel
	// goverter:enum:transform value
	EngagementTrackingReadingToResource(source engagementtracking.Reading) externalapi.EngagementTrackingReading
	// goverter:enum:transform value
	EngagementTrackingProvenanceToResource(source provenance.Tracking) externalapi.EngagementTrackingProvenance
	// goverter:enum:transform value
	EngagementTrackingDecisionToResource(source engagementtracking.Decision) externalapi.EngagementTrackingDecision
	// goverter:enum:transform value
	EngagementTrackingOutcomeToResource(source engagementtracking.Outcome) externalapi.EngagementTrackingOutcome

	// The Data export members (ADR 0021): the contract's typed projection of the
	// stored rows, so the ent JSON tags are never the public format.
	ContactToExport(source *ent.Contact) externalapi.ContactExportContact
	// A Source of a Contact (ADR 0425): what its address or lead did not give is null.
	// goverter:map CampaignID | nilText
	// goverter:map CampaignName | nilText
	// goverter:map UtmSource | nilText
	// goverter:map UtmMedium | nilText
	// goverter:map UtmTerm | nilText
	// goverter:map UtmContent | nilText
	// goverter:map Referrer | nilText
	ContactSourceToResource(source *ent.ContactSource) externalapi.ContactSource
	// goverter:enum:transform value
	ContactSourceKindToResource(source sourcekind.Kind) externalapi.ContactSourceKind
	TagToExport(source *ent.Tag) externalapi.ContactExportTag
	// goverter:map . Namespace | visitorNamespace
	VisitorToExport(source *ent.Visitor) externalapi.ContactExportVisitor
	// goverter:map . VisitorNamespace | eventVisitorNamespace
	EventToExport(source *ent.Event) externalapi.ContactExportEvent
	// goverter:map . SendingSource | unsubscribeSendingSource
	UnsubscribeToExport(source *ent.Unsubscribe) externalapi.ContactExportUnsubscribe
	SuppressionToExport(source *ent.Suppression) externalapi.ContactExportSuppression
	ConfirmationToExport(source *ent.Confirmation) externalapi.ContactExportConfirmation
	WhatsAppUserKeyToExport(source *ent.WhatsAppUserKey) externalapi.ContactExportWhatsappUserID
	// goverter:map . SendingSource | outboundMessageSendingSource
	// goverter:map Failure Failure | messageFailure
	OutboundMessageToExport(source *ent.OutboundMessage) externalapi.ContactExportOutboundMessage
	BroadcastRecipientToExport(source *ent.BroadcastRecipient) externalapi.ContactExportBroadcastRecipient

	// Pages: a list response is the module's pagination.Page mapped whole, its items through
	// the list methods above. Items the handler maps itself (an extra per item) arrive as a
	// page of resources (Page.Map).
	ContactPage(source pagination.Page[*ent.Contact]) *externalapi.ContactPage
	SegmentPage(source pagination.Page[*ent.Segment]) *externalapi.SegmentPage
	TopicPage(source pagination.Page[*ent.Topic]) *externalapi.TopicPage
	TemplatePage(source pagination.Page[*ent.EmailTemplate]) *externalapi.TemplatePage
	// goverter:skipCopySameType
	BroadcastPage(source pagination.Page[externalapi.BroadcastSummary]) *externalapi.BroadcastPage
	AutomationPage(source pagination.Page[*ent.Automation]) *externalapi.AutomationPage
	SkippedEntryPage(source pagination.Page[*ent.AutomationSkippedEntry]) *externalapi.SkippedEntryPage
	EnrollmentPage(source pagination.Page[*ent.AutomationRun]) *externalapi.EnrollmentPage
	RulePage(source pagination.Page[*ent.Rule]) *externalapi.RulePage
	RuleFiringPage(source pagination.Page[*ent.RuleFiring]) *externalapi.RuleFiringPage
	CapturedMessagePage(source pagination.Page[*ent.CapturedMessage]) *externalapi.CapturedMessagePage
	// A list read by number (ADR 0342) is the module's pagination.Page, which maps whole: the
	// items and the totals share their names with the named NumberedPage of the resource.
	TagPage(source pagination.Page[*ent.Tag]) *externalapi.TagPage
	ContactTagPage(source pagination.Page[*ent.Tag]) *externalapi.ContactTagPage
	MessagePage(source pagination.Page[*ent.OutboundMessage]) *externalapi.MessagePage
	ImagePage(source pagination.Page[*ent.Image]) *externalapi.ImagePage
	SuppressionPage(source pagination.Page[*ent.Suppression]) *externalapi.SuppressionPage
	UnsubscribePage(source pagination.Page[*ent.Unsubscribe]) *externalapi.UnsubscribePage
	ConfirmationPage(source pagination.Page[*ent.Confirmation]) *externalapi.ConfirmationPage
	EngagementTrackingConsentPage(source pagination.Page[*ent.EngagementTrackingConsent]) *externalapi.EngagementTrackingConsentPage
	CustomFieldPage(source pagination.Page[*ent.CustomField]) *externalapi.CustomFieldPage
	EventActionList(source pagination.Page[string]) *externalapi.EventActionList

	// An Event of the log, whole and as the list has it.
	// goverter:map . Channel | eventChannel
	// goverter:map ContactID ContactID | nilEntityID
	// goverter:map BroadcastID BroadcastID | nilEntityID
	// goverter:map AutomationID AutomationID | nilEntityID
	EventToResource(source *ent.Event) externalapi.EventResource
	// goverter:map . Channel | eventChannel
	// goverter:map ContactID ContactID | nilEntityID
	// goverter:map BroadcastID BroadcastID | nilEntityID
	// goverter:map AutomationID AutomationID | nilEntityID
	EventToSummary(source *ent.Event) externalapi.EventSummary
	EventPage(source pagination.Page[*ent.Event]) *externalapi.EventPage
	EventPropertiesToList(source eventlogpage.Properties) externalapi.EventPropertyList
	// goverter:map Examples | eventPropertyExamples
	EventPropertyToResource(source eventlogpage.Property) externalapi.EventPropertyResource
	// goverter:enum:transform value
	EventPropertyTypeToResource(source eventlogpage.PropertyType) externalapi.EventPropertyType
	// goverter:skipCopySameType
	WebhookPage(source pagination.Page[externalapi.WebhookResource]) *externalapi.WebhookPage
	// goverter:skipCopySameType
	SendingDomainPage(source pagination.Page[externalapi.SendingDomainResource]) *externalapi.SendingDomainPage
	IntegrationPage(source pagination.Page[integrations.View]) (*externalapi.IntegrationPage, error)
	// The window is the one the request named, which the rates do not carry.
	// goverter:context windowDays
	SendingDomainRatesList(source pagination.Page[reputation.DomainRates], windowDays int32) *externalapi.SendingDomainRatesList
	// goverter:context windowDays
	// goverter:map Domain.ID SendingDomainID
	// goverter:map Domain.Domain Domain
	// goverter:map Complaint ComplaintRate
	// goverter:map Bounce BounceRate
	// goverter:map SenderRejection SenderRejectionRate
	// goverter:map WindowDays | windowDaysOf
	SendingDomainRatesToResource(source reputation.DomainRates, windowDays int32) externalapi.SendingDomainRatesResource
	RateToTriple(source ratio.Rate) externalapi.RateTriple
	// A row of the split by Mailbox provider (ADR 0185): the complaint rate is null where the
	// provider reports none.
	// goverter:map Complained ComplainedCount
	// goverter:map Unconfirmed UnconfirmedCount
	MailboxProviderFiguresToResource(source mailboxproviders.Figures) externalapi.MailboxProviderFigures
	// A report off email answers null, not an empty list (the contract's `mailboxProviders` is `| null`).
	// goverter:useEmptyOnNil:slice no
	MailboxProvidersToResources(source []mailboxproviders.Figures) []externalapi.MailboxProviderFigures
	// goverter:enum:transform value
	MailboxProviderToResource(source mailboxproviders.Provider) externalapi.MailboxProvider

	// Enums: goverter checks each member, matched by value (tools/goverter); a member with no
	// counterpart is mapped with enum:map.
	// goverter:enum:transform value
	AutomationActivityStateToResource(source definitionstate.ActivityState) externalapi.AutomationActivityState
	// goverter:enum:transform value
	BroadcastSendStateToResource(source sendstate.State) externalapi.BroadcastSendState
	// goverter:enum:transform value
	BroadcastChannelToResource(source channels.Channel) externalapi.BroadcastChannel
	// goverter:enum:transform value
	CapturedMessageSurfaceToResource(source capturedsurface.Surface) externalapi.CapturedMessageSurface
	// goverter:enum:transform value
	ContactCreatedViaToResource(via createdvia.Via) externalapi.ContactCreatedVia
	// goverter:enum:transform value
	EmailVerifiedViaToResource(source emailverifiedvia.Via) externalapi.EmailVerifiedVia
	// goverter:enum:transform value
	OptOutViaToResource(source unsubscribevia.Via) externalapi.OptOutVia
	// goverter:enum:transform value
	HoldReasonToResource(source holdreason.Reason) externalapi.HoldReason
	// goverter:enum:transform value
	WinnerVerdictToResource(source winnerverdict.Verdict) externalapi.WinnerVerdict
	// goverter:enum:transform value
	WinnerMetricToResource(source winnermetric.Metric) externalapi.WinnerMetric
	// goverter:enum:transform value
	CustomFieldTypeToResource(source customfieldtype.Type) externalapi.CustomFieldType
	// goverter:enum:transform value
	EnrollmentFailureKindToResource(source runstate.FailureKind) externalapi.EnrollmentFailureKind
	// goverter:enum:transform value
	EnrollmentExitReasonToResource(source runstate.ExitReason) externalapi.EnrollmentExitReason
	// goverter:enum:transform value
	EnrollmentProgressStateToResource(source runstate.ProgressState) externalapi.EnrollmentProgressState
	// A skipped entry has the reasons of an entry only: the Steps' own reasons never reach it.
	// goverter:enum:transform value
	// goverter:enum:map SkipSuppressed @panic
	// goverter:enum:map SkipUnsubscribedEverything @panic
	// goverter:enum:map SkipUnsubscribedSource @panic
	// goverter:enum:map SkipControlGroup @panic
	// goverter:enum:map SkipNoConfirmation @panic
	// goverter:enum:map SkipAddressNotVerified @panic
	// goverter:enum:map SkipNoDestination @panic
	// goverter:enum:map SkipContactErased @panic
	// goverter:enum:map SkipNoLocalTime @panic
	// goverter:enum:map SkipFrequencyCap @panic
	// goverter:enum:map SkipInactiveTarget @panic
	// goverter:enum:map SkipDateTrigger @panic
	// goverter:enum:map SkipNoProperty @panic
	// goverter:enum:map SkipTypeMismatch @panic
	// goverter:enum:map SkipNoField @panic
	// goverter:enum:map SkipNoMembers @panic
	// goverter:enum:map SkipNoSystemSender @panic
	// goverter:enum:map SkipNotifyCap @panic
	// goverter:enum:map SkipRenderFailed @panic
	SkippedEntryReasonToResource(source automationstep.SkipReason) externalapi.SkippedEntryReason
	// goverter:map . Kind | genericConfigKind
	// goverter:map ConnectionID ConnectionID | optEntityID
	// goverter:map VerifyToken VerifyToken | optNonEmpty
	// goverter:map CallbackSetup CallbackSetup | optCallbackSetup
	// goverter:map AccountCallback AccountCallback | optAccountCallback
	GenericConfigToResource(source integrations.RedactedGeneric) externalapi.GenericConfig
	// goverter:map URL URL | optNonEmpty
	// goverter:map VerifyToken VerifyToken | optNonEmpty
	AccountCallbackToResource(source integrations.AccountCallback) externalapi.AccountCallback
	// goverter:enum:transform value
	CallbackSetupToResource(source messaging.CallbackSetup) externalapi.CallbackSetup
	// goverter:enum:transform value
	IntegrationChannelToResource(source channels.Channel) externalapi.IntegrationChannel
	// goverter:enum:transform value
	SendingDomainEnvelopeStateToResource(source sendingdomains.EnvelopeState) externalapi.SendingDomainEnvelopeState
	// goverter:enum:transform value
	MailFromStatusToResource(source providers.MailFromStatus) externalapi.MailFromStatus
	// goverter:enum:transform value
	MxFailureBehaviorToResource(source providers.MXFailureBehavior) externalapi.MxFailureBehavior
	// goverter:enum:transform value
	LintCodeToResource(source emailrender.Code) externalapi.LintCode
	// goverter:enum:transform value
	ProviderLimitSourceToResource(source providerlimit.Source) externalapi.ProviderLimitSource
	// goverter:enum:transform value
	ProviderLimitWarningToResource(source providerlimit.Warning) externalapi.ProviderLimitWarning
	// goverter:enum:transform value
	ConnectionStatusToResource(source connectionstatus.Status) externalapi.ConnectionStatus
	// goverter:enum:transform value
	ConnectionStandingWarningToResource(source providerlimit.StandingWarning) externalapi.ConnectionStandingWarning
	// goverter:enum:transform value
	RuleActionStatusToResource(source ruleaction.Outcome) externalapi.RuleActionStatus
	// goverter:map . Detail | ruleActionDetail
	RuleActionResultToResource(source ruleaction.Result) externalapi.RuleActionResult
	// goverter:enum:transform value
	RuleActionTypeToResource(source ruleaction.Type) externalapi.RuleActionType
	// goverter:enum:transform value
	RuleDryRunOutcomeToResource(source rules.DryRunOutcome) externalapi.RuleDryRunOutcome
	// goverter:enum:transform value
	RuleActivityStateToResource(source definitionstate.ActivityState) externalapi.RuleActivityState
	// goverter:enum:transform value
	SuppressionChannelToResource(source channels.Channel) externalapi.SuppressionChannel
	// The channel of an Unsubscribe and of a Confirmation.
	// goverter:enum:transform value
	ConsentChannelToResource(source channels.Channel) externalapi.ConsentChannel
	// goverter:enum:transform value
	ConfirmationProvenanceToResource(source provenance.Confirmation) externalapi.ConfirmationProvenance
	// goverter:enum:transform value
	SuppressionReasonToResource(source suppressionfact.Reason) externalapi.SuppressionReason
	// goverter:enum:transform value
	TrackingReasonToResource(source trackinghost.Reason) externalapi.TrackingReason
	// goverter:enum:transform value
	SkippedReasonToResource(source skipreason.Reason) externalapi.SkippedReason
	// goverter:enum:transform value
	SendingSourceKindToResource(source sendingsource.Kind) externalapi.SendingSourceKind
	// goverter:enum:transform value
	DeferralCauseToResource(source deferralcause.Cause) externalapi.DeferralCause
	// goverter:map Member Reason
	SkippedReasonCountToResource(source closedset.Count[skipreason.Reason]) externalapi.SkippedReasonCount
	// goverter:map Member Cause
	DeferralCauseCountToResource(source closedset.Count[deferralcause.Cause]) externalapi.DeferralCauseCount
	// goverter:enum:transform value
	TrackingDomainServingStateToResource(source trackinghost.ServingState) externalapi.TrackingDomainServingState
	// goverter:enum:transform value
	TrackingDomainRotationStateToResource(source trackinghost.RotationState) externalapi.TrackingDomainRotationState
	// goverter:enum:transform value
	WebhookDisabledReasonToResource(source webhookdisabled.Reason) externalapi.WebhookDisabledReason
	// What a delivery failed with: the kind a test send answers and a Webhook endpoint keeps.
	// goverter:enum:transform value
	WebhookErrorKindToResource(source webhookerror.Kind) externalapi.WebhookErrorKind
	// goverter:map Issue | optCheckIssue
	TopicSubscriptionToResource(source connections.TopicSubscription) externalapi.TopicSubscription
	TopicSubscriptionListPage(source pagination.Page[connections.TopicSubscription]) *externalapi.TopicSubscriptionList
}

// ExportMapper adapts the Converter to dataexport.Mapper.
type ExportMapper struct{ Converter }

func (m ExportMapper) Contact(r *ent.Contact) json.Marshaler { return new(m.ContactToExport(r)) }
func (m ExportMapper) Tag(r *ent.Tag) json.Marshaler         { return new(m.TagToExport(r)) }
func (m ExportMapper) Source(r *ent.ContactSource) json.Marshaler {
	return new(m.ContactSourceToResource(r))
}
func (m ExportMapper) Visitor(r *ent.Visitor) json.Marshaler { return new(m.VisitorToExport(r)) }
func (m ExportMapper) Event(r *ent.Event) json.Marshaler     { return new(m.EventToExport(r)) }
func (m ExportMapper) Unsubscribe(r *ent.Unsubscribe) json.Marshaler {
	return new(m.UnsubscribeToExport(r))
}
func (m ExportMapper) Suppression(r *ent.Suppression) json.Marshaler {
	return new(m.SuppressionToExport(r))
}
func (m ExportMapper) Confirmation(r *ent.Confirmation) json.Marshaler {
	return new(m.ConfirmationToExport(r))
}
func (m ExportMapper) WhatsAppUserKey(r *ent.WhatsAppUserKey) json.Marshaler {
	return new(m.WhatsAppUserKeyToExport(r))
}
func (m ExportMapper) OutboundMessage(r *ent.OutboundMessage) json.Marshaler {
	return new(m.OutboundMessageToExport(r))
}
func (m ExportMapper) BroadcastRecipient(r *ent.BroadcastRecipient) json.Marshaler {
	return new(m.BroadcastRecipientToExport(r))
}

// count narrows a message count to the contract's int32.
func count(n int) int32 { return narrow.Int32(n) }

// eventChannel is the Channel a System event applies to; null on every other Event.
func eventChannel(c Converter, e *ent.Event) externalapi.NilChannelStateChannel {
	channel := systemevent.ChannelOf(e.Action, e.Properties["channel"])
	return convert.NilVia[externalapi.NilChannelStateChannel](lo.EmptyableToPtr(channel), c.ChannelStateChannelToResource)
}

// eventPropertyExamples are the example values of an Event property, each a text, a number or a boolean.
func eventPropertyExamples(values []any) []externalapi.EventPropertyResourceExamplesItem {
	return lo.Map(values, func(value any, _ int) externalapi.EventPropertyResourceExamplesItem {
		switch v := value.(type) {
		case string:
			return externalapi.NewStringEventPropertyResourceExamplesItem(v)
		case bool:
			return externalapi.NewBoolEventPropertyResourceExamplesItem(v)
		case float64:
			return externalapi.NewFloat64EventPropertyResourceExamplesItem(v)
		}
		panic(fmt.Sprintf("an example of an Event property is a %T", value))
	})
}

// eventAction is one distinct action name of the Workspace's Events.
func eventAction(action string) externalapi.EventActionResource {
	return externalapi.EventActionResource{Action: action}
}

// maxPerDay narrows a rolling 24-hour limit to the contract's bounded int32.
func maxPerDay(n int) externalapi.MaxPerDay { return externalapi.MaxPerDay(narrow.Int32(n)) }

// workspaceTimezone is the Workspace time zone, UTC while an Owner has not set one (ADR 0057).
func workspaceTimezone(v *string) externalapi.TimeZoneName {
	return externalapi.TimeZoneName(timezone.Name(v))
}

// nilCurrencyCode is the Reporting currency, null until an Owner or Admin chooses one (ADR 0064).
func nilCurrencyCode(v *string) externalapi.NilCurrencyCode {
	return externalapi.NewNilCurrencyCodeFromPtr((*externalapi.CurrencyCode)(v))
}

// durationSeconds is a duration in whole seconds, null when there was nothing to measure.
func durationSeconds(d *time.Duration) externalapi.NilInt64 {
	return externalapi.NewNilInt64FromPtr(convert.WholeSeconds(d))
}

// connectionProviderLimit is the Provider limit a Connection's Integrations are held to (ADR 0327).
func connectionProviderLimit(c Converter, v connections.Account) externalapi.ProviderLimitStatus {
	return c.ProviderLimitToStatus(providerlimit.StatusOf(v.Connection, v.Sent24h))
}

// connectionStanding is what the provider says about a Connection's account (ADR 0327).
func connectionStanding(c Converter, v connections.Account) externalapi.ConnectionStanding {
	standing := v.Standing()
	return externalapi.ConnectionStanding{
		SettingsFault:         nilSettingsFault(standing.SettingsFault),
		SettingsStoppedAt:     nilTimestamp(standing.SettingsStoppedAt),
		ReportedMaxPerSecond:  nilInt32(standing.PerSecond),
		ReportedMaxPerDay:     nilInt32(standing.PerDay),
		Enforcement:           nilEnforcement(standing.Enforcement),
		Sandbox:               standing.Sandbox,
		QuotaCheckedAt:        nilTimestamp(standing.QuotaCheckedAt),
		QuotaUnavailableSince: nilTimestamp(standing.QuotaFailedAt),
		QuotaNotReported:      standing.QuotaNotReported,
		RefusedAt:             nilTimestamp(standing.RefusedAt),
		Hold:                  connectionHold(c, standing.Hold()),
		Warnings: lo.Map(standing.Warnings(), func(w providerlimit.StandingWarning, _ int) externalapi.ConnectionStandingWarning {
			return c.ConnectionStandingWarningToResource(w)
		}),
	}
}

// nilSettingsFault is why the app cannot use the stored settings (ADR 0349): null while it can.
func nilSettingsFault(v providers.SettingsFault) externalapi.NilConnectionSettingsFault {
	switch v {
	case providers.SettingsUnreadable:
		return externalapi.NewNilConnectionSettingsFault(externalapi.ConnectionSettingsFaultUnreadable)
	case providers.SettingsUnsupportedVersion:
		return externalapi.NewNilConnectionSettingsFault(externalapi.ConnectionSettingsFaultUnsupportedVersion)
	case providers.SettingsInvalid:
		return externalapi.NewNilConnectionSettingsFault(externalapi.ConnectionSettingsFaultInvalid)
	}
	return externalapi.NilConnectionSettingsFault{Null: true}
}

// nilEnforcement is what the provider is doing about the account's sending: null for nothing.
func nilEnforcement(v providers.Enforcement) externalapi.NilProviderEnforcement {
	switch v {
	case providers.EnforcementProbation:
		return externalapi.NewNilProviderEnforcement(externalapi.ProviderEnforcementProbation)
	case providers.EnforcementShutdown:
		return externalapi.NewNilProviderEnforcement(externalapi.ProviderEnforcementShutdown)
	case providers.EnforcementNone:
	}
	return externalapi.NilProviderEnforcement{Null: true}
}

// connectionHold is why a Connection holds its Integrations (ADR 0327); null when it holds none.
func connectionHold(c Converter, h holdreason.Reason) externalapi.NilHoldReason {
	return convert.NilVia[externalapi.NilHoldReason](lo.EmptyableToPtr(h), c.HoldReasonToResource)
}

// nilEntityID renders an optional reference: null when there is none.
func nilEntityID(v *int64) externalapi.NilEntityID {
	return externalapi.NewNilEntityIDFromPtr(convert.IDPtr[externalapi.EntityID](v))
}

const openFigureConfidence = externalapi.FigureConfidenceLow

func openCount(n int) externalapi.OpenCount {
	return externalapi.OpenCount{Value: count(n), Confidence: openFigureConfidence}
}

func openRate(v float32) externalapi.OpenRate {
	return externalapi.OpenRate{Value: v, Confidence: openFigureConfidence}
}

func nilOpenCount(v *int) externalapi.NilOpenCount {
	return convert.NilVia[externalapi.NilOpenCount](v, openCount)
}

func nilOpenRate(v *float32) externalapi.NilOpenRate {
	return convert.NilVia[externalapi.NilOpenRate](v, openRate)
}

// nilInt32 renders a limit: null when there is none.
func nilInt32(v *int) externalapi.NilInt32 {
	return externalapi.NewNilInt32FromPtr(convert.Int32Ptr(v))
}

// providerLimitSource is null exactly when the window has no limit (its source is empty).
func providerLimitSource(c Converter, v providerlimit.Source) externalapi.NilProviderLimitSource {
	return convert.NilVia[externalapi.NilProviderLimitSource](lo.EmptyableToPtr(v), c.ProviderLimitSourceToResource)
}

// windowDaysOf is the trailing window, in days, the request named for the rates.
//
// goverter:context windowDays
func windowDaysOf(windowDays int32) int32 { return windowDays }

func jsonObject(m map[string]any) externalapi.NilJSONObject {
	return convert.NilObject[externalapi.NilJSONObject](convert.RawObject[externalapi.JSONObject](m))
}

// smsVariantChannel is the Channel sms's Variant names.
func smsVariantChannel(*ent.BroadcastVariant) externalapi.SMSBroadcastVariantChannel {
	return externalapi.SMSBroadcastVariantChannelSMS
}

// telegramVariantChannel is the Channel telegram's Variant names.
func telegramVariantChannel(*ent.BroadcastVariant) externalapi.TelegramBroadcastVariantChannel {
	return externalapi.TelegramBroadcastVariantChannelTelegram
}

// nilAnalyticsResult is the overview's Workspace Result, null while the list is empty.
func nilAnalyticsResult(c Converter, v *analyticsreport.ResultSummary) externalapi.NilAnalyticsResult {
	return convert.NilVia[externalapi.NilAnalyticsResult](v, func(v analyticsreport.ResultSummary) externalapi.AnalyticsResult {
		return c.AnalyticsResultToResource(v)
	})
}

// emailResourceChannel is the Channel an email Broadcast's resource names.
func emailResourceChannel(channels.Channel) externalapi.EmailBroadcastResourceChannel {
	return externalapi.EmailBroadcastResourceChannelEmail
}

// smsResourceChannel is the Channel an SMS Broadcast's resource names.
func smsResourceChannel(channels.Channel) externalapi.SMSBroadcastResourceChannel {
	return externalapi.SMSBroadcastResourceChannelSMS
}

// whatsAppVariantChannel is the Channel WhatsApp's Variant names.
func whatsAppVariantChannel(*ent.BroadcastVariant) externalapi.WhatsAppBroadcastVariantChannel {
	return externalapi.WhatsAppBroadcastVariantChannelWhatsapp
}

// whatsAppResourceChannel is the Channel a WhatsApp Broadcast's resource names.
func whatsAppResourceChannel(channels.Channel) externalapi.WhatsAppBroadcastResourceChannel {
	return externalapi.WhatsAppBroadcastResourceChannelWhatsapp
}

// nilStoredWhatsAppContent is null while a Variant has no template chosen.
func nilStoredWhatsAppContent(c Converter, v *whatsappmessage.Content) externalapi.NilStoredWhatsAppContent {
	if v == nil {
		return externalapi.NilStoredWhatsAppContent{Null: true}
	}
	return externalapi.NewNilStoredWhatsAppContent(c.StoredWhatsAppContentToResource(*v))
}

func optStoredWhatsAppVariable(c Converter, v *whatsappmessage.Variable) externalapi.OptStoredWhatsAppVariable {
	if v == nil {
		return externalapi.OptStoredWhatsAppVariable{}
	}
	return externalapi.NewOptStoredWhatsAppVariable(c.StoredWhatsAppVariableToResource(*v))
}

func optStoredWhatsAppMedia(c Converter, v *whatsappmessage.Media) externalapi.OptStoredWhatsAppHeaderMedia {
	if v == nil {
		return externalapi.OptStoredWhatsAppHeaderMedia{}
	}
	return externalapi.NewOptStoredWhatsAppHeaderMedia(c.StoredWhatsAppMediaToResource(*v))
}

// telegramResourceChannel is the Channel a Telegram Broadcast's resource names.
func telegramResourceChannel(channels.Channel) externalapi.TelegramBroadcastResourceChannel {
	return externalapi.TelegramBroadcastResourceChannelTelegram
}

// noEnded is the Enrollments ended of an Automation that is not the answer of a Deactivate: unset.
func noEnded() externalapi.OptInt32 { return externalapi.OptInt32{} }

// endedCount is the Enrollments a Deactivate ended, as the resource answers them.
func endedCount(n int) externalapi.OptInt32 { return externalapi.NewOptInt32(narrow.Int32(n)) }

// automationResource is an Automation as its resource, which the wrappers of an answer carry.
func automationResource(c Converter, a *ent.Automation) (externalapi.AutomationResource, error) {
	return c.AutomationToResource(a)
}

// deactivatedETag is the ETag of the Automation a Deactivate answers: its Revision (ADR 0222).
func deactivatedETag(d automations.Deactivated) string { return etag.Of(d.Automation.Revision) }

// automationDeactivatedResource is what a Deactivate answered as its resource, which the wrapper of
// the answer carries.
func automationDeactivatedResource(c Converter, d automations.Deactivated) (externalapi.AutomationResource, error) {
	return c.AutomationDeactivatedToResource(d)
}

// ruleResource is a Rule as its resource, which the wrappers of an answer carry.
func ruleResource(c Converter, r *ent.Rule) (externalapi.RuleResource, error) {
	return c.RuleToResource(r)
}

// segmentResource is a Segment as its resource, which the wrappers of an answer carry.
func segmentResource(c Converter, s *ent.Segment) (externalapi.SegmentResource, error) {
	return c.SegmentToResource(s)
}

// templateResource is a Template as its resource, which the wrappers of an answer carry.
func templateResource(c Converter, t *ent.EmailTemplate) externalapi.TemplateResource {
	return c.EmailTemplateToResource(t)
}

// customFieldResource is a Custom field as its resource, which the wrappers of an answer carry.
func customFieldResource(c Converter, f *ent.CustomField) externalapi.CustomFieldResource {
	return c.CustomFieldToResource(f)
}

// unsubscribeResource is an Unsubscribe as its resource, which the wrappers of an answer carry.
func unsubscribeResource(c Converter, u *ent.Unsubscribe) externalapi.UnsubscribeResource {
	return c.UnsubscribeToResource(u)
}

// emailBroadcastResource, smsBroadcastResource and telegramBroadcastResource are a Broadcast as its
// Channel's resource, which the wrappers of an answer carry.
func emailBroadcastResource(c Converter, b *ent.Broadcast) externalapi.EmailBroadcastResource {
	return c.EmailBroadcastToResource(b)
}

func smsBroadcastResource(c Converter, b *ent.Broadcast) externalapi.SMSBroadcastResource {
	return c.SmsBroadcastToResource(b)
}

func whatsAppBroadcastResource(c Converter, b *ent.Broadcast) externalapi.WhatsAppBroadcastResource {
	return c.WhatsAppBroadcastToResource(b)
}

func telegramBroadcastResource(c Converter, b *ent.Broadcast) externalapi.TelegramBroadcastResource {
	return c.TelegramBroadcastToResource(b)
}

// emailBroadcastLocation, smsBroadcastLocation and telegramBroadcastLocation are where a Broadcast
// of the Channel is read.
func emailBroadcastLocation(b *ent.Broadcast) string {
	return apilinks.EmailBroadcastsGet(convert.ID[string](b.ID)).String()
}

func smsBroadcastLocation(b *ent.Broadcast) string {
	return apilinks.SMSBroadcastsGet(convert.ID[string](b.ID)).String()
}

func whatsAppBroadcastLocation(b *ent.Broadcast) string {
	return apilinks.WhatsappBroadcastsGet(convert.ID[string](b.ID)).String()
}

func telegramBroadcastLocation(b *ent.Broadcast) string {
	return apilinks.TelegramBroadcastsGet(convert.ID[string](b.ID)).String()
}

// emailVariantChannel is the Channel email's Variant names.
func emailVariantChannel(*ent.BroadcastVariant) externalapi.EmailBroadcastVariantChannel {
	return externalapi.EmailBroadcastVariantChannelEmail
}

// brandKitFooter is the footer a message starts with: the kit's, or the default while it has none.
func brandKitFooter(k brandkits.Kit) []externalapi.EmailBlock {
	return emailBlocks(k.FooterOrDefault())
}

// brandKitDefaultFooter is the footer of a Workspace that has set none, which a save can restore.
func brandKitDefaultFooter(brandkits.Kit) []externalapi.EmailBlock {
	return emailBlocks(brandkits.DefaultFooter())
}

// emailBlocks is a stored document of Email blocks as a resource's list of blocks; a message with
// nothing written has none.
func emailBlocks(doc json.RawMessage) []externalapi.EmailBlock {
	return convert.Blocks[[]externalapi.EmailBlock](doc)
}

// broadcastStyle is an email Broadcast's style, which every email Broadcast has.
func broadcastStyle(c Converter, style *emailblocks.Style) externalapi.MessageStyle {
	return c.MessageStyleToResource(lo.FromPtr(style))
}

// moneyAmount writes an amount with the places its currency has (ADR 0405).
// adSpendText is a name of an ad account or a campaign, null when the origin gave none.
func adSpendText(v string) externalapi.NilString {
	return convert.NilNonZero[externalapi.NilString](v)
}

// adSpendDay is a calendar day, held as midnight UTC of it.
func adSpendDay(t time.Time) time.Time { return t }

// adSpendCount is how often the ads were shown or clicked, null when unknown.
func adSpendCount(v *int64) externalapi.NilInt64 { return externalapi.NewNilInt64FromPtr(v) }

// adSpendAmount is an amount with the places its currency has.
func adSpendAmount(r *ent.AdSpend) externalapi.MoneyAmount {
	return moneyAmount(money.New(r.Spend, r.Currency))
}

func moneyAmount(a money.Amount) externalapi.MoneyAmount { return externalapi.MoneyAmount(a.String()) }

func currencyOf(a money.Amount) externalapi.CurrencyCode {
	return externalapi.CurrencyCode(a.Currency())
}

// nilMoneyAmount is an amount that is null while there is nothing to say it of.
func nilMoneyAmount(a *money.Amount) externalapi.NilMoneyAmount {
	if a == nil {
		return externalapi.NilMoneyAmount{Null: true}
	}
	return externalapi.NewNilMoneyAmount(moneyAmount(*a))
}

// nilCampaignOverlap is null unless more than one origin holds spend of the campaign for one day.
func nilCampaignOverlap(c Converter, v *analyticsreport.CampaignOverlap) externalapi.NilCampaignOverlap {
	if v == nil {
		return externalapi.NilCampaignOverlap{Null: true}
	}
	return externalapi.NewNilCampaignOverlap(c.CampaignOverlapToResource(*v))
}

func timestamp(t time.Time) externalapi.Timestamp {
	return externalapi.Timestamp(t)
}

// nilAddress is a stored address that may be absent, null when it is.
func nilAddress(v *emailaddress.Address) externalapi.NilEmailAddress {
	return externalapi.NewNilEmailAddressFromPtr((*externalapi.EmailAddress)(v))
}

// nilAddressString is an address as a nullable string.
func nilAddressString(v *emailaddress.Address) externalapi.NilString {
	return externalapi.NewNilStringFromPtr(addressPtrString(v))
}

func addressPtrString(a *emailaddress.Address) *string {
	if a == nil {
		return nil
	}
	return new(a.String())
}

// optStepID is a Step id absent when there is none.
func optStepID(v *automationstep.ID) externalapi.OptStepID {
	return externalapi.NewOptStepIDFromPtr((*externalapi.StepID)(v))
}

// nilStepID is the Step id an Automation message names, null for another kind of message.
func nilStepID(v *automationstep.ID) externalapi.NilStepID {
	return externalapi.NewNilStepIDFromPtr((*externalapi.StepID)(v))
}

// optEntityID is an id absent when there is none.
func optEntityID(v *int64) externalapi.OptEntityID {
	return externalapi.NewOptEntityIDFromPtr(convert.IDPtr[externalapi.EntityID](v))
}

func nilTimeZone(v *string) externalapi.NilTimeZoneName {
	return externalapi.NewNilTimeZoneNameFromPtr((*externalapi.TimeZoneName)(v))
}

func nilCountry(v *string) externalapi.NilCountryCode {
	return externalapi.NewNilCountryCodeFromPtr((*externalapi.CountryCode)(v))
}

func nilLocale(v *string) externalapi.NilLocaleTag {
	return externalapi.NewNilLocaleTagFromPtr((*externalapi.LocaleTag)(v))
}

func nilContactName(v *string) externalapi.NilContactName {
	return externalapi.NewNilContactNameFromPtr((*externalapi.ContactName)(v))
}

func nilContactCity(v *string) externalapi.NilContactCity {
	return externalapi.NewNilContactCityFromPtr((*externalapi.ContactCity)(v))
}

func nilImageURL(v *string) externalapi.NilImageURL {
	return externalapi.NewNilImageURLFromPtr((*externalapi.ImageURL)(v))
}

// nilSchedule is a Broadcast's schedule as the contract shows it (ADR 0157): its moment, or its local
// time with the span it runs over, or null while it is not scheduled.
func nilSchedule(b *ent.Broadcast) externalapi.NilBroadcastSchedule {
	switch s := broadcasts.ScheduleOf(b).(type) {
	case broadcasts.Moment:
		return externalapi.NewNilBroadcastSchedule(externalapi.BroadcastSchedule{OneOf: externalapi.NewMomentScheduleBroadcastScheduleSum(externalapi.MomentSchedule{
			Kind: externalapi.MomentScheduleKindMoment,
			At:   externalapi.Timestamp(s.At),
		})})
	case broadcasts.LocalTime:
		span, err := s.Span()
		if err != nil {
			// A stored schedule was written whole by Schedule: a time of another shape is a fault.
			panic(fmt.Sprintf("broadcast %d: stored local time: %v", b.ID, err))
		}
		return externalapi.NewNilBroadcastSchedule(externalapi.BroadcastSchedule{OneOf: externalapi.NewLocalTimeScheduleBroadcastScheduleSum(externalapi.LocalTimeSchedule{
			Kind:     externalapi.LocalTimeScheduleKindLocalTime,
			Date:     s.Date.Midnight(),
			Time:     externalapi.LocalTime(s.Time),
			StartsAt: externalapi.Timestamp(span.Start),
			EndsAt:   externalapi.Timestamp(span.End),
		})})
	case nil:
		return externalapi.NilBroadcastSchedule{Null: true}
	}
	panic(fmt.Sprintf("broadcast %d: unknown schedule", b.ID))
}

// scheduleIn is what a request schedules a Broadcast by, as the module takes it.
func scheduleIn(in externalapi.BroadcastScheduleInput) broadcasts.Schedule {
	if l, ok := in.OneOf.GetLocalTimeScheduleInput(); ok {
		return broadcasts.LocalTime{Date: localcalendar.DateOf(l.Date), Time: string(l.Time)}
	}
	return broadcasts.Moment{At: time.Time(in.OneOf.MomentScheduleInput.At)}
}

// nilTimestamp is a required time that may be null (the end of the period that runs now).
func nilTimestamp(v *time.Time) externalapi.NilTimestamp {
	return externalapi.NewNilTimestampFromPtr((*externalapi.Timestamp)(v))
}

// segmentCondition maps a Segment's Condition into the typed DTO. A stored Condition is checked when it
// is written, so one that does not decode is a broken row, and it fails the response.
func segmentCondition(g conditiontree.Segment) (externalapi.SegmentCondition, error) {
	return convert.Document[externalapi.SegmentCondition](g)
}

// automationTrigger maps a version's Trigger into the typed DTO by its kind: an Event matcher whose
// filter is checked as a stored Condition is (convert.Document).
func automationTrigger(c Converter, v *ent.AutomationVersion) (externalapi.AutomationTrigger, error) {
	switch t := automations.TriggerOf(v).(type) {
	case automations.DateTrigger:
		return externalapi.AutomationTrigger{OneOf: externalapi.NewDateTriggerAutomationTriggerSum(c.DateTriggerToResource(t.Date))}, nil
	case automations.EventTrigger:
		selection, err := convert.Document[externalapi.AutomationStartSelection](t.Matcher.Selection())
		if err != nil {
			return externalapi.AutomationTrigger{}, err
		}
		ev := externalapi.EventTrigger{
			Kind: externalapi.EventTriggerKindEvent, Selection: selection,
			EntryPolicy: c.EntryPolicyToResource(v.EntryPolicy), CooldownHours: externalapi.EntryCooldownHours(narrow.Int32(automations.CooldownHours(v))),
			EnrollmentKey: lo.FromPtr(v.EnrollmentKey),
		}
		ev.Filter, err = eventFilter(t.Matcher.Filter)
		if err != nil {
			return externalapi.AutomationTrigger{}, err
		}
		return externalapi.AutomationTrigger{OneOf: externalapi.NewEventTriggerAutomationTriggerSum(ev)}, nil
	}
	return externalapi.AutomationTrigger{}, fmt.Errorf("version %d has a trigger of no kind", v.ID)
}

func dateTriggerKind(datetrigger.Date) externalapi.DateTriggerKind {
	return externalapi.DateTriggerKindDate
}
func waitUntilDateForm(datetrigger.Date) externalapi.WaitUntilDateForm {
	return externalapi.WaitUntilDateFormDate
}

// dateOffsetDays is a date's offset in days, within the contract's bound when it was stored.
func dateOffsetDays(days int) externalapi.DateOffsetDays {
	return externalapi.DateOffsetDays(narrow.Int32(days))
}

// dateField maps a date Trigger's field into the typed DTO by its kind. A stored field is checked
// when it is written, so a kind it does not know is the birthday's never.
func dateField(f datetrigger.Field) externalapi.DateField {
	switch f.Kind {
	case datetrigger.CustomField:
		return externalapi.DateField{OneOf: externalapi.NewCustomFieldDateFieldDateFieldSum(externalapi.CustomFieldDateField{
			Kind: externalapi.CustomFieldDateFieldKindCustomField, Key: f.Key,
		})}
	case datetrigger.Birthday:
	}
	return externalapi.DateField{OneOf: externalapi.NewBirthdayDateFieldDateFieldSum(externalapi.BirthdayDateField{Kind: externalapi.BirthdayDateFieldKindBirthday})}
}

func automationExits(c Converter, v *ent.AutomationVersion) ([]externalapi.AutomationExitMatcher, error) {
	return c.AutomationExitsToResources(automations.ExitsOf(v))
}

// eventFilter decodes a matcher’s stored Condition into the typed Event filter.
func eventFilter(filter *conditiontree.EventFilter) (externalapi.OptEventFilter, error) {
	if filter == nil {
		return externalapi.OptEventFilter{}, nil
	}
	f, err := convert.Document[externalapi.EventFilter](*filter)
	if err != nil {
		return externalapi.OptEventFilter{}, err
	}
	return externalapi.NewOptEventFilter(f), nil
}

func optTrue(value bool) externalapi.OptBool {
	if value {
		return externalapi.NewOptBool(true)
	}
	return externalapi.OptBool{}
}

func automationExitSelection(m eventmatcher.Matcher) (externalapi.AutomationExitSelection, error) {
	return convert.Document[externalapi.AutomationExitSelection](m.Selection())
}

func eventMatcher(m eventmatcher.Matcher) (externalapi.EventMatcher, error) {
	f, err := eventFilter(m.Filter)
	if err != nil {
		return externalapi.EventMatcher{}, err
	}
	selection, err := convert.Document[externalapi.AutomationGoalSelection](m.Selection())
	return externalapi.EventMatcher{Selection: selection, Filter: f}, err
}

// resultMatcher maps a Result's matcher into the typed DTO.
func resultMatcher(m eventmatcher.Matcher) (externalapi.ResultMatcher, error) {
	f, err := eventFilter(m.Filter)
	if err != nil {
		return externalapi.ResultMatcher{}, err
	}
	selection, err := convert.Document[externalapi.WorkspaceResultSelection](m.Selection())
	return externalapi.ResultMatcher{Selection: selection, Filter: f}, err
}

// ResultMatchers maps the matchers suggested for the Results list.
func ResultMatchers(matchers []eventmatcher.Matcher) ([]externalapi.ResultMatcher, error) {
	out := make([]externalapi.ResultMatcher, len(matchers))
	for i, m := range matchers {
		var err error
		if out[i], err = resultMatcher(m); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// automationGoal maps a version's goal event into the typed DTO: null when there is none.
func automationGoal(goal *eventmatcher.Matcher) (externalapi.NilEventMatcher, error) {
	if goal == nil {
		return externalapi.NilEventMatcher{Null: true}, nil
	}
	m, err := eventMatcher(*goal)
	if err != nil {
		return externalapi.NilEventMatcher{}, err
	}
	return externalapi.NewNilEventMatcher(m), nil
}

// ruleCondition maps a Rule's Condition into the typed DTO, failing as segmentCondition does.
func ruleCondition(g conditiontree.Rule) (externalapi.RuleCondition, error) {
	return convert.Document[externalapi.RuleCondition](g)
}

// optSyncRunError leaves the failure of a run that had none out.
func optSyncRunError(c Converter, v *connections.SyncRunError) externalapi.OptSyncRunError {
	if v == nil {
		return externalapi.OptSyncRunError{}
	}
	return externalapi.NewOptSyncRunError(externalapi.SyncRunError{
		Code: c.SyncRunErrorCodeToResource(v.Code), Action: c.SyncRunActionToResource(v.Action),
	})
}

// optSkippedRecord leaves the last skipped record of a run that took them all out.
func optSkippedRecord(c Converter, v *syncedrecords.SkippedRecord) externalapi.OptSyncRunSkippedRecord {
	if v == nil {
		return externalapi.OptSyncRunSkippedRecord{}
	}
	return externalapi.NewOptSyncRunSkippedRecord(externalapi.SyncRunSkippedRecord{ID: v.ID, Reason: c.SyncRunSkipReasonToResource(v.Reason)})
}

func optTimestamp(v *time.Time) externalapi.OptTimestamp {
	return externalapi.NewOptTimestampFromPtr((*externalapi.Timestamp)(v))
}

func optInt32(v *int) externalapi.OptInt32 {
	return externalapi.NewOptInt32FromPtr(convert.Int32Ptr(v))
}

func optTrackingReason(c Converter, v *trackinghost.Reason) externalapi.OptTrackingReason {
	return convert.OptVia[externalapi.OptTrackingReason](v, c.TrackingReasonToResource)
}

// nilMailboxProvider is null on the row of the domains not yet looked up.
func nilMailboxProvider(c Converter, v *mailboxproviders.Provider) externalapi.NilMailboxProvider {
	return convert.NilVia[externalapi.NilMailboxProvider](v, c.MailboxProviderToResource)
}

// nilRate is null on the row of a provider that reports no complaints.
func nilRate(c Converter, v *ratio.Rate) externalapi.NilRateTriple {
	return convert.NilVia[externalapi.NilRateTriple](v, c.RateToTriple)
}

// messageDeliveryState is where the message is in its delivery, which the Outbound messages module decides.
func messageDeliveryState(c Converter, m *ent.OutboundMessage) externalapi.MessageDeliveryState {
	return c.DeliveryStateToResource(outboundmessages.DeliveryStateOf(m))
}

// nilSkippedReason is absent on every message but a skipped one, and on a row whose stored reason
// the closed list does not name.
func nilSkippedReason(c Converter, v *skipreason.Reason) externalapi.NilSkippedReason {
	return convert.NilVia[externalapi.NilSkippedReason](skipreason.Listed(v), c.SkippedReasonToResource)
}

func optEnrollmentExitReason(c Converter, v *runstate.ExitReason) externalapi.OptEnrollmentExitReason {
	return convert.OptVia[externalapi.OptEnrollmentExitReason](v, c.EnrollmentExitReasonToResource)
}

// optDeferralCause is absent on everything that does not wait.
func optDeferralCause(c Converter, v *deferralcause.Cause) externalapi.OptDeferralCause {
	return convert.OptVia[externalapi.OptDeferralCause](v, c.DeferralCauseToResource)
}

// enrollmentOccurrence is the occurrence of a date Trigger the enrollment was made for (ADR 0126):
// its anniversary year, or a once date's one occurrence; absent for one an Event or a rule began.
func enrollmentOccurrence(stored *datetrigger.StoredOccurrence) externalapi.OptEnrollmentOccurrence {
	if stored == nil {
		return externalapi.OptEnrollmentOccurrence{}
	}
	var sum externalapi.EnrollmentOccurrenceSum
	switch o := stored.Occurrence().(type) {
	case datetrigger.Yearly:
		sum = externalapi.NewYearlyEnrollmentOccurrenceEnrollmentOccurrenceSum(externalapi.YearlyEnrollmentOccurrence{
			Recurrence: externalapi.YearlyEnrollmentOccurrenceRecurrenceYearly, Year: count(o.Year),
		})
	case datetrigger.Once:
		sum = externalapi.NewOnceEnrollmentOccurrenceEnrollmentOccurrenceSum(externalapi.OnceEnrollmentOccurrence{
			Recurrence: externalapi.OnceEnrollmentOccurrenceRecurrenceOnce,
		})
	}
	return externalapi.NewOptEnrollmentOccurrence(externalapi.EnrollmentOccurrence{OneOf: sum})
}

// enrollmentAwaited is what the enrollment keeps of the Events its Wait for event Steps arrived on
// (ADR 0136), by name; empty once it ended.
func enrollmentAwaited(c Converter, r *ent.AutomationRun) []externalapi.KeptEvent {
	return c.KeptEventsToResources(automations.KeptEvents(r))
}

// awaitedProperties is a kept Event's properties, an empty object when it kept none.
func awaitedProperties(m map[string]any) externalapi.JSONObject {
	return convert.RawObject[externalapi.JSONObject](m)
}

// enrollmentHTTP is what the enrollment keeps of the responses its HTTP steps received (ADR 0161),
// by name: empty unless it was read with them, and once it ended.
func enrollmentHTTP(c Converter, r *ent.AutomationRun) []externalapi.KeptResponse {
	return c.KeptResponsesToResources(automations.KeptResponses(r))
}

// keptBody is the JSON object a kept response carried, absent when its body was dropped; a kept
// empty object is present and empty.
func keptBody(m map[string]any) externalapi.OptJSONObject {
	if m == nil {
		return externalapi.OptJSONObject{}
	}
	body := convert.RawObject[externalapi.JSONObject](m)
	if body == nil {
		body = externalapi.JSONObject{}
	}
	return externalapi.NewOptJSONObject(body)
}

// keptDropped is why a kept response's body was dropped, absent when it was kept.
func keptDropped(c Converter, d *automationstep.BodyDropped) externalapi.OptHTTPBodyDropped {
	return convert.OptVia[externalapi.OptHTTPBodyDropped](d, c.BodyDroppedToResource)
}

// enrollmentFailure is the enrollment's failure detail; absent unless it failed.
func enrollmentFailure(c Converter, r *ent.AutomationRun) externalapi.OptEnrollmentFailure {
	if r.FailureKind == nil {
		return externalapi.OptEnrollmentFailure{}
	}
	return externalapi.NewOptEnrollmentFailure(externalapi.EnrollmentFailure{
		Kind:    c.EnrollmentFailureKindToResource(*r.FailureKind),
		Status:  optInt32(r.FailureStatus),
		Excerpt: externalapi.NewOptStringFromPtr(r.FailureExcerpt),
	})
}

func dnsRecordType(sendingdomains.Record) externalapi.DNSRecordType {
	return externalapi.DNSRecordTypeTXT
}

func cnameRecordType(trackingdomains.Record) externalapi.CnameRecordType {
	return externalapi.CnameRecordTypeCNAME
}

// brandKitUpdatedAt is set only once the Brand kit has been saved.
func brandKitUpdatedAt(k brandkits.Kit) externalapi.NilTimestamp {
	if !k.Saved {
		return externalapi.NilTimestamp{Null: true}
	}
	return externalapi.NewNilTimestamp(externalapi.Timestamp(k.UpdatedAt))
}

func auditDiff(d map[string]jx.Raw) externalapi.NilJSONObject {
	return convert.NilObject[externalapi.NilJSONObject](externalapi.JSONObject(d))
}

// webhookFailure is the endpoint's failure state; it is absent while the endpoint is healthy.
func webhookFailure(c Converter, e *ent.WebhookEndpoint) externalapi.OptWebhookFailure {
	f, failing := webhookendpoints.FailureOf(e)
	if !failing {
		return externalapi.OptWebhookFailure{}
	}
	return externalapi.NewOptWebhookFailure(externalapi.WebhookFailure{
		ConsecutiveFailures: narrow.Int32(f.ConsecutiveFailures),
		Since:               externalapi.Timestamp(f.Since),
		LastFailureAt:       externalapi.Timestamp(f.LastFailureAt),
		Kind:                c.WebhookErrorKindToResource(f.Kind),
		Status:              optInt32(f.Status),
	})
}

// webhookAttemptOutcome is whether the attempt with the failure kind was delivered
// (webhookattemptoutcome.Of).
func webhookAttemptOutcome(c Converter, kind *webhookerror.Kind) externalapi.WebhookAttemptOutcome {
	return c.WebhookAttemptOutcomeToResource(webhookattemptoutcome.Of(kind))
}

// optWebhookAttemptKind is why the attempt failed; absent when it was delivered.
func optWebhookAttemptKind(c Converter, v *webhookerror.Kind) externalapi.OptWebhookErrorKind {
	return convert.OptVia[externalapi.OptWebhookErrorKind](v, c.WebhookErrorKindToResource)
}

// optWebhookDisabledReason is why the endpoint turned itself off; absent otherwise.
func optWebhookDisabledReason(c Converter, v *webhookdisabled.Reason) externalapi.OptWebhookDisabledReason {
	return convert.OptVia[externalapi.OptWebhookDisabledReason](v, c.WebhookDisabledReasonToResource)
}

// omitEmpty is unset for an empty value, so redacted optional fields are omitted.
func omitEmpty(s string) externalapi.NilString {
	return convert.NilNonZero[externalapi.NilString](s)
}

// sendingDomainVerified derives the verified flag from the verified and lost moments.
func sendingDomainVerified(d *ent.SendingDomain) bool { return sendingdomains.IsVerified(d) }

// hasRuleVersion says whether the Rule has the version.
func hasRuleVersion(v *ent.RuleVersion) bool { return v != nil }

// ruleVersionOrNull is a version of the Rule, or null when it has none.
func ruleVersionOrNull(c Converter, v *ent.RuleVersion) (externalapi.NilRuleVersion, error) {
	if v == nil {
		return externalapi.NilRuleVersion{Null: true}, nil
	}
	version, err := c.RuleVersionToResource(v)
	if err != nil {
		return externalapi.NilRuleVersion{}, err
	}
	return externalapi.NewNilRuleVersion(version), nil
}

// ruleActionDetail is what a Rule's Action says of how it ended, in English (ADR 0381).
func ruleActionDetail(r ruleaction.Result) externalapi.OptString {
	return optNonEmpty(rulewords.Detail(r, i18n.English))
}

// optNonEmpty is a text that is absent when empty.
func optNonEmpty(s string) externalapi.OptString {
	return convert.OptNonZero[externalapi.OptString](s)
}

// ruleActions maps a Rule's stored Actions into the union, each by its type. Stored text the module
// cannot decode is only ever written by the module itself.
func ruleActions(c Converter, actions []ruleaction.Action) []externalapi.RuleAction {
	return lo.Map(actions, func(a ruleaction.Action, _ int) externalapi.RuleAction {
		switch a.Type {
		case ruleaction.HTTP:
			// Masked below.
		case ruleaction.ApplyTag:
			return externalapi.RuleAction{OneOf: externalapi.NewApplyTagActionRuleActionSum(externalapi.ApplyTagAction{Type: externalapi.ApplyTagActionTypeApplyTag, Tag: a.Tag})}
		case ruleaction.RemoveTag:
			return externalapi.RuleAction{OneOf: externalapi.NewRemoveTagActionRuleActionSum(externalapi.RemoveTagAction{Type: externalapi.RemoveTagActionTypeRemoveTag, Tag: a.Tag})}
		case ruleaction.Enroll:
			return externalapi.RuleAction{OneOf: externalapi.NewEnrollActionRuleActionSum(externalapi.EnrollAction{
				Type: externalapi.EnrollActionTypeEnroll, AutomationID: convert.ID[externalapi.EntityID](a.AutomationID)})}
		case ruleaction.Notify:
			return externalapi.RuleAction{OneOf: externalapi.NewNotifyActionRuleActionSum(externalapi.NotifyAction{
				Type: externalapi.NotifyActionTypeNotify, MembershipIds: convert.IDs[externalapi.EntityID](a.MembershipIDs), Text: a.Text})}
		case ruleaction.RecordOptOut:
			return externalapi.RuleAction{OneOf: externalapi.NewRecordOptOutActionRuleActionSum(externalapi.RecordOptOutAction{
				Type: externalapi.RecordOptOutActionTypeRecordOptOut, Channel: c.ChannelStateChannelToResource(a.Channel),
				SendingSource: sourceToResource(c, a.SendingSource)})}
		case ruleaction.SetField:
			return externalapi.RuleAction{OneOf: externalapi.NewSetFieldActionRuleActionSum(externalapi.SetFieldAction{
				Type: externalapi.SetFieldActionTypeSetField, Field: a.Field, Value: setFieldValue(a.Value)})}
		}
		// Masked: the URL, header values and signing secret never leave the server.
		return externalapi.RuleAction{OneOf: externalapi.NewHTTPActionRuleActionSum(externalapi.HTTPAction{
			Type: externalapi.HTTPActionTypeHTTP, ID: a.ID, Body: a.Body, HasSecret: a.Secret != "",
			Headers: lo.Map(a.Headers, func(h httpspec.Header, _ int) externalapi.AutomationHTTPHeader {
				return externalapi.AutomationHTTPHeader{Name: h.Name}
			}),
		})}
	})
}

// setFieldValue is what a Set field writes in the arm of its kind: a oneOf is beyond goverter.
func setFieldValue(v ruleaction.Value) externalapi.SetFieldValue {
	switch v.Kind {
	case ruleaction.Literal:
		return externalapi.SetFieldValue{OneOf: externalapi.NewSetFieldLiteralSetFieldValueSum(externalapi.SetFieldLiteral{
			Kind: externalapi.SetFieldLiteralKindLiteral, Value: convert.RawOf(v.Literal)})}
	case ruleaction.Property:
		return externalapi.SetFieldValue{OneOf: externalapi.NewSetFieldPropertySetFieldValueSum(externalapi.SetFieldProperty{
			Kind: externalapi.SetFieldPropertyKindProperty, Key: v.Key,
			Subject: externalapi.RulePropertySource{OneOf: externalapi.NewTriggerSourceRulePropertySourceSum(externalapi.TriggerSource{Kind: externalapi.TriggerSourceKindTrigger})}})}
	case ruleaction.Clear:
	}
	return externalapi.SetFieldValue{OneOf: externalapi.NewSetFieldClearSetFieldValueSum(externalapi.SetFieldClear{Kind: externalapi.SetFieldClearKindClear})}
}

func nilConsentReturnVia(value string) externalapi.NilConsentReturnVia {
	via, ok := convert.ParseEnum[externalapi.ConsentReturnVia](value)
	if !ok {
		return externalapi.NilConsentReturnVia{Null: true}
	}
	return externalapi.NewNilConsentReturnVia(via)
}

func nilEmailVerifiedVia(c Converter, v *emailverifiedvia.Via) externalapi.NilEmailVerifiedVia {
	return convert.NilVia[externalapi.NilEmailVerifiedVia](v, c.EmailVerifiedViaToResource)
}

func nilOptOutVia(c Converter, v *unsubscribevia.Via) externalapi.NilOptOutVia {
	return convert.NilVia[externalapi.NilOptOutVia](v, c.OptOutViaToResource)
}

func nilEngagementTrackingProvenance(c Converter, v *engagementtracking.Provenance) externalapi.NilEngagementTrackingProvenance {
	return convert.NilVia[externalapi.NilEngagementTrackingProvenance](v, c.EngagementTrackingProvenanceToResource)
}

func optHoldReason(c Converter, v *holdreason.Reason) externalapi.OptHoldReason {
	return convert.OptVia[externalapi.OptHoldReason](v, c.HoldReasonToResource)
}

func nilHoldReason(c Converter, v *holdreason.Reason) externalapi.NilHoldReason {
	return convert.NilVia[externalapi.NilHoldReason](v, c.HoldReasonToResource)
}

// schemaObject is a JSON Schema of the agent schema as the contract's opaque object.
func schemaObject(schema json.RawMessage) externalapi.JSONObject {
	return convert.JSONObject[externalapi.JSONObject](schema)
}

// customFieldConditionTests is what a Condition may ask of a Custom field of the type: the
// Condition's table, listed so a client offers what the server takes.
func customFieldConditionTests(c Converter, t customfieldtype.Type) externalapi.CustomFieldConditionTests {
	return c.ConditionTestsToResource(condition.CustomFieldTests(t))
}

// nilSendCap is null exactly when no Send cap applies.
func nilSendCap(c Converter, v *providerlimit.SendCapStatus) externalapi.NilSendCap {
	return convert.NilVia[externalapi.NilSendCap](v, c.SendCapToResource)
}

// contactETag is the created Contact's Revision as its ETag.
func contactETag(c *ent.Contact) string { return etag.Of(c.Revision) }

// contactLocation is where the Contact is read.
func contactLocation(c *ent.Contact) string {
	return apilinks.ContactsGet(convert.ID[string](c.ID)).String()
}

// automationLocation is where the Automation is read.
func automationLocation(id int64) string {
	return apilinks.AutomationsGet(convert.ID[string](id)).String()
}

// ruleLocation is where the Rule is read.
func ruleLocation(id int64) string { return apilinks.RulesGet(convert.ID[string](id)).String() }

// contactResource is the Contact inside an answer with headers.
func contactResource(c Converter, source *ent.Contact) externalapi.ContactResource {
	return c.ContactToResource(source)
}

// createdContact is the created Contact inside an answer with headers.
func createdContact(c Converter, source contacts.Creation) externalapi.CreatedContact {
	return c.ContactCreationToResource(source)
}

// contactCreateWarnings are what of a created Contact's address is worth a look: that nobody has
// said it is the person's (ADR 0428), and its likely typo (ADR 0238), the one trait a create looks
// for. Its answer never lists none as null.
func contactCreateWarnings(source contacts.Creation) []externalapi.ContactCreateWarning {
	warnings := []externalapi.ContactCreateWarning{}
	if source.EmailNotVerified {
		warnings = append(warnings, externalapi.ContactCreateWarningEmailNotVerified)
	}
	if lo.Contains(source.Warnings, contacts.WarningEmailTypo) {
		warnings = append(warnings, externalapi.ContactCreateWarningEmailTypo)
	}
	return warnings
}

// nilSuggestedEmail is the address a likely typo meant, null when there is none (ADR 0238).
func nilSuggestedEmail(suggested string) externalapi.NilEmailAddress {
	return convert.NilNonZero[externalapi.NilEmailAddress](externalapi.EmailAddress(suggested))
}

// contactEmailVerified is whether the Contact's address is a Verified address: one confirmed in a
// Captured message is not, but for captured sends (ADR 0058).
func contactEmailVerified(source *ent.Contact) bool {
	return contacts.VerificationOf(source).CountsFor(false)
}

// topicResource is a Topic as its resource, which the wrappers of an answer carry.
func topicResource(c Converter, t *ent.Topic) externalapi.TopicResource {
	return c.TopicToResource(t)
}

// workspaceResultResource is the body of a Result's answer.
func workspaceResultResource(c Converter, r *ent.WorkspaceResult) (externalapi.WorkspaceResultResource, error) {
	return c.WorkspaceResultToResource(r)
}

// workspaceResultLocation is where the Result is read.
func workspaceResultLocation(id int64) string {
	return apilinks.WorkspaceResultsGet(convert.ID[string](id)).String()
}

// topicLocation is where the Topic is read.
func topicLocation(id int64) string { return apilinks.TopicsGet(convert.ID[string](id)).String() }

// segmentLocation is where the Segment is read.
func segmentLocation(id int64) string { return apilinks.SegmentsGet(convert.ID[string](id)).String() }

// templateLocation is where the Template is read.
func templateLocation(id int64) string { return apilinks.TemplatesGet(convert.ID[string](id)).String() }

// imageLocation is where the Image is read.
func imageLocation(id int64) string { return apilinks.ImagesGet(convert.ID[string](id)).String() }

func imageResource(c Converter, img *ent.Image) externalapi.ImageResource {
	return c.ImageToResource(img)
}

// suppressionLocation is where the Suppression is read.
func suppressionLocation(id int64) string {
	return apilinks.SuppressionsGet(convert.ID[string](id)).String()
}

// unsubscribeLocation is where the Unsubscribe is read.
func unsubscribeLocation(id int64) string {
	return apilinks.UnsubscribesGet(convert.ID[string](id)).String()
}

// confirmationLocation is where the Confirmation is read.
func confirmationLocation(id int64) string {
	return apilinks.ConfirmationsGet(convert.ID[string](id)).String()
}

// engagementTrackingLocation is where the Engagement tracking consent is read.
func engagementTrackingLocation(id int64) string {
	return apilinks.EngagementTrackingGet(convert.ID[string](id)).String()
}

// tokenLocation is where the API token is read.
func tokenLocation(t *ent.APIToken) string {
	return apilinks.TokensGet(convert.ID[string](t.ID)).String()
}

// webhookLocation is where the Webhook is read.
func webhookLocation(id externalapi.EntityID) string {
	return apilinks.WebhooksGet(string(id)).String()
}

// integrationLocation is where the Integration is read.
func integrationLocation(id externalapi.EntityID) string {
	return apilinks.IntegrationsGet(string(id)).String()
}

// sendingDomainLocation is where the Sending domain is read.
func sendingDomainLocation(id externalapi.EntityID) string {
	return apilinks.SendingDomainsGet(string(id)).String()
}

// trackingDomainLocation is where the Tracking domain is read.
func trackingDomainLocation(id externalapi.EntityID) string {
	return apilinks.TrackingDomainsGet(string(id)).String()
}

// nilSegmentRef is null for a Broadcast whose audience is not chosen.
func nilSegmentRef(c Converter, v *segments.Ref) externalapi.NilSegmentRef {
	return convert.NilVia[externalapi.NilSegmentRef](v, c.SegmentRefToResource)
}

// keepSummary hands the summary on as the answer: goverter would copy its time fields one by one.
func keepSummary(s *externalapi.BroadcastSummary) externalapi.BroadcastSummary { return *s }

func organizationWorkspaceResource(c Converter, w *ent.Workspace) externalapi.OrganizationWorkspaceResource {
	return c.OrganizationWorkspaceToResource(w)
}

func createdOrganizationWorkspace(c Converter, created organizationprovisioning.Created) externalapi.CreatedOrganizationWorkspace {
	return c.CreatedOrganizationWorkspaceToResource(created)
}

// organizationWorkspaceLocation is where the Organization reads the Workspace created.
func organizationWorkspaceLocation(created organizationprovisioning.Created) string {
	ws := created.Workspace
	return apilinks.OrganizationWorkspacesGet(convert.ID[string](*ws.OrganizationID), convert.ID[string](ws.ID)).String()
}

func createdOrganizationWorkspaceETag(created organizationprovisioning.Created) string {
	return etag.Of(created.Workspace.Revision)
}

// eraseAt is when the data of a Workspace deleted at discardedAt is erased, null while it is kept.
func eraseAt(discardedAt *time.Time) externalapi.NilTimestamp {
	if discardedAt == nil {
		return externalapi.NilTimestamp{Null: true}
	}
	return externalapi.NewNilTimestamp(externalapi.Timestamp(workspaces.EraseDate(*discardedAt)))
}

func nilMintedResponse(c Converter, m *apitokens.Minted) externalapi.NilCreateAPITokenResponse {
	return convert.NilVia[externalapi.NilCreateAPITokenResponse](m, c.MintedToResponse)
}

// revisionETag is the ETag of the Revision a contract resource carries.
func revisionETag(r externalapi.Revision) string { return etag.Of(int64(r)) }

// versionNumber is a Segment version's number (ADR 0316) as the contract carries it.
func versionNumber(v int64) externalapi.VersionNumber {
	return externalapi.VersionNumber(v)
}

// nilVersionNumber is the Segment version a use pinned (ADR 0316), null while it pins none.
func nilVersionNumber(v *int64) externalapi.NilVersionNumber {
	return convert.NilVia[externalapi.NilVersionNumber](v, versionNumber)
}

// optVersionNumber is the Segment version a review counted on (ADR 0316), absent for none.
func optVersionNumber(v *int64) externalapi.OptVersionNumber {
	return convert.OptVia[externalapi.OptVersionNumber](v, versionNumber)
}

// revision is a row's revision (ADR 0119) as the contract carries it.
func revision(v int64) externalapi.Revision {
	return externalapi.Revision(v)
}

// ownershipRecordType is the type of a Tracking domain's ownership record (ADR 0173).
func ownershipRecordType(trackingdomains.OwnershipRecord) externalapi.DNSRecordType {
	return externalapi.DNSRecordTypeTXT
}

// nilFrequencyCapMaxMessages is a Frequency cap's maximum, null where the row removes the cap.
func nilFrequencyCapMaxMessages(v *int) externalapi.NilFrequencyCapMaxMessages {
	return convert.NilVia[externalapi.NilFrequencyCapMaxMessages](v, func(n int) externalapi.FrequencyCapMaxMessages {
		return externalapi.FrequencyCapMaxMessages(narrow.Int32(n))
	})
}

// nilFrequencyCapPeriodMinutes is a Frequency cap's period, null where the row removes the cap.
func nilFrequencyCapPeriodMinutes(v *int) externalapi.NilFrequencyCapPeriodMinutes {
	return convert.NilVia[externalapi.NilFrequencyCapPeriodMinutes](v, func(n int) externalapi.FrequencyCapPeriodMinutes {
		return externalapi.FrequencyCapPeriodMinutes(narrow.Int32(n))
	})
}

func minuteOfDay(v int) externalapi.MinuteOfDay { return externalapi.MinuteOfDay(narrow.Int32(v)) }

// envelopeMailFrom is an envelope's custom MAIL FROM, null for any other envelope.
func envelopeMailFrom(c Converter, v *messaging.MailFrom) externalapi.NilSendingDomainMailFrom {
	return convert.NilVia[externalapi.NilSendingDomainMailFrom](v, c.SendingDomainMailFromToResource)
}

func controlGroupShare(v int) externalapi.ControlGroupShare {
	return externalapi.ControlGroupShare(narrow.Int32(v))
}

// nilAuditCredential is an entry's credential, null when the entry stores none.
func nilAuditCredential(c Converter, v *auditlog.Credential) externalapi.NilAuditCredential {
	return convert.NilVia[externalapi.NilAuditCredential](v, c.AuditCredentialToResource)
}

// authorUser is an author's User: absent for the Workspace's API token. A deleted User still has
// the name it had.
func authorUser(c Converter, a ent.AuthorRecord) externalapi.OptAuthorUser {
	if a.UserName == "" {
		return externalapi.OptAuthorUser{}
	}
	return externalapi.NewOptAuthorUser(c.AuthorUserToResource(a.Author))
}

// authorToken is the token an author wrote with: absent for a User in the app.
func authorToken(c Converter, a ent.AuthorRecord) externalapi.OptAuthorToken {
	if a.TokenName == "" {
		return externalapi.OptAuthorToken{}
	}
	return externalapi.NewOptAuthorToken(c.AuthorTokenToResource(a.Author))
}

// authorClient is an Agent connection's client: absent for any other kind of author.
func authorClient(c Converter, a ent.AuthorRecord) externalapi.OptAuthorClient {
	if a.ClientName == "" {
		return externalapi.OptAuthorClient{}
	}
	return externalapi.NewOptAuthorClient(c.AuthorClientToResource(a.Author))
}

// reviewRefusals are the refusals a review lists, as the problem of each would word them (ADR 0272).
func reviewRefusals(rs []broadcasts.Refusal) []externalapi.ReviewRefusal {
	return lo.Map(rs, func(r broadcasts.Refusal, _ int) externalapi.ReviewRefusal {
		return externalproblem.ReviewRefusal(r.Err)
	})
}

// optLintFinding is the lint finding behind a Content check, absent for any other warning.
func optLintFinding(c Converter, f *emailrender.Finding) externalapi.OptLintFinding {
	return convert.OptVia[externalapi.OptLintFinding](f, c.LintFindingToResource)
}

// optAuthor is an author that may be absent: the review's Segment author.
func optAuthor(c Converter, a *ent.AuthorRecord) externalapi.OptAuthor {
	return convert.OptVia[externalapi.OptAuthor](a, c.AuthorToResource)
}

// versionAuthor is who made a Segment version, null for a version nobody wrote (ADR 0316).
func versionAuthor(c Converter, v *ent.SegmentVersion) externalapi.NilAuthor {
	record, ok := v.Record()
	if !ok {
		return externalapi.NilAuthor{Null: true}
	}
	return externalapi.NewNilAuthor(c.AuthorToResource(record))
}

// segmentAuthors are the loaded authors of a Segment, earliest first.
func segmentAuthors(c Converter, rows []*ent.SegmentAuthor) []externalapi.Author {
	return c.AuthorsToResources(lo.Map(rows, func(r *ent.SegmentAuthor, _ int) ent.AuthorRecord { return r.Record() }))
}

// templateAuthors are the loaded authors of a Template, earliest first.
func templateAuthors(c Converter, rows []*ent.EmailTemplateAuthor) []externalapi.Author {
	return c.AuthorsToResources(lo.Map(rows, func(r *ent.EmailTemplateAuthor, _ int) ent.AuthorRecord { return r.Record() }))
}

func optAttentionProviderLimit(c Converter, v *needsattentionreport.ProviderLimit) externalapi.OptAttentionProviderLimit {
	return convert.OptVia[externalapi.OptAttentionProviderLimit](v, c.AttentionProviderLimitToResource)
}

func optReviewWarningConnection(c Converter, v *broadcasts.WarningConnection) externalapi.OptReviewWarningConnection {
	return convert.OptVia[externalapi.OptReviewWarningConnection](v, c.ReviewWarningConnectionToResource)
}

// optSplitTestSampleSize is a Split test's sample size, absent where a review has none.
func optSplitTestSampleSize(c Converter, v *broadcasts.SampleSize) externalapi.OptSplitTestSampleSize {
	return convert.OptVia[externalapi.OptSplitTestSampleSize](v, c.SplitTestSampleSizeToResource)
}

func optAttentionContentRefusals(c Converter, v *needsattentionreport.ContentRefusals) externalapi.OptAttentionContentRefusals {
	return convert.OptVia[externalapi.OptAttentionContentRefusals](v, c.AttentionContentRefusalsToResource)
}

// nilAttentionBounces is the hard bounces of a Broadcast held for them, absent on every other item.
func nilAttentionBounces(c Converter, v *needsattentionreport.Bounces) externalapi.NilAttentionBounces {
	return convert.NilVia[externalapi.NilAttentionBounces](v, c.AttentionBouncesToResource)
}

// nilAbuseWarning is the rate behind a deliverability warning, absent on every other item.
func nilAbuseWarning(c Converter, v *reputation.Warning) externalapi.NilAbuseWarning {
	return convert.NilVia[externalapi.NilAbuseWarning](v, c.AbuseWarningToResource)
}

// warningRate is the rate of a deliverability warning, 0–1.
func warningRate(w reputation.Warning) float64 { return w.Rate() }

func nilAttentionObject(c Converter, v *needsattentionreport.Subject) externalapi.NilAttentionObject {
	return convert.NilVia[externalapi.NilAttentionObject](v, func(s needsattentionreport.Subject) externalapi.AttentionObject {
		return attentionObject(c, s)
	})
}

// attentionObject is the object an attention item is about in the arm of its type: a oneOf is
// beyond goverter, so only the switch is written here.
func attentionObject(c Converter, s needsattentionreport.Subject) externalapi.AttentionObject {
	switch s.Type {
	case needsattentionreport.ObjectBroadcast:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionBroadcastObjectAttentionObjectSum(c.AttentionBroadcastObjectToResource(s))}
	case needsattentionreport.ObjectBroadcastSeries:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionBroadcastSeriesObjectAttentionObjectSum(c.AttentionBroadcastSeriesObjectToResource(s))}
	case needsattentionreport.ObjectSendingDomain:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionSendingDomainObjectAttentionObjectSum(c.AttentionSendingDomainObjectToResource(s))}
	case needsattentionreport.ObjectSendingDomainEnvelope:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionSendingDomainEnvelopeObjectAttentionObjectSum(c.AttentionSendingDomainEnvelopeObjectToResource(s))}
	case needsattentionreport.ObjectIntegration:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionIntegrationObjectAttentionObjectSum(c.AttentionIntegrationObjectToResource(s))}
	case needsattentionreport.ObjectConnection:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionConnectionObjectAttentionObjectSum(c.AttentionConnectionObjectToResource(s))}
	case needsattentionreport.ObjectAutomation:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionAutomationObjectAttentionObjectSum(c.AttentionAutomationObjectToResource(s))}
	case needsattentionreport.ObjectWebhookEndpoint:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionWebhookEndpointObjectAttentionObjectSum(c.AttentionWebhookEndpointObjectToResource(s))}
	case needsattentionreport.ObjectEventSource:
		return externalapi.AttentionObject{OneOf: externalapi.NewAttentionEventSourceObjectAttentionObjectSum(c.AttentionEventSourceObjectToResource(s))}
	}
	return externalapi.AttentionObject{}
}

// attentionBroadcastType is the discriminator of a Broadcast object's arm.
func attentionBroadcastType(needsattentionreport.ObjectType) externalapi.AttentionBroadcastObjectType {
	return externalapi.AttentionBroadcastObjectTypeBroadcast
}

// attentionBroadcastSeriesType is the discriminator of a Broadcast series object's arm.
func attentionBroadcastSeriesType(needsattentionreport.ObjectType) externalapi.AttentionBroadcastSeriesObjectType {
	return externalapi.AttentionBroadcastSeriesObjectTypeBroadcastSeries
}

// attentionSendingDomainType is the discriminator of a Sending domain object's arm.
func attentionSendingDomainType(needsattentionreport.ObjectType) externalapi.AttentionSendingDomainObjectType {
	return externalapi.AttentionSendingDomainObjectTypeSendingDomain
}

// attentionSendingDomainEnvelopeType is the discriminator of a Sending domain envelope object's arm.
func attentionSendingDomainEnvelopeType(needsattentionreport.ObjectType) externalapi.AttentionSendingDomainEnvelopeObjectType {
	return externalapi.AttentionSendingDomainEnvelopeObjectTypeSendingDomainEnvelope
}

// attentionIntegrationType is the discriminator of an Integration object's arm.
func attentionIntegrationType(needsattentionreport.ObjectType) externalapi.AttentionIntegrationObjectType {
	return externalapi.AttentionIntegrationObjectTypeIntegration
}

// attentionConnectionType is the discriminator of a Connection object's arm.
func attentionConnectionType(needsattentionreport.ObjectType) externalapi.AttentionConnectionObjectType {
	return externalapi.AttentionConnectionObjectTypeConnection
}

// attentionAutomationType is the discriminator of an Automation object's arm.
func attentionAutomationType(needsattentionreport.ObjectType) externalapi.AttentionAutomationObjectType {
	return externalapi.AttentionAutomationObjectTypeAutomation
}

// attentionWebhookEndpointType is the discriminator of a Webhook endpoint object's arm.
func attentionWebhookEndpointType(needsattentionreport.ObjectType) externalapi.AttentionWebhookEndpointObjectType {
	return externalapi.AttentionWebhookEndpointObjectTypeWebhookEndpoint
}

// attentionEventSourceType is the discriminator of an Event source object's arm.
func attentionEventSourceType(needsattentionreport.ObjectType) externalapi.AttentionEventSourceObjectType {
	return externalapi.AttentionEventSourceObjectTypeEventSource
}

func workspaceAddress(c Converter, ws *ent.Workspace) externalapi.NilPostalAddress {
	return convert.NilVia[externalapi.NilPostalAddress](workspaces.PostalAddress(ws), c.AddressToResource)
}

// sendingSource is a Sending source as the contract shows it: its kind, the Automation of an
// `automation` source and the Topic of a `topic` one.
func sendingSource(c Converter, kind sendingsource.Kind, automationID, topicID *int64) externalapi.SendingSource {
	return externalapi.SendingSource{Kind: c.SendingSourceKindToResource(kind), AutomationID: optEntityID(automationID), TopicID: optEntityID(topicID)}
}

// nilSendingSource is the Sending source of a message, null for one that carries none.
func nilSendingSource(c Converter, kind *sendingsource.Kind, automationID, topicID *int64) externalapi.NilSendingSource {
	if kind == nil {
		return externalapi.NilSendingSource{Null: true}
	}
	return externalapi.NewNilSendingSource(sendingSource(c, *kind, automationID, topicID))
}

// visitorNamespace is whose id a Visitor's is (visitornamespace.Of). The reader loads the Event
// source edge.
func visitorNamespace(_ Converter, v *ent.Visitor) string {
	return string(visitornamespace.Of(lo.FromPtr(v.EventSourceID), lo.FromPtr(v.Edges.EventSource).Platform))
}

// eventVisitorNamespace is whose id an Event's visitor id is, null for an Event of no visitor.
func eventVisitorNamespace(_ Converter, e *ent.Event) externalapi.NilString {
	if e.VisitorID == nil {
		return externalapi.NilString{Null: true}
	}
	return externalapi.NewNilString(string(visitornamespace.Of(lo.FromPtr(e.EventSourceID), lo.FromPtr(e.Edges.EventSource).Platform)))
}

// unsubscribeSendingSource is the Sending source an opt-out is of.
func unsubscribeSendingSource(c Converter, u *ent.Unsubscribe) externalapi.SendingSource {
	return sendingSource(c, u.SendingSource, u.AutomationID, u.TopicID)
}

// outboundMessageSendingSource is the Sending source of a message, null for one that carries none.
func outboundMessageSendingSource(c Converter, m *ent.OutboundMessage) externalapi.NilSendingSource {
	return nilSendingSource(c, m.SendingSource, outboundmessages.SourceAutomationID(m), outboundmessages.SourceTopicID(m))
}

// capturedMessageSendingSource is the Sending source of a captured message, null for one of a
// Transactional or Test send.
func capturedMessageSendingSource(c Converter, m *ent.CapturedMessage) externalapi.NilSendingSource {
	return nilSendingSource(c, m.SendingSource, m.AutomationID, m.TopicID)
}

// nilSuppressionResource is null exactly when no Suppression stands on the Destination.
func nilSuppressionResource(c Converter, v *ent.Suppression) externalapi.NilSuppressionResource {
	if v == nil {
		return externalapi.NilSuppressionResource{Null: true}
	}
	return externalapi.NewNilSuppressionResource(c.SuppressionToResource(v))
}

// nilContactResource is null exactly when a lookup found no Contact.
func nilContactResource(c Converter, v *ent.Contact) externalapi.NilContactResource {
	if v == nil {
		return externalapi.NilContactResource{Null: true}
	}
	return externalapi.NewNilContactResource(c.ContactToResource(v))
}

// nilConfirmationResource is null exactly when the Destination holds no Confirmation.
func nilConfirmationResource(c Converter, v *ent.Confirmation) externalapi.NilConfirmationResource {
	if v == nil {
		return externalapi.NilConfirmationResource{Null: true}
	}
	return externalapi.NewNilConfirmationResource(c.ConfirmationToResource(v))
}

// nilDestinationConfirmation is null exactly when the Destination holds no Confirmation.
func nilDestinationConfirmation(c Converter, v *eligibility.ConfirmationFact) externalapi.NilDestinationConfirmation {
	return convert.NilVia[externalapi.NilDestinationConfirmation](v, c.DestinationConfirmationToResource)
}

// nilDestinationSuppression is null exactly when no Suppression stands on the Destination.
func nilDestinationSuppression(c Converter, v *eligibility.SuppressionFact) externalapi.NilDestinationSuppression {
	return convert.NilVia[externalapi.NilDestinationSuppression](v, c.DestinationSuppressionToResource)
}

// nilStandingOptOut is null exactly when no opt-out stands.
func nilStandingOptOut(c Converter, v *contactconsent.OptOut) externalapi.NilStandingOptOut {
	return convert.NilVia[externalapi.NilStandingOptOut](v, c.StandingOptOutToResource)
}

// nilOptOutMessage is null exactly when the opt-out's Event names no message.
func nilOptOutMessage(c Converter, v *contactconsent.Message) externalapi.NilOptOutMessage {
	return convert.NilVia[externalapi.NilOptOutMessage](v, c.OptOutMessageToResource)
}

// sourceToResource is a Sending source as the contract shows it.
func sourceToResource(c Converter, src sendingsource.Source) externalapi.SendingSource {
	return sendingSource(c, src.Kind(), src.AutomationRef(), src.TopicRef())
}

func nilConfirmationProvenance(c Converter, v *provenance.Confirmation) externalapi.NilConfirmationProvenance {
	return convert.NilVia[externalapi.NilConfirmationProvenance](v, c.ConfirmationProvenanceToResource)
}

func nilSuppressionReason(c Converter, v *suppressionfact.Reason) externalapi.NilSuppressionReason {
	return convert.NilVia[externalapi.NilSuppressionReason](v, c.SuppressionReasonToResource)
}

// nilSourceToResource is a Sending source as the contract shows it, null where none is named.
func nilSourceToResource(c Converter, v *sendingsource.Source) externalapi.NilSendingSource {
	if v == nil {
		return externalapi.NilSendingSource{Null: true}
	}
	return externalapi.NewNilSendingSource(sourceToResource(c, *v))
}

// EntityID and EntityKey are the one place a primary key crosses the contract boundary: the
// domain holds it as an int64 and the contract writes it as the EntityId string.
func EntityID(key int64) externalapi.EntityID { return convert.ID[externalapi.EntityID](key) }

func EntityKey(id externalapi.EntityID) int64 { return convert.Key(id) }

// blank is a secret the contract never reads back: it reads blank (ADR 0206).
func blank() string { return "" }

// integrationConfig is the Integration's redacted provider config as the contract's oneOf, the arm
// of the provider it is for.
func integrationConfig(c Converter, cfg integrations.RedactedConfig) (externalapi.IntegrationConfig, error) {
	if cfg.Generic == nil {
		return externalapi.IntegrationConfig{}, errors.New("integration config names no provider")
	}
	return externalapi.IntegrationConfig{OneOf: externalapi.NewGenericConfigIntegrationConfigSum(c.GenericConfigToResource(*cfg.Generic))}, nil
}

// broadcastFigures are the figures every Channel reports of a Broadcast.
func broadcastFigures(c Converter, st broadcasts.Stats) externalapi.BroadcastFigures {
	return c.BroadcastFiguresToResource(st.Figures())
}

// optStatus is the HTTP status of a test send, absent when the receiver was never reached.
func optStatus(status int) externalapi.OptInt32 {
	return convert.OptNonZero[externalapi.OptInt32](narrow.Int32(status))
}

// optWebhookErrorKindOf is the kind of a failed test send, absent when it was delivered.
func optWebhookErrorKindOf(c Converter, kind webhookerror.Kind) externalapi.OptWebhookErrorKind {
	return convert.OptVia[externalapi.OptWebhookErrorKind](lo.EmptyableToPtr(kind), c.WebhookErrorKindToResource)
}

// optDryRunErrorKind is the kind an HTTP step's body failed with, absent when it rendered.
func optDryRunErrorKind(c Converter, kind httpcall.ErrorKind) externalapi.OptAutomationHTTPErrorKind {
	return convert.OptVia[externalapi.OptAutomationHTTPErrorKind](lo.EmptyableToPtr(kind), c.DryRunErrorKindToResource)
}

// eventResults is the answer per Event of a batch, in the order of the request.
// goverter:context ctx
//
//nolint:revive // goverter passes a context argument after the source
func eventResults(c Converter, items []batch.Item[eventrecording.Outcome], ctx context.Context) []externalapi.EventResult {
	results := make([]externalapi.EventResult, len(items))
	for i, o := range items {
		results[i] = externalapi.EventResult{Index: narrow.Int32(i), Status: externalapi.EventResultStatusAccepted, Error: externalapi.NilProblemDetails{Null: true}}
		if o.Err != nil {
			results[i].Status = externalapi.EventResultStatusFailed
			results[i].Error = externalapi.NewNilProblemDetails(externalproblem.Item(ctx, o.Err, "/events/"+strconv.Itoa(i)))
			continue
		}
		if len(o.Value.Warnings) > 0 {
			results[i].Warnings = c.EventWarnings(o.Value.Warnings)
		}
	}
	return results
}

// contactBatchResults is the answer per Contact of a batch, in the order of the request.
// goverter:context ctx
//
//nolint:revive // goverter passes a context argument after the source
func contactBatchResults(c Converter, items []batch.Item[contacts.Result], ctx context.Context) []externalapi.ContactBatchItemResult {
	results := make([]externalapi.ContactBatchItemResult, len(items))
	for i, o := range items {
		results[i].Index = narrow.Int32(i)
		results[i].Error = externalapi.NilProblemDetails{Null: true}
		results[i].SuggestedEmail = nilSuggestedEmail(o.Value.SuggestedEmail)
		switch {
		case o.Err != nil:
			results[i].Status = externalapi.ContactBatchStatusFailed
			results[i].Error = externalapi.NewNilProblemDetails(externalproblem.Item(ctx, o.Err, "/contacts/"+strconv.Itoa(i)))
		case o.Value.Created:
			results[i].Status = externalapi.ContactBatchStatusCreated
		default:
			results[i].Status = externalapi.ContactBatchStatusUpdated
		}
		if o.Err == nil {
			results[i].ContactID = externalapi.NewOptEntityID(convert.ID[externalapi.EntityID](o.Value.Contact.ID))
			results[i].Warnings = c.ContactBatchWarnings(o.Value.Warnings)
		}
	}
	return results
}

// adSpendBatchResults is the answer per row of a batch of ad spend, in the order of the request.
// goverter:context ctx
//
//nolint:revive // goverter passes a context argument after the source
func adSpendBatchResults(items []batch.Item[struct{}], ctx context.Context) []externalapi.AdSpendBatchItemResult {
	results := make([]externalapi.AdSpendBatchItemResult, len(items))
	for i, o := range items {
		results[i] = externalapi.AdSpendBatchItemResult{
			Index: narrow.Int32(i), Status: externalapi.AdSpendBatchStatusSaved, Error: externalapi.NilProblemDetails{Null: true},
		}
		if o.Err != nil {
			results[i].Status = externalapi.AdSpendBatchStatusFailed
			results[i].Error = externalapi.NewNilProblemDetails(externalproblem.Item(ctx, o.Err, "/rows/"+strconv.Itoa(i)))
		}
	}
	return results
}

// lintErrors is the one finding a message that cannot render carries, none for one that renders.
func lintErrors(c Converter, report emailrender.Report) []externalapi.LintFinding {
	return c.LintFindingsToResource(report.Errors(i18n.English))
}

// optComparisonDirection is the direction of a significant comparison, absent with none.
func optComparisonDirection(c Converter, d statistics.Direction) externalapi.OptComparisonDirection {
	return convert.OptVia[externalapi.OptComparisonDirection](lo.EmptyableToPtr(d), c.ComparisonDirectionToResource)
}

func automationPublicName(name *string) externalapi.NilName {
	return externalapi.NewNilNameFromPtr((*externalapi.Name)(name))
}

func enrollmentTimeline(c Converter, r *ent.AutomationRun) []externalapi.EnrollmentTimelineStep {
	return c.TimelineStepsToResources(automations.Timeline(r))
}

func timelineBranchOutcomes(c Converter, m map[string]conditiontree.Truth) externalapi.OptEnrollmentTimelineStepBranchOutcomes {
	return convert.OptMapVia[externalapi.OptEnrollmentTimelineStepBranchOutcomes, externalapi.EnrollmentTimelineStepBranchOutcomes](m, c.ConditionTruthToResource)
}

func previewBranchOutcomes(c Converter, m map[string]conditiontree.Truth) externalapi.OptPathPreviewStepBranchOutcomes {
	return convert.OptMapVia[externalapi.OptPathPreviewStepBranchOutcomes, externalapi.PathPreviewStepBranchOutcomes](m, c.ConditionTruthToResource)
}

// previewRenderError is why a previewed message cannot be rendered, in English (ADR 0381).
func previewRenderError(in outboundmessages.PreviewSend) externalapi.OptString {
	if in.RenderError == nil {
		return externalapi.OptString{}
	}
	return externalapi.NewOptString(in.RenderError.In(i18n.English))
}

func previewSend(c Converter, in *outboundmessages.PreviewSend) externalapi.OptPathPreviewSend {
	return convert.OptVia[externalapi.OptPathPreviewSend](in, c.PreviewSendToResource)
}

func previewWhatsApp(c Converter, in *outboundmessages.PreviewWhatsAppMessage) externalapi.OptPathPreviewWhatsApp {
	return convert.OptVia[externalapi.OptPathPreviewWhatsApp](in, c.PreviewWhatsAppToResource)
}

// optCheckIssue is the issue a check found, absent for none.
func optCheckIssue(c Converter, issue connections.CheckIssue) externalapi.OptConnectionCheckIssue {
	return convert.OptVia[externalapi.OptConnectionCheckIssue](lo.EmptyableToPtr(issue), c.ConnectionCheckIssueToResource)
}

// optForeignTables is absent for a feature that is no Warehouse feed, and for a feed with a place of its own.
func optForeignTables(c Converter, tables []warehousefeedstate.Table) []externalapi.WarehouseFeedTableName {
	if len(tables) == 0 {
		return nil
	}
	return lo.Map(tables, func(table warehousefeedstate.Table, _ int) externalapi.WarehouseFeedTableName {
		return c.WarehouseFeedTableNameToResource(table)
	})
}

// optMissingRights is absent for a feature whose account lacks no right that is known by name.
func optMissingRights(rights []string) []string {
	if len(rights) == 0 {
		return nil
	}
	return rights
}

// optHookState is the state of a feature's delivery callbacks, absent for a feature without them.
func optHookState(c Converter, state connections.HookState) externalapi.OptConnectionHookState {
	return convert.OptVia[externalapi.OptConnectionHookState](lo.EmptyableToPtr(state), c.ConnectionHookStateToResource)
}

// optStepSkipReason is absent for a Step that was not skipped, and for a stored reason the closed
// list does not name.
func optStepSkipReason(c Converter, v *automationstep.SkipReason) externalapi.OptStepSkipReason {
	return convert.OptVia[externalapi.OptStepSkipReason](automationstep.ListedSkipReason(v), c.StepSkipReasonToResource)
}

func optWentOn(c Converter, v *automationstep.WentOn) externalapi.OptWaitUntilWentOn {
	return convert.OptVia[externalapi.OptWaitUntilWentOn](v, c.WaitUntilWentOnToResource)
}

func optEntryVerdict(c Converter, v *automations.EntryVerdict) externalapi.OptEntryVerdict {
	return convert.OptVia[externalapi.OptEntryVerdict](v, c.EntryVerdictToResource)
}

func optStepOutcome(c Converter, v *automationstep.Outcome) externalapi.OptStepOutcome {
	return convert.OptVia[externalapi.OptStepOutcome](v, c.StepOutcomeToResource)
}

func optStepMessageState(c Converter, v *deliverystate.State) externalapi.OptStepMessageState {
	return convert.OptVia[externalapi.OptStepMessageState](v, c.StepMessageStateToResource)
}

func optHTTPFailure(c Converter, v *runstate.FailureKind) externalapi.OptEnrollmentFailureKind {
	return convert.OptVia[externalapi.OptEnrollmentFailureKind](v, c.EnrollmentFailureKindToResource)
}

func optProviderUnsupported(c Converter, v *providercatalog.Unsupported) externalapi.OptProviderUnsupported {
	return convert.OptVia[externalapi.OptProviderUnsupported](v, c.ProviderUnsupportedToResource)
}

func optProviderMaturity(c Converter, v *providercatalog.Maturity) externalapi.OptProviderMaturity {
	return convert.OptVia[externalapi.OptProviderMaturity](v, c.ProviderMaturityToResource)
}

func optSkippedReason(c Converter, v *skipreason.Reason) externalapi.OptSkippedReason {
	return convert.OptVia[externalapi.OptSkippedReason](v, c.SkippedReasonToResource)
}

func connectionAccountBalance(balance *connections.AccountBalance) externalapi.OptConnectionAccountBalance {
	if balance == nil {
		return externalapi.OptConnectionAccountBalance{}
	}
	return externalapi.NewOptConnectionAccountBalance(externalapi.ConnectionAccountBalance{
		Amount: balance.Amount, Currency: balance.Currency,
	})
}

func businessEventDeliveryKind(event *ent.BusinessEventDelivery) string {
	return businesseventdeliveries.DeliveryKind(event)
}

func connectionLocation(id externalapi.EntityID) string {
	return apilinks.ConnectionsGet(string(id)).String()
}

// providerIDOut is an adapter id as the contract carries it, a plain string.
func providerIDOut(v providers.ID) string { return string(v) }

// nilUseChannel is the Channel of a Broadcast use, null for an Automation and an On-site form.
func nilUseChannel(c Converter, v *channels.Channel) externalapi.NilBroadcastChannel {
	return convert.NilVia[externalapi.NilBroadcastChannel](v, c.BroadcastChannelToResource)
}

func genericConfigKind(integrations.RedactedGeneric) externalapi.GenericConfigKind {
	return externalapi.GenericConfigKindGeneric
}

// optCallbackSetup is the Callback setup of an SMS sender, absent on a sender of another Channel.
func optCallbackSetup(c Converter, v messaging.CallbackSetup) externalapi.OptCallbackSetup {
	return convert.OptVia[externalapi.OptCallbackSetup](lo.EmptyableToPtr(v), c.CallbackSetupToResource)
}

func streamImportState(phase importstream.Phase) externalapi.StreamImportState {
	switch phase {
	case importstream.InProgress:
		return externalapi.StreamImportStateRunning
	case importstream.Paused:
		return externalapi.StreamImportStatePaused
	case importstream.Complete:
		return externalapi.StreamImportStateComplete
	case importstream.Failed:
		return externalapi.StreamImportStateFailed
	case importstream.Idle:
	}
	return externalapi.StreamImportStateIdle
}

// messageFailure is why a message failed, in English where the app words it (ADR 0381).
func messageFailure(stored *string) externalapi.NilString {
	return externalapi.NewNilStringFromPtr(failureWords(stored))
}

// stepFailure is messageFailure of an Enrollment's step.
func stepFailure(stored *string) externalapi.OptString {
	return externalapi.NewOptStringFromPtr(failureWords(stored))
}

func failureWords(stored *string) *string {
	if stored == nil {
		return nil
	}
	return new(messagefailure.Words(*stored).In(i18n.English))
}

// nilWhatsAppHeader is null exactly when the template has no header.
func nilWhatsAppHeader(c Converter, v *messaging.WhatsAppTemplateHeader) externalapi.NilWhatsAppTemplateHeader {
	if v == nil {
		return externalapi.NilWhatsAppTemplateHeader{Null: true}
	}
	return externalapi.NewNilWhatsAppTemplateHeader(c.WhatsAppHeaderToResource(*v))
}

// nilWhatsAppMediaKind is null for a text header.
func nilWhatsAppMediaKind(c Converter, v *messaging.WhatsAppMediaKind) externalapi.NilWhatsAppMediaKind {
	if v == nil {
		return externalapi.NilWhatsAppMediaKind{Null: true}
	}
	return externalapi.NewNilWhatsAppMediaKind(c.WhatsAppMediaKindToResource(*v))
}

// optAccountCallback is the Callback setup of the account's own address, absent where its Provider
// has none.
func optAccountCallback(c Converter, v *integrations.AccountCallback) externalapi.OptAccountCallback {
	return convert.OptVia[externalapi.OptAccountCallback](v, c.AccountCallbackToResource)
}

// resultCounting is how far a Result is counted over the past, null once it is whole.
func resultCounting(r *ent.WorkspaceResult) externalapi.NilFloat32 {
	return externalapi.NewNilFloat32FromPtr(workspaceresults.Counting(r))
}

// nilPersonOrganizationRole is a person's role in the Organization, null for who has none.
func nilPersonOrganizationRole(role *orgrole.Role) externalapi.NilOrganizationPersonOrganizationRole {
	if role == nil {
		return externalapi.NilOrganizationPersonOrganizationRole{Null: true}
	}
	return externalapi.NewNilOrganizationPersonOrganizationRole(externalapi.OrganizationPersonOrganizationRole(*role))
}

// invitedAddress is the address a new Invitation goes to.
func invitedAddress(email *emailaddress.Address) externalapi.EmailAddress {
	return externalapi.EmailAddress(lo.FromPtr(email))
}

// winnerVariantID is the id of the Winner of a Split test (ADR 0152), null before one is picked.
func winnerVariantID(b *ent.Broadcast) externalapi.NilEntityID {
	var out externalapi.NilEntityID
	if winner := broadcasts.WinnerOf(b.Edges.Variants); winner != nil {
		out.SetTo(convert.ID[externalapi.EntityID](winner.ID))
	} else {
		out.SetToNull()
	}
	return out
}

// nilWinnerVerdict is how the Winner of a Split test was picked, null before one is.
func nilWinnerVerdict(c Converter, v *winnerverdict.Verdict) externalapi.NilWinnerVerdict {
	return convert.NilVia[externalapi.NilWinnerVerdict](v, c.WinnerVerdictToResource)
}

func nilWinnerMetric(c Converter, v *winnermetric.Metric) externalapi.NilWinnerMetric {
	return convert.NilVia[externalapi.NilWinnerMetric](v, c.WinnerMetricToResource)
}

func customFieldValues(fields exactjson.Object) externalapi.NilJSONObject { return jsonObject(fields) }

// nilText renders a text that is empty when there is none: null then.
func nilText(v string) externalapi.NilString {
	return externalapi.NewNilStringFromPtr(lo.EmptyableToPtr(v))
}

// firstSource is the Contact's first Source, null when it is unknown. The Contact is read with its
// Sources loaded (`WithSources`).
func firstSource(c Converter, v *ent.Contact) externalapi.NilContactSource {
	return nilSource(c, contactsources.First(v))
}

// lastSource is firstSource for the last one.
func lastSource(c Converter, v *ent.Contact) externalapi.NilContactSource {
	return nilSource(c, contactsources.Last(v))
}

func nilSource(c Converter, v *ent.ContactSource) externalapi.NilContactSource {
	return convert.NilVia[externalapi.NilContactSource](v, func(source ent.ContactSource) externalapi.ContactSource { return c.ContactSourceToResource(&source) })
}
