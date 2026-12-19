package providercatalog

import (
	"context"
	"strings"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// SenderCapability is the Capability whose use schema describes the fields of a sender on the
// Channel (ADR 0319); false for a Channel that has none.
func SenderCapability(channel channels.Channel) (Capability, bool) {
	switch channel {
	case channels.Email:
		return CapabilityEmailSend, true
	case channels.SMS:
		return CapabilitySMSSend, true
	case channels.Telegram:
		return CapabilityTelegramBot, true
	}
	return "", false
}

// SenderUse is what a Provider says of the senders it takes on one Channel: the use schema their
// values are checked by.
type SenderUse struct {
	Schema *Schema
	// BuiltIn is the Provider's own flag: a sender of a Built-in provider has no Connection.
	BuiltIn bool
	// DisplayName is the Provider's name, which names a sender that has no address to be shown by.
	DisplayName string
}

// SenderUse reads the use schema the Provider's manifest gives for the Channel. A Provider that
// is not installed, cannot be set up or has no use schema for the Channel is a setup the app does
// not support.
func (m *Module) SenderUse(ctx context.Context, provider providers.ID, channel channels.Channel) (SenderUse, error) {
	capability, ok := SenderCapability(channel)
	if !ok {
		return SenderUse{}, errSetupUnsupported
	}
	entries, err := m.entries(ctx, false)
	if err != nil {
		return SenderUse{}, err
	}
	for i := range entries {
		entry := &entries[i]
		if entry.ProviderID != provider {
			continue
		}
		if entry.Setup == SetupExecutorUnavailable {
			return SenderUse{}, errCatalogUnavailable
		}
		raw := entry.UseSchemas[capability]
		if raw == "" {
			return SenderUse{}, errSetupUnsupported
		}
		schema, err := parseSchema(raw)
		if err != nil || schema == nil {
			return SenderUse{}, errSetupUnsupported
		}
		return SenderUse{Schema: schema, BuiltIn: entry.BuiltIn, DisplayName: entry.DisplayName}, nil
	}
	return SenderUse{}, errSetupUnsupported
}

// Address is the address a sender with these values is shown by: the value of the field the
// schema annotates `x-identity`, the first of them that holds one, blank when none does.
func (s *Schema) Address(values map[string]string) string {
	for _, name := range s.Identity {
		if value := strings.TrimSpace(values[name]); value != "" {
			return value
		}
	}
	return ""
}
