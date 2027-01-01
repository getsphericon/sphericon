package resources

import (
	"maps"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// The Inbound adapter of an Integration (ADR 0254, ADR 0319) between the contract's generic
// settings (an adapter's name and the values of its fields) and the integrations module's. The
// contract names no adapter: the provider catalog lists them with the schemas of their fields.
//
// The external API's inbound.go is this file over its own generated types. The two packages' types
// are distinct and nothing in Go lets one function take both, so the mapping is written for each.

// inboundResource is the adapter an Integration reads its callbacks with, null when it names none.
// A secret is read blank, as the frontend writes one (ADR 0206): it is not among the values.
func inboundResource(_ Converter, v *integrations.InboundView) siteapi.NilInboundResource {
	if v == nil {
		return siteapi.NilInboundResource{Null: true}
	}
	return siteapi.NewNilInboundResource(siteapi.InboundResource{
		Adapter: string(v.Settings.Adapter), Values: siteapi.InboundValues(valuesOf(v.Settings.Values)),
		SecretsSet: v.SecretsSet, SecretsRetiring: v.SecretsRetiring,
	})
}

// valuesOf is the values of a read, an empty object where it has none.
func valuesOf(values map[string]string) map[string]string {
	if values == nil {
		return map[string]string{}
	}
	return maps.Clone(values)
}

// inboundUpdateIn is the settings an update names: a blank secret is carried over from the saved
// settings when they are of the same adapter (inbound.Over).
func inboundUpdateIn(_ Inputs, in *siteapi.SiteInboundInput) inbound.Input {
	return inbound.Input{Adapter: inboundadapter.Adapter(in.Adapter), Values: maps.Clone(in.Values), Secrets: providerSecrets(in.Secrets)}
}

// inboundPtrIn is the settings a create names, the zero value for none.
func inboundPtrIn(c Inputs, o siteapi.OptNilSiteInboundInput) inbound.Input {
	v, ok := o.Get()
	if !ok {
		return inbound.Input{}
	}
	return inboundUpdateIn(c, &v)
}

// inboundPatch is the settings an update names: kept when absent, cleared by null.
func inboundPatch(c Inputs, o siteapi.OptNilSiteInboundInput) patch.Field[inbound.Input] {
	if o.IsNull() {
		return patch.Clear[inbound.Input]()
	}
	v, ok := o.Get()
	if !ok {
		return patch.Keep[inbound.Input]()
	}
	return patch.Set(inboundUpdateIn(c, &v))
}
