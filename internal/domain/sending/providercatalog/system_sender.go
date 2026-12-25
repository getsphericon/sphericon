package providercatalog

import (
	"errors"
	"fmt"
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// ValidateSystemEmail applies the same manifest schemas used for Workspace accounts and senders.
// A System sender supplies the From identity independently of a Workspace's Sending domains.
func ValidateSystemEmail(manifest *integrationv1.ProviderManifest, account, settings map[string]string, from, name string) error {
	if status := manifestStatus(manifest); status != "" {
		return fmt.Errorf("%w: %s", ErrSetupUnsupported, status)
	}
	capability := integrationv1.Capability_CAPABILITY_EMAIL_SEND
	if manifest.GetBuiltIn() || !slices.Contains(manifest.GetCapabilities(), capability) || manifest.GetSettingsVersion() == 0 {
		return ErrSetupUnsupported
	}
	accountSchema, err := parseSchema(manifest.GetAccountSchemaJson())
	if err != nil {
		return ErrSetupUnsupported
	}
	if accountSchema == nil {
		if len(account) != 0 {
			return errors.New("SPHERICON_SYSTEM_EMAIL_CREDENTIALS: the Provider declares no account schema")
		}
	} else if err := accountSchema.Validate(account); err != nil {
		return fmt.Errorf("SPHERICON_SYSTEM_EMAIL_CREDENTIALS: %w", err)
	}
	use, err := parseSenderSchema(manifest.GetUseSchemasJson()[capability.String()])
	if err != nil || use == nil {
		return ErrSetupUnsupported
	}
	if len(use.Identity) == 1 {
		settings[use.Identity[0]] = from
	}
	if use.SenderName != "" {
		settings[use.SenderName] = name
	}
	if err := use.Validate(settings); err != nil {
		return fmt.Errorf("SPHERICON_SYSTEM_EMAIL_SETTINGS: %w", err)
	}
	return nil
}
