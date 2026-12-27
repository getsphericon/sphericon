package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// SiteSignUpItemsList is what the sign-up form asks (ADR 0062): the Sign-up items in
// effect, each at its current version. Public.
func (h *Handlers) SiteSignUpItemsList(ctx context.Context) (*siteapi.SiteSignupItemList, error) {
	items, err := h.SignupItems.InEffect(ctx)
	if err != nil {
		return nil, err
	}
	return mapper.SignupItemListPage(pagination.Whole(items)), nil
}
