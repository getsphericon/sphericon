package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
)

// ProviderExecution is SPHERICON_PROVIDER_EXECUTION: where each Provider runs and which Providers
// the Instance allows.
type ProviderExecution executionObject

// executionObject is the JSON object. ProviderExecution is defined from it, not as a struct of its own,
// for two reasons: encoding/json reads it field by field where it would take a ProviderExecution for
// a text, and envdoc lists no field of it in the reference as a variable of its own.
type executionObject struct {
	// Services are the named remotes.
	Services map[string]RemoteExecutor `json:"services"`
	// Routes is a service name, or "embedded", per Provider ID.
	Routes map[string]string `json:"routes"`
	// Allowed are the Provider IDs the Instance allows: nil allows every one, empty none.
	Allowed []string `json:"allowed"`
	// Experimental are the Provider IDs that are opted into while experimental.
	Experimental []string `json:"experimental"`
}

// UnmarshalText reads one Provider execution object and refuses an unknown field or anything after
// it. Its error names the variable and never repeats the value.
func (p *ProviderExecution) UnmarshalText(text []byte) error {
	var parsed executionObject
	if len(text) > 0 {
		decoder := json.NewDecoder(bytes.NewReader(text))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&parsed); err != nil || decoder.Decode(new(any)) != io.EOF {
			return errors.New("SPHERICON_PROVIDER_EXECUTION must be a valid Provider execution object")
		}
	}
	*p = ProviderExecution(parsed)
	return nil
}
