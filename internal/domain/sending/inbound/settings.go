package inbound

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/internal/vocabulary/inboundadapter"
)

// Settings are an Integration's settings for the Inbound adapter that reads its callbacks (ADR 0254,
// ADR 0319): the adapter's name as its Provider's manifest gives it, the values of the adapter's
// fields and, apart, its secrets, the fields the adapter's schema marks `writeOnly`. The app knows
// no adapter's fields: the manifest's schema for the adapter is what checks them. The zero value
// names no adapter.
type Settings struct {
	// Adapter is the adapter's name; it is a column of the Integration, not part of the stored JSON.
	Adapter inboundadapter.Adapter `json:"-"`
	// Values are the fields that are not secrets.
	Values map[string]string `json:"values,omitempty"`
	// Secrets are the secret fields, each rotating (Secret).
	Secrets map[string]Secret `json:"secrets,omitempty"`
}

// IsZero reports whether the settings name no adapter.
func (s Settings) IsZero() bool { return s.Adapter == "" }

// Input is the Inbound adapter a write names: its name and the value of each of its fields as
// they were typed, a secret too (a blank one keeps the saved secret).
type Input struct {
	Adapter inboundadapter.Adapter
	Values  map[string]string
}

// Of builds the settings a write names; secret says which fields the adapter's schema marks
// `writeOnly`. A secret is carried as it was typed, as the one current value (Over then rotates it).
func Of(in Input, secret func(name string) bool) Settings {
	s := Settings{Adapter: in.Adapter, Values: map[string]string{}, Secrets: map[string]Secret{}}
	for name, value := range in.Values {
		if secret(name) {
			s.Secrets[name] = NewSecret(value)
		} else {
			s.Values[name] = value
		}
	}
	return s
}

// Fields are every field of the adapter with the value the adapter reads today: the values and
// the current value of each secret, the one a schema checks.
func (s Settings) Fields() map[string]string {
	fields := maps.Clone(s.Values)
	if fields == nil {
		fields = make(map[string]string, len(s.Secrets))
	}
	for name, secret := range s.Secrets {
		fields[name] = secret.Current
	}
	return fields
}

// SecretsSet are the names of the secrets that have a stored value, in name order.
func (s Settings) SecretsSet() []string {
	return s.secretNames(Secret.Set)
}

// SecretsRetiring are the names of the secrets that are rotating, in name order.
func (s Settings) SecretsRetiring() []string {
	return s.secretNames(Secret.Rotating)
}

func (s Settings) secretNames(keep func(Secret) bool) []string {
	names := []string{}
	for _, name := range slices.Sorted(maps.Keys(s.Secrets)) {
		if keep(s.Secrets[name]) {
			names = append(names, name)
		}
	}
	return names
}

// Over carries the stored secrets over to the settings of a write: a blank secret keeps the stored
// one, a new one rotates it (Secret.Over). Settings of another adapter (or none stored) carry
// nothing, since no secret of one is valid for another.
func Over(s, stored Settings) Settings {
	if stored.IsZero() || s.Adapter != stored.Adapter {
		return s
	}
	secrets := make(map[string]Secret, len(s.Secrets))
	for name, secret := range s.Secrets {
		secrets[name] = secret.Over(stored.Secrets[name])
	}
	// A secret the write leaves out stays as stored: only a write names a field to change.
	for name, secret := range stored.Secrets {
		if _, named := secrets[name]; !named {
			secrets[name] = secret
		}
	}
	s.Secrets = secrets
	return s
}

// Retired is the settings with the retiring value of every rotating secret dropped.
func Retired(s Settings) Settings {
	secrets := make(map[string]Secret, len(s.Secrets))
	for name, secret := range s.Secrets {
		secrets[name] = secret.Retired()
	}
	s.Secrets = secrets
	return s
}

// Redacted is the settings without their secrets, for the readers of an Integration.
func Redacted(s Settings) Settings {
	s.Secrets = nil
	return s
}

// Secret is a secret setting, which rotates: a new value is accepted beside the one it replaces, the
// retiring one, until that is retired, so the provider can be given the new value without a gap.
type Secret struct {
	Current  string `json:"current,omitempty"`
	Retiring string `json:"retiring,omitempty"`
}

// NewSecret is a secret with no retiring value.
func NewSecret(current string) Secret { return Secret{Current: current} }

// Set reports whether the secret has a value.
func (s Secret) Set() bool { return s.Current != "" }

// Rotating reports whether a retiring value is still accepted beside the current one.
func (s Secret) Rotating() bool { return s.Retiring != "" }

// Accepted are the values a request may be verified with today: the current one first, then the
// retiring one.
func (s Secret) Accepted() []string {
	return slices.DeleteFunc([]string{s.Current, s.Retiring}, func(v string) bool { return v == "" })
}

// Over is the secret a write leaves, given the stored one: blank keeps the stored secret, the stored
// value again changes nothing, and a new value is the current one with the stored current one
// retiring.
func (s Secret) Over(stored Secret) Secret {
	switch {
	case s.Current == "":
		return stored
	case stored.Current == "" || stored.Current == s.Current:
		return Secret{Current: s.Current, Retiring: stored.Retiring}
	}
	return Secret{Current: s.Current, Retiring: stored.Current}
}

// Retired is the secret without its retiring value.
func (s Secret) Retired() Secret { return Secret{Current: s.Current} }

// Decode reads the stored settings of an adapter, strictly: a field its settings do not have is an
// error.
func Decode(adapter inboundadapter.Adapter, raw []byte) (Settings, error) {
	s := Settings{Adapter: adapter}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return Settings{}, err
	}
	return s, nil
}
