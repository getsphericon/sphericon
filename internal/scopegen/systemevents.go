package scopegen

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

var SystemEventCatalogue = Table{
	Spec: coreSpec, Out: "internal/vocabulary/systemevent/catalogue_gen.go", Package: systemEventPackage,
	Imports: []string{`"github.com/getsphericon/sphericon/internal/vocabulary/channels"`},
	Var:     "catalogue", Type: "map[string]Capability", Rows: systemEventRows,
}

type eventSchema struct {
	Type          string                 `json:"type"`
	Ref           string                 `json:"$ref"`
	Enum          []string               `json:"enum"`
	AnyOf         []eventSchema          `json:"anyOf"`
	OneOf         []eventSchema          `json:"oneOf"`
	Properties    map[string]eventSchema `json:"properties"`
	Policy        *eventPolicy           `json:"x-system-event"`
	Discriminator struct {
		Mapping map[string]string `json:"mapping"`
	} `json:"discriminator"`
}

type eventPolicy struct {
	Group               string                `json:"group"`
	Identity            string                `json:"identity"`
	Erasure             string                `json:"erasure"`
	FilterKeys          []string              `json:"filterKeys"`
	AnonymousProperties []string              `json:"anonymousProperties"`
	Uses                map[string]bool       `json:"uses"`
	FilterChannels      []eventFilterChannels `json:"filterChannels"`
	ChannelUses         []eventChannelUse     `json:"channelUses"`
}

type eventFilterChannels struct {
	Key      string   `json:"key"`
	Channels []string `json:"channels"`
}

type eventChannelUse struct {
	Channel string          `json:"channel"`
	Uses    map[string]bool `json:"uses"`
}

var eventUses = []string{"history", "count", "rule", "start", "exit", "goal", "wait", "webhook"}

func systemEventRows(doc Document) ([]string, error) {
	rows, err := eventCapabilities(doc.Raw)
	if err != nil {
		return nil, err
	}
	return slices.Collect(maps.Values(rows)), nil
}

// CheckSystemEventProjections checks only the decisions that reach the core. A surface
// may publish fewer actions and define its own payload for each one it publishes.
func CheckSystemEventProjections() error {
	core, err := readCapabilities(coreSpec)
	if err != nil {
		return err
	}
	for _, spec := range []string{siteSpec, externalSpec} {
		surface, err := readCapabilities(spec)
		if err != nil {
			return err
		}
		for action, capability := range surface {
			if core[action] != capability {
				return fmt.Errorf("%s: %s declares a capability outside the System event catalogue", spec, action)
			}
		}
	}
	return nil
}

func readCapabilities(spec string) (map[string]string, error) {
	input, err := os.ReadFile(spec)
	if err != nil {
		return nil, err
	}
	capabilities, err := eventCapabilities(input)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", spec, err)
	}
	return capabilities, nil
}

