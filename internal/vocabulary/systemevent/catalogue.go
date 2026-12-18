package systemevent

import (
	"maps"
	"slices"
)

// Use is a consumer of a System event.
type Use string

const (
	UseHistory Use = "history"
	UseCount   Use = "count"
	UseRule    Use = "rule"
	UseStart   Use = "start"
	UseExit    Use = "exit"
	UseGoal    Use = "goal"
	UseWait    Use = "wait"
	UseWebhook Use = "webhook"
)

// Identity is how a System action's Event is tied to a person, as its @systemEvent policy declares.
type Identity string

const (
	IdentityLinked    Identity = "linked"
	IdentityOptional  Identity = "optional"
	IdentityAnonymous Identity = "anonymous"
)

// ErasurePolicy is what a Contact's Erasure does to a System action's Events, as its @systemEvent
// policy declares.
type ErasurePolicy string

const (
	ErasureDelete         ErasurePolicy = "delete"
	ErasureAnonymize      ErasurePolicy = "anonymize"
	ErasureAccountability ErasurePolicy = "accountability"
)

// Capability records the declared applicability and data policy of one System action.
type Capability struct {
	Group               string
	Identity            Identity
	Erasure             ErasurePolicy
	FilterKinds         map[string]string
	FilterChannels      map[string][]string
	AnonymousProperties []string
	Uses                map[Use]bool
	ChannelUses         map[string]map[Use]bool
}

// ForAction looks up a public System event's capability.
func ForAction(action string) (Capability, bool) {
	v, ok := catalogue[action]
	return v, ok
}

// ChannelOf reads the Channel of a recorded System event. A single-Channel action
// retains its Channel after Erasure. A multi-Channel action may have lost it.
func ChannelOf(action string, value any) string {
	v, ok := ForAction(action)
	if !ok {
		return ""
	}
	if len(v.ChannelUses) == 1 {
		for channel := range v.ChannelUses {
			return channel
		}
	}
	channel, _ := value.(string)
	if _, ok := v.ChannelUses[channel]; ok {
		return channel
	}
	return ""
}

// Allows reports whether every selected applicable Channel permits use. Empty channels
// selects all applicable Channels; a Channel-less event takes no Channel selection.
func (v Capability) Allows(use Use, channels []string) bool {
	if v.Uses != nil {
		return len(channels) == 0 && v.Uses[use]
	}
	if len(channels) == 0 {
		for _, uses := range v.ChannelUses {
			if !uses[use] {
				return false
			}
		}
		return len(v.ChannelUses) > 0
	}
	for _, channel := range channels {
		if !v.ChannelUses[channel][use] {
			return false
		}
	}
	return true
}

// SupportedActions lists all actions whose full applicable Channel set permits use.
func SupportedActions(use Use) []string {
	var supported []string
	for _, action := range Actions {
		if catalogue[action].Allows(use, nil) {
			supported = append(supported, action)
		}
	}
	return supported
}

// ApplicableChannels returns the Channels whose decisions a selection must cover.
func (v Capability) ApplicableChannels() []string {
	return slices.Sorted(maps.Keys(v.ChannelUses))
}

// FilterKind reports the property's JSON type when it is available across the entire selection.
func (v Capability) FilterKind(key string, channels []string) string {
	if allowed, restricted := v.FilterChannels[key]; restricted {
		if len(channels) == 0 {
			channels = v.ApplicableChannels()
		}
		for _, channel := range channels {
			if !slices.Contains(allowed, channel) {
				return ""
			}
		}
	}
	return v.FilterKinds[key]
}
