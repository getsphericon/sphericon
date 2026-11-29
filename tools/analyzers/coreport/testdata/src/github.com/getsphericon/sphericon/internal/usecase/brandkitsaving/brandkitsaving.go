package brandkitsaving

import (
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
)

// UseCase composes above both, and still may not fill a port of one with the other.
type UseCase struct{ brands emailtemplates.Brands }

func (uc *UseCase) Brands() emailtemplates.Brands {
	return &users.Module{} // want `rule 5: users\.Module fills emailtemplates\.Brands`
}
