package providercatalog

import (
	"slices"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
)

// offersWhatsApp is the one gate on WhatsApp sending: the app offers it only through a Provider
// that can also list a number's templates, found by that capability and never by the Provider's
// name. Without the list the editor, Schedule and Publish cannot work.
func offersWhatsApp(manifest *integrationv1.ProviderManifest) bool {
	capabilities := manifest.GetCapabilities()
	return slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_WHATSAPP_SEND) &&
		slices.Contains(capabilities, integrationv1.Capability_CAPABILITY_WHATSAPP_TEMPLATES)
}

// capabilitiesOf is what the app reads of a manifest's Capabilities: every one, but WhatsApp
// sending the app does not offer (offersWhatsApp). The delivery callbacks and the hook setup of a
// Provider of WhatsApp are left out while the app sets up no WhatsApp callback, so that saving a
// sender points nothing at its hook and nothing shows one as working; a Provider that texts keeps
// them for its SMS.
func capabilitiesOf(manifest *integrationv1.ProviderManifest) []integrationv1.Capability {
	declared := manifest.GetCapabilities()
	offered := offersWhatsApp(manifest)
	whatsAppOnly := slices.Contains(declared, integrationv1.Capability_CAPABILITY_WHATSAPP_SEND) &&
		!slices.Contains(declared, integrationv1.Capability_CAPABILITY_SMS_SEND)
	return slices.DeleteFunc(slices.Clone(declared), func(capability integrationv1.Capability) bool {
		switch capability { //nolint:exhaustive // every other Capability is read as declared
		case integrationv1.Capability_CAPABILITY_WHATSAPP_SEND:
			return !offered
		case integrationv1.Capability_CAPABILITY_DELIVERY_CALLBACK, integrationv1.Capability_CAPABILITY_HOOK_SETUP:
			return whatsAppOnly
		}
		return false
	})
}
