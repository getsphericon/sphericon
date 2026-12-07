package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/kernel/emailblocks"
)

// EmailSchemaGet describes the email's document and style to an agent (ADR 0218): a JSON Schema of
// each, written from the tables the server checks a write by, the rules beyond them and an example.
// It holds no Workspace data and needs only the right to read Templates.
func (h *Handlers) EmailSchemaGet(_ context.Context) (*externalapi.EmailSchemaResult, error) {
	return new(mapper.EmailSchemaToResource(emailblocks.AgentSchema())), nil
}
