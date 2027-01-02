package resources

import (
	"maps"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/sending/inbound"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// The Inbound adapter of an Integration (ADR 0254, ADR 0319) between the contract's generic
// settings (an adapter's name and the values of its fields) and the integrations module's. The
// contract names no adapter: a Provider's manifest lists them.
//
// The Site API's inbound.go is this file over its own generated types. The two packages' types
// are distinct and nothing in Go lets one function take both, so the mapping is written for each.

// inboundResource is the adapter an Integration reads its callbacks with, null when it names none.
// A secret is never read: it is not among the values.
func inboundResource(_ Converter, v *integrations.InboundView) externalapi.NilInboundResource {
	if v == nil {
		return externalapi.NilInboundResource{Null: true}
	}
	values := v.Settings.Values
	if values == nil {
		values = map[string]string{}
	}
	return externalapi.NewNilInboundResource(externalapi.InboundResource{
		Adapter: string(v.Settings.Adapter), Values: externalapi.InboundValues(maps.Clone(values)),
		SecretsSet: v.SecretsSet, SecretsRetiring: v.SecretsRetiring,
	})
}

// inboundAdapterNames are the names of the adapters a caller may choose among.
func inboundAdapterNames(adapters []providercatalog.InboundAdapter) []string {
	names := make([]string, 0, len(adapters))
	for _, a := range adapters {
		names = append(names, a.Name)
	}
	return names
}

// inboundUpdateIn is the settings a write names: a blank secret is carried over from the saved
// settings when they are of the same adapter (inbound.Over).
func inboundUpdateIn(_ Inputs, in *externalapi.InboundInput) inbound.Input {
	return inbound.Input{Adapter: inboundadapter.Adapter(in.Adapter), Values: maps.Clone(in.Values), Secrets: providerSecrets(in.Secrets)}
}

// inboundPtrIn is the settings a create names, the zero value for none.
func inboundPtrIn(c Inputs, o externalapi.OptNilInboundInput) inbound.Input {
	v, ok := o.Get()
	if !ok {
		return inbound.Input{}
	}
	return inboundUpdateIn(c, &v)
}

// inboundPatch is the settings an update names: kept when absent, cleared by null.
func inboundPatch(c Inputs, o externalapi.OptNilInboundInput) patch.Field[inbound.Input] {
	if o.IsNull() {
		return patch.Clear[inbound.Input]()
	}
	v, ok := o.Get()
	if !ok {
		return patch.Keep[inbound.Input]()
	}
	return patch.Set(inboundUpdateIn(c, &v))
}
