package scopegen

import (
	"errors"
	"fmt"
	"os"
	"slices"
)

// CheckSystemEventProjections validates both published history contracts.
func CheckSystemEventProjections() error {
	core, err := os.ReadFile(coreSpec)
	if err != nil {
		return err
	}
	for _, spec := range []string{siteSpec, externalSpec} {
		surface, err := os.ReadFile(spec)
		if err != nil {
			return err
		}
		if err := CheckSystemEventProjection(core, surface); err != nil {
			return fmt.Errorf("%s: %w", spec, err)
		}
	}
	return nil
}

// CheckSystemEventProjection permits a surface to omit actions, Channels, uses
// and filters. A customer action must have the same meaning at intake and in the picker.
func CheckSystemEventProjection(core, surface []byte) error {
	domain, err := readEventSchemas(core)
	if err != nil {
		return err
	}
	published, err := readEventSchemas(surface)
	if err != nil {
		return err
	}
	reserved := domain["ReservedActionPrefix"].Enum
	prefixes := published["ReservedActionPrefix"].Enum
	if !slices.Equal(slices.Sorted(slices.Values(reserved)), slices.Sorted(slices.Values(prefixes))) {
		return errors.New("ReservedActionPrefix must cover exactly the namespaces reserved by the core")
	}
	if _, err := published.rows(); err != nil {
		return err
	}
	actions := domain["SystemHistoryEvent"].Discriminator.Mapping
	for action, ref := range published["SystemHistoryEvent"].Discriminator.Mapping {
		source, variant := domain.resolve(actions[action]), published.resolve(ref)
		if source.Policy == nil {
			return fmt.Errorf("%s: no core System event", action)
		}
		if err := source.Policy.allows(variant.Policy); err != nil {
			return fmt.Errorf("%s: %w", action, err)
		}
		expected, fields := domain.fields(&source), published.fields(&variant)
		for _, key := range variant.Policy.FilterKeys {
			if !slices.Contains(source.Policy.FilterKeys, key) || domain.filterKind(expected[key]) != published.filterKind(fields[key]) {
				return fmt.Errorf("%s: unsupported filter or type for %s", action, key)
			}
		}
	}
	return nil
}

func (p *eventPolicy) allows(view *eventPolicy) error {
	if p.Group != view.Group || p.Identity != view.Identity || p.Erasure != view.Erasure {
		return errors.New("inconsistent group, identity or Erasure policy")
	}
	for _, key := range view.AnonymousProperties {
		if !slices.Contains(p.AnonymousProperties, key) {
			return fmt.Errorf("property %s cannot survive Erasure", key)
		}
	}
	if (p.Uses == nil) != (view.Uses == nil) {
		return errors.New("incompatible Channel selection")
	}
	if err := checkUses(p.Uses, view.Uses); err != nil {
		return err
	}
	for _, channel := range view.ChannelUses {
		index := slices.IndexFunc(p.ChannelUses, func(c eventChannelUse) bool { return c.Channel == channel.Channel })
		if index < 0 {
			return fmt.Errorf("unsupported Channel %s", channel.Channel)
		}
		if err := checkUses(p.ChannelUses[index].Uses, channel.Uses); err != nil {
			return fmt.Errorf("%s: %w", channel.Channel, err)
		}
		for _, field := range p.FilterChannels {
			if slices.Contains(view.FilterKeys, field.Key) && !slices.Contains(field.Channels, channel.Channel) && view.filterAvailable(field.Key, channel.Channel) {
				return fmt.Errorf("unsupported filter %s on %s", field.Key, channel.Channel)
			}
		}
	}
	return nil
}

func (p *eventPolicy) filterAvailable(key, channel string) bool {
	for _, field := range p.FilterChannels {
		if field.Key == key {
			return slices.Contains(field.Channels, channel)
		}
	}
	return true
}

func checkUses(core, published map[string]bool) error {
	for use, selected := range published {
		if selected && !core[use] {
			return fmt.Errorf("unsupported use %s", use)
		}
	}
	return nil
}
