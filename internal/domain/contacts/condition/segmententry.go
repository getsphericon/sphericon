package condition

import (
	"encoding/json"
	"fmt"
	"reflect"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/internal/vocabulary/tagname"
)

func checkSegmentEntryEvent(leaf entry, path string) error {
	selection := leaf.Selection
	capability, system := systemevent.ForAction(selection.Action)
	if selection.Kind == eventmatcher.SelectionInstanceActivity || (system && !capability.Allows(systemevent.UseStart, selection.Channels)) {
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

// SegmentEntryObservation is the entry rule of a Segment trigger, decided once from its Condition:
// either a set of Tag Conditions (Tags) or an inactivity window (Window). Exactly one is set.
// Arbitrary combinations of time and mutation predicates need a way to prove which fact changed the
// verdict, so a Condition of any other shape has no entry rule.
type SegmentEntryObservation struct {
	Tags   []string
	Window *InactivityWindow
}

// InactivityWindow is a positive all-time count and a zero recent count of the same Customer Event.
type InactivityWindow struct {
	Action string
	Days   int
}

// entries are the two Event Conditions the window is stored as: the prior one (at least once, ever)
// and the recent one (at most zero times within Days).
func (w InactivityWindow) entries() (prior, recent entry) {
	selection := eventCountSelection{Kind: eventmatcher.SelectionCustomer, Action: w.Action}
	times, zero, days := 1, 0, w.Days
	prior = entry{Kind: conditiontree.KindEvent, Selection: selection, Operator: string(conditiontree.AtLeast), Times: &times}
	recent = entry{Kind: conditiontree.KindEvent, Selection: selection, Operator: string(conditiontree.AtMost), Times: &zero, WithinDays: &days}
	return prior, recent
}

// ObserveSegmentEntry is the one decision of a Segment trigger's entry rule, made at save and at
// publish alike: it returns the rule of a supported Condition, and a field error naming the
// offending leaf otherwise. The ordinary compiler still validates and evaluates the entire
// Condition using its Count policy.
func ObserveSegmentEntry(cond conditiontree.Segment) (SegmentEntryObservation, error) {
	window, err := inactivityWindow(cond.Group)
	if err != nil || window != nil {
		return SegmentEntryObservation{Window: window}, err
	}
	tags, err := segmentEntryTags(cond.Group, "")
	return SegmentEntryObservation{Tags: tags}, err
}

// inactivityWindow reads the window out of a two-entry And group: the Condition whose recent entry
// names the window, compared with the window's own entries in either order.
func inactivityWindow(g conditiontree.Group) (*InactivityWindow, error) {
	if g.Not || g.Combinator != conditiontree.And || len(g.Entries) != 2 {
		return nil, nil
	}
	var got [2]entry
	for i, raw := range g.Entries {
		if err := json.Unmarshal(raw, &got[i]); err != nil {
			return nil, eventFieldError(fieldpath.Index(fieldname.Entries, i), err.Error())
		}
	}
	for i := range got {
		recent := got[i]
		if recent.WithinDays == nil || recent.Selection.Kind != eventmatcher.SelectionCustomer {
			continue
		}
		window := InactivityWindow{Action: recent.Selection.Action, Days: *recent.WithinDays}
		prior, wantRecent := window.entries()
		if !reflect.DeepEqual(recent, wantRecent) || !reflect.DeepEqual(got[1-i], prior) {
			continue
		}
		priorPath := fieldpath.Index(fieldname.Entries, 1-i)
		if err := checkSegmentEntryEvent(got[1-i], priorPath); err != nil {
			return nil, err
		}
		if err := checkSegmentEntryEvent(recent, fieldpath.Index(fieldname.Entries, i)); err != nil {
			return nil, err
		}
		return &window, nil
	}
	return nil, nil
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
			if leaf.Kind == conditiontree.KindEvent {
				// An Event outside the inactivity window is unsupported, but name first the
				// Start refusal that an author could not fix by rewriting the leaf.
				if err := checkSegmentEntryEvent(leaf, path); err != nil {
					return nil, err
				}
			}
			return nil, eventFieldError(path, fmt.Sprintf("the %q condition is unavailable for Segment entry", leaf.Kind))
		}
	}
	return tags, nil
}
