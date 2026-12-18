package condition

import (
	"encoding/json"
	"fmt"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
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

// SegmentEntryObservation is the data the observer can attribute to a writer or a clock crossing.
type SegmentEntryObservation struct {
	Tags   []string
	Window *InactivityWindow
}

// InactivityWindow is a positive all-time count and a zero recent count of the same Customer Event.
type InactivityWindow struct {
	Action string
	Days   int
}

// ObserveSegmentEntry accepts Tag Conditions and the reviewed inactivity Condition. Arbitrary
// combinations of time and mutation predicates require a way to prove which fact changed the verdict.
func ObserveSegmentEntry(cond conditiontree.Segment) (SegmentEntryObservation, error) {
	window, err := inactivityWindow(cond.Group)
	if err != nil || window != nil {
		return SegmentEntryObservation{Window: window}, err
	}
	tags, err := segmentEntryTags(cond.Group, "")
	return SegmentEntryObservation{Tags: tags}, err
}

func inactivityWindow(g conditiontree.Group) (*InactivityWindow, error) {
	if g.Not || g.Combinator != conditiontree.And || len(g.Entries) != 2 {
		return nil, nil
	}
	var prior, recent entry
	if err := json.Unmarshal(g.Entries[0], &prior); err != nil {
		return nil, eventFieldError(fieldpath.Index(fieldname.Entries, 0), err.Error())
	}
	if err := json.Unmarshal(g.Entries[1], &recent); err != nil {
		return nil, eventFieldError(fieldpath.Index(fieldname.Entries, 1), err.Error())
	}
	if prior.WithinDays != nil {
		prior, recent = recent, prior
	}
	if prior.Kind != conditiontree.KindEvent || recent.Kind != conditiontree.KindEvent ||
		prior.Selection.Kind != "customer" || recent.Selection.Kind != "customer" ||
		prior.Selection.Action != recent.Selection.Action || prior.Filter != nil || recent.Filter != nil ||
		prior.WithinDays != nil || recent.WithinDays == nil ||
		prior.Operator != string(conditiontree.AtLeast) || prior.Times == nil || *prior.Times != 1 ||
		recent.Operator != string(conditiontree.AtMost) || recent.Times == nil || *recent.Times != 0 {
		return nil, nil
	}
	return &InactivityWindow{Action: prior.Selection.Action, Days: *recent.WithinDays}, nil
}

func segmentEntryTags(g conditiontree.Group, prefix string) ([]string, error) {
	var tags []string
	for i, raw := range g.Entries {
		path := fieldpath.Index(fieldname.Entries, i)
		if prefix != "" {
			path = prefix + "." + path
		}
		var leaf entry
		if err := json.Unmarshal(raw, &leaf); err != nil {
			return nil, eventFieldError(path, err.Error())
		}
		switch leaf.Kind {
		case conditiontree.KindGroup:
			var nested conditiontree.Group
			if err := json.Unmarshal(raw, &nested); err != nil {
				return nil, eventFieldError(path, err.Error())
			}
			deps, err := segmentEntryTags(nested, path)
			if err != nil {
				return nil, err
			}
			tags = append(tags, deps...)
		case conditiontree.KindTag:
			tags = append(tags, tagname.Key(leaf.Name))
		default:
			return nil, eventFieldError(path, fmt.Sprintf("the %q condition is unavailable for Segment entry observation", leaf.Kind))
		}
	}
	return tags, nil
}
