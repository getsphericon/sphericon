// Package httpspec is an outbound HTTP call as an Automation's HTTP step (ADR 0039) and a Rule's
// HTTP Action (ADR 0054) store it: the one declaration of its fields, which both embed, so their
// stored documents (ADR 0169) hold the call's fields beside their own. internal/infra/httpcall
// validates, seals and opens it.
package httpspec

// Call is a call: a URL, request headers, a Liquid JSON body and an optional signing secret.
// Stored, URL, header values and Secret are ciphertext, sealed per field; in a call being saved,
// an empty one keeps the stored value of the call it replaces, and ClearSecret drops the signing
// secret. ClearSecret is never stored.
type Call struct {
	URL         string   `json:"url,omitempty"`
	Headers     []Header `json:"headers,omitempty"`
	Body        string   `json:"body,omitempty"`
	Secret      string   `json:"secret,omitempty"`
	ClearSecret bool     `json:"-"`
}

// Header is one request header. In a stored call Value is ciphertext. In a saved call, an empty
// Value keeps the stored value of the header with the same name.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value,omitempty"`
}
