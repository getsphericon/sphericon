package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
)

// EmailSchemaGet describes the email's document and style to an agent (ADR 0218): the JSON Schema of
// each that the server validates a write by, the rules they leave to words and an example.
// It holds no Workspace data and needs only the right to read Templates.
func (h *Handlers) EmailSchemaGet(_ context.Context) (*externalapi.EmailSchemaResult, error) {
	return new(mapper.EmailSchemaToResource(emailblocks.AgentSchema())), nil
}
