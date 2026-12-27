package testhelper

import (
	"context"
	"encoding/json"

	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"google.golang.org/protobuf/proto"
)

// WithMetaDisplayNumbers has the WhatsApp Provider report the phone number behind each phone number
// id named, in the read-only use setting `displayPhoneNumber`, as Meta writes it. The pinned
// adapter reports none yet, so a test without this option has numbers whose address is not known.
func WithMetaDisplayNumbers(numbers map[string]string) Option {
	return func(s *setup) { s.metaDisplayNumbers = numbers }
}

// displayingMeta is the registry whose WhatsApp Provider declares and reports a number's phone
// number.
type displayingMeta struct {
	offlineChecks

	numbers map[string]string
}

func (d displayingMeta) ListProviders(ctx context.Context) ([]*integrationv1.ProviderManifest, error) {
	manifests, err := d.offlineChecks.ListProviders(ctx)
	if err != nil {
		return nil, err
	}
	use := integrationv1.Capability_CAPABILITY_WHATSAPP_SEND.String()
	for i, manifest := range manifests {
		if manifest.GetProviderId() != MetaProviderID {
			continue
		}
		var schema map[string]any
		if err := json.Unmarshal([]byte(manifest.GetUseSchemasJson()[use]), &schema); err != nil {
			return nil, err
		}
		properties, ok := schema["properties"].(map[string]any)
		if !ok {
			continue
		}
		properties["displayPhoneNumber"] = map[string]any{"type": "string", "title": "Phone number", "readOnly": true}
		raw, err := json.Marshal(schema)
		if err != nil {
			return nil, err
		}
		declaring := proto.CloneOf(manifest)
		declaring.UseSchemasJson[use] = string(raw)
		manifests[i] = declaring
	}
	return manifests, nil
}

func (d displayingMeta) CheckConnection(ctx context.Context, req *integrationv1.CheckConnectionRequest) (*integrationv1.CheckConnectionResponse, error) {
	report, err := d.offlineChecks.CheckConnection(ctx, req)
	number := d.numbers[req.GetUseSettings()["phoneNumberId"]]
	if err != nil || req.GetProviderId() != MetaProviderID || number == "" {
		return report, err
	}
	for _, feature := range report.GetFeatures() {
		if feature.GetCapability() == integrationv1.Capability_CAPABILITY_WHATSAPP_SEND {
			feature.UseSettings = map[string]string{"displayPhoneNumber": number}
		}
	}
	return report, nil
}
