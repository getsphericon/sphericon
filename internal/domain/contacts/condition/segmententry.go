package condition

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// CheckSegmentEntry applies the Start policy to a stored Segment Condition. The ordinary
// compiler still validates and evaluates the entire Condition using its Count policy.
func CheckSegmentEntry(cond conditiontree.Segment) error {
	return checkSegmentEntryGroup(cond.Group, "")
}

func checkSegmentEntryGroup(g conditiontree.Group, prefix string) error {
	for i, raw := range g.Entries {
		path := fieldpath.Index(fieldname.Entries, i)
		if prefix != "" {
			path = prefix + "." + path
		}
		var leaf entry
		if err := json.Unmarshal(raw, &leaf); err != nil {
			return eventFieldError(path, err.Error())
		}
		switch leaf.Kind {
		case conditiontree.KindGroup:
			var group conditiontree.Group
			if err := json.Unmarshal(raw, &group); err != nil {
				return eventFieldError(path, err.Error())
			}
			if err := checkSegmentEntryGroup(group, path); err != nil {
				return err
			}
		case conditiontree.KindEvent:
			if err := checkSegmentEntryEvent(leaf, path); err != nil {
				return err
			}
		case conditiontree.KindAttribute, conditiontree.KindTag, conditiontree.KindChannelState, conditiontree.KindEngagementTracking:
		default:
			return eventFieldError(path, fmt.Sprintf("the %q condition is unavailable for Segment entry", leaf.Kind))
		}
	}
	return nil
}

func checkSegmentEntryEvent(leaf entry, path string) error {
	selection := leaf.Selection
	capability, system := systemevent.ForAction(selection.Action)
	if selection.Kind == "instanceActivity" || (system && !capability.Allows(systemevent.UseStart, selection.Channels)) {
		return eventFieldError(path+"."+fieldname.Selection, fmt.Sprintf("action %q does not permit Start on the selected Channels", selection.Action))
	}
	if leaf.Filter == nil {
		return nil
	}
	named := NamedDefinitions(selection.Action, *leaf.Filter)
	if len(named.CustomFields) != 0 || len(named.Forms) != 0 || len(FilterSenders(*leaf.Filter)) != 0 {
		return eventFieldError(path+"."+fieldname.Filter, "Segment entry does not support Event filters that name Custom fields, forms or senders")
	}
	return nil
}
