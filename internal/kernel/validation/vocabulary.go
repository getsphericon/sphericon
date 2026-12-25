package validation

import (
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// selectionReasons words why a Selection is no legal choice.
var selectionReasons = map[eventmatcher.Reason]i18n.ID{
	eventmatcher.EventEmpty:                 i18n.ReasonsSelectionEmpty,
	eventmatcher.SystemUnknown:              i18n.ReasonsSelectionSystemUnknown,
	eventmatcher.DeliveryNeedsSMS:           i18n.ReasonsSelectionDeliverySms,
	eventmatcher.ChannelsNotAllAllow:        i18n.ReasonsSelectionChannelsNotAll,
	eventmatcher.UseNotPermitted:            i18n.ReasonsSelectionUse,
	eventmatcher.InstanceUnknown:            i18n.ReasonsSelectionInstanceUnknown,
	eventmatcher.InstanceTakesNoChannels:    i18n.ReasonsSelectionInstanceNoChannels,
	eventmatcher.ChooseAction:               i18n.ReasonsSelectionChoose,
	eventmatcher.OperationalUnknown:         i18n.ReasonsSelectionOperationalUnknown,
	eventmatcher.OperationalTakesNoChannels: i18n.ReasonsSelectionOperationalNoChannels,
	eventmatcher.NameReserved:               i18n.ReasonsSelectionReserved,
	eventmatcher.CustomerTakesNoChannels:    i18n.ReasonsSelectionCustomerNoChannels,
}

// SelectionReason is the words of why a Selection was refused.
func SelectionReason(wrong *eventmatcher.RefusalError) i18n.Text {
	return i18n.Msg(selectionReasons[wrong.Reason], nil)
}

// OptOutProblem is ruleaction.OptOutMember.Problem worded: the field and why, and "" and nil for an
// opt-out an Unsubscribe can be recorded for.
func OptOutProblem(m ruleaction.OptOutMember) (field string, why i18n.Text) {
	field, problem := m.Problem()
	args := map[string]any{"Channel": string(m.Channel)}
	switch problem {
	case ruleaction.OptOutRecordable:
		return "", nil
	case ruleaction.OptOutUnknownChannel:
		return field, i18n.Msg(i18n.ReasonsOptOutUnknownChannel, args)
	case ruleaction.OptOutNeedsSource:
		return field, i18n.Msg(i18n.ReasonsOptOutNeedsSource, nil)
	case ruleaction.OptOutForEverythingOnly:
		return field, i18n.Msg(i18n.ReasonsOptOutEverythingOnly, args)
	}
	return field, i18n.Raw("")
}
