package brandkits

import (
	"context"

	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
)

type Module struct{ templates *emailtemplates.Module }

func (*Module) Brand(ctx context.Context, workspace string) (string, error) { return "", nil }

// NewTemplates hands itself to the module it imports: a dependency turned around.
func NewTemplates(m *Module) *emailtemplates.Module {
	return emailtemplates.New(m) // want `rule 5: brandkits\.Module fills emailtemplates\.Brands, a port of another module of the core`
}