func eventCapabilities(raw []byte) (map[string]string, error) {
	var input struct {
		Components struct {
			Schemas eventSchemas `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return nil, err
	}
	schemas := input.Components.Schemas
	union := schemas["SystemHistoryEvent"]
	variants := union.Discriminator.Mapping
	actions := schemas["SystemEventAction"].Enum
	if err := validateEventVariants(schemas, actions, variants, union.OneOf); err != nil {
		return nil, err
	}
	var countActions, ruleActions []string
	selectionEnums := map[string]string{
		"start": "AutomationStartAction",
		"exit":  "AutomationExitAction",
		"goal":  "AutomationGoalAction",
		"wait":  "AutomationWaitAction",
	}
	selectionActions := make(map[string][]string, len(selectionEnums))
	rows := make(map[string]string, len(actions))
	for _, action := range actions {
		variant := schemas.resolve(variants[action])
		if rows[action] != "" || !slices.Equal(variant.Properties["action"].Enum, []string{action}) || variant.Policy == nil {
			return nil, fmt.Errorf("%s: missing or duplicate System event declaration", action)
		}
		row, canCount, canRule, err := schemas.renderEvent(action, &variant)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", action, err)
		}
		rows[action] = row
		if canCount {
			countActions = append(countActions, action)
		}
		if canRule {
			ruleActions = append(ruleActions, action)
		}
		for use := range selectionEnums {
			allowed := variant.Policy.Uses[use]
			for _, channel := range variant.Policy.ChannelUses {
				allowed = allowed || channel.Uses[use]
			}
			if allowed {
				selectionActions[use] = append(selectionActions[use], action)
			}
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(countActions)), slices.Sorted(slices.Values(schemas["CountSystemEventAction"].Enum))) {
		return nil, errors.New("CountSystemEventAction must enumerate exactly the actions permitting Count")
	}
	for _, use := range slices.Sorted(maps.Keys(selectionEnums)) {
		name := selectionEnums[use]
		if !slices.Equal(slices.Sorted(slices.Values(schemas[name].Enum)), slices.Sorted(slices.Values(selectionActions[use]))) {
			return nil, fmt.Errorf("%s must enumerate exactly the actions permitting %s", name, use)
		}
	}
	if !slices.Equal(slices.Sorted(slices.Values(ruleActions)), slices.Sorted(slices.Values(schemas["RuleTriggerAction"].Enum))) {
		return nil, errors.New("RuleTriggerAction must enumerate exactly the actions permitting Rules")
	}
	return rows, nil
}

type eventSchemas map[string]eventSchema

func (s eventSchemas) resolve(ref string) eventSchema {
	return s[strings.TrimPrefix(ref, "#/components/schemas/")]
}

func (s eventSchemas) renderEvent(action string, variant *eventSchema) (row string, canCount, canRule bool, err error) {
	facets := variant.Properties["properties"]
	var keys map[string]eventSchema
	candidates := append(slices.Clone(facets.AnyOf), facets)
	for i := range candidates {
		if ref := candidates[i].Ref; ref != "" {
			keys = s.resolve(ref).Properties
		}
	}
	policy := variant.Policy
	if err := validateEventPolicy(policy, keys); err != nil {
		return "", false, false, err
	}
	channel := variant.Properties["channel"]
	channels := s.channels(&channel)
	uses, err := channelPolicies(policy, channels)
	if err != nil {
		return "", false, false, err
	}
	filterChannels, err := renderFilterChannels(policy, channels)
	if err != nil {
		return "", false, false, err
	}
	kinds := s.renderFilterKinds(policy.FilterKeys, keys)
	var renderedChannels []string
	for _, channel := range channels {
		renderedChannels = append(renderedChannels, fmt.Sprintf("%q: %s", channel, renderEventUses(uses[channel])))
	}
	canCount = policy.Uses["count"]
	canRule = policy.Uses["rule"]
	for _, use := range uses {
		canCount = canCount || use["count"]
		canRule = canRule || use["rule"]
	}
	return fmt.Sprintf("%s: {Group: %q, Identity: %q, Erasure: %q, FilterKinds: map[string]string{%s}, FilterChannels: %s, AnonymousProperties: %#v, Uses: %s, ChannelUses: map[channels.Channel]map[Use]bool{%s}}",
		valueName(action), policy.Group, policy.Identity, policy.Erasure, strings.Join(kinds, ", "), filterChannels, policy.AnonymousProperties, renderEventUses(policy.Uses), strings.Join(renderedChannels, ", ")), canCount, canRule, nil
}

func (s eventSchemas) channels(channel *eventSchema) []string {
	var channels []string
	candidates := append(slices.Clone(channel.AnyOf), *channel)
	for i := range candidates {
		candidate := &candidates[i]
		if candidate.Ref != "" {
			resolved := s.resolve(candidate.Ref)
			candidate = &resolved
		}
		channels = append(channels, candidate.Enum...)
	}
	slices.Sort(channels)
	return channels
}

func channelPolicies(policy *eventPolicy, channels []string) (map[string]map[string]bool, error) {
	uses := make(map[string]map[string]bool)
	for _, row := range policy.ChannelUses {
		if uses[row.Channel] != nil || !completeUses(row.Uses) {
			return nil, fmt.Errorf("duplicate or incomplete use decisions for Channel %q", row.Channel)
		}
		uses[row.Channel] = row.Uses
	}
	if !slices.Equal(channels, slices.Sorted(maps.Keys(uses))) {
		return nil, errors.New("every applicable Channel needs explicit use decisions")
	}
	if (len(channels) == 0 && !completeUses(policy.Uses)) || (len(channels) > 0 && policy.Uses != nil) {
		return nil, errors.New("declare all event uses at the applicable Channel level")
	}
	return uses, nil
}

func (s eventSchemas) renderFilterKinds(filterKeys []string, keys map[string]eventSchema) []string {
	kinds := make([]string, 0, len(filterKeys))
	for _, key := range filterKeys {
		kinds = append(kinds, fmt.Sprintf("%q: %q", key, s.filterKind(keys[key])))
	}
	return kinds
}

// filterKind preserves the alternatives of a declared property union instead of
// making its closed set of possible types an arbitrary JSON value.
func (s eventSchemas) filterKind(field eventSchema) string {
	if field.Ref != "" {
		field = s.resolve(field.Ref)
	}
	if field.Type != "" {
		return field.Type
	}
	alternatives := append(slices.Clone(field.AnyOf), field.OneOf...)
	if len(alternatives) == 0 {
		return "json"
	}
	kinds := make([]string, 0, len(alternatives))
	for i := range alternatives {
		kinds = append(kinds, s.filterKind(alternatives[i]))
	}
	slices.Sort(kinds)
	return strings.Join(slices.Compact(kinds), "|")
}

func renderFilterChannels(policy *eventPolicy, applicable []string) (string, error) {
	if len(policy.FilterChannels) == 0 {
		return "nil", nil
	}
	var fields []string
	seen := make(map[string]bool)
	for _, row := range policy.FilterChannels {
		if seen[row.Key] || !slices.Contains(policy.FilterKeys, row.Key) ||
			len(row.Channels) == 0 || len(row.Channels) != len(slices.Compact(slices.Sorted(slices.Values(row.Channels)))) {
			return "", fmt.Errorf("invalid Channel restrictions for filter property %q", row.Key)
		}
		for _, channel := range row.Channels {
			if !slices.Contains(applicable, channel) {
				return "", fmt.Errorf("filter property %q has inapplicable Channel %q", row.Key, channel)
			}
		}
		seen[row.Key] = true
		fields = append(fields, fmt.Sprintf("%q: []channels.Channel{%s}", row.Key, quoteAll(row.Channels)))
	}
	return "map[string][]channels.Channel{" + strings.Join(fields, ", ") + "}", nil
}

func validateEventVariants(schemas map[string]eventSchema, actions []string, mapping map[string]string, variants []eventSchema) error {
	if len(actions) == 0 || len(mapping) != len(actions) || len(variants) != len(actions) {
		return errors.New("SystemHistoryEvent and SystemEventAction must declare the same actions once")
	}

	refs := make(map[string]bool, len(variants))
	for i := range variants {
		ref := variants[i].Ref
		if ref == "" || refs[ref] {
			return errors.New("SystemHistoryEvent must reference unique named variants")
		}
		refs[ref] = true
	}
	for action, ref := range mapping {
		if !refs[ref] {
			return fmt.Errorf("%s: discriminator does not reference a SystemHistoryEvent variant", action)
		}
		delete(refs, ref)
	}
	mapped := slices.Collect(maps.Values(mapping))
	for name := range schemas {
		if schemas[name].Policy != nil && !slices.Contains(mapped, "#/components/schemas/"+name) {
			return fmt.Errorf("%s: System event policy declared outside SystemHistoryEvent", name)
		}
	}
	return nil
}

func validateEventPolicy(p *eventPolicy, properties map[string]eventSchema) error {
	if p.Group == "" || p.Identity == "" || p.FilterKeys == nil || p.AnonymousProperties == nil ||
		!slices.Contains([]string{"delete", "anonymize", "accountability"}, p.Erasure) {
		return errors.New("incomplete System event policy")
	}
	if len(p.AnonymousProperties) > 0 && p.Erasure != "anonymize" {
		return errors.New("anonymous properties require an anonymized Event")
	}
	for _, keys := range [][]string{p.FilterKeys, p.AnonymousProperties} {
		seen := make(map[string]bool, len(keys))
		for _, key := range keys {
			if _, ok := properties[key]; !ok || seen[key] {
				return fmt.Errorf("undeclared or duplicate property %q", key)
			}
			seen[key] = true
		}
	}
	return nil
}

func completeUses(uses map[string]bool) bool {
	return len(uses) == len(eventUses) && slices.Equal(slices.Sorted(maps.Keys(uses)), slices.Sorted(slices.Values(eventUses)))
}

func renderEventUses(uses map[string]bool) string {
	if uses == nil {
		return "nil"
	}
	var fields []string
	for _, use := range eventUses {
		fields = append(fields, fmt.Sprintf("%q: %t", use, uses[use]))
	}
	return "map[Use]bool{" + strings.Join(fields, ", ") + "}"
}

func quoteAll(values []string) string {
	quoted := make([]string, len(values))
	for i, v := range values {
		quoted[i] = fmt.Sprintf("%q", v)
	}
	return strings.Join(quoted, ", ")
}
