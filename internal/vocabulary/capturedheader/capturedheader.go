// Package capturedheader is the header line a Captured message keeps (ADR 0058). The table stores
// it as JSON, so the type is the vocabulary's, not the schema's: the module that captures a message
// and the API resources that show it read it from here, and only ent reads the schema.
package capturedheader

// Header is one header line of a Captured message, in the order it was built.
type Header struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}
