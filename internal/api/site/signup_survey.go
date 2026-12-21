package site

import (
	"context"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// SiteSignUpSurveyAnswersCreate stores the authenticated User's answers to the Sign-up survey and
// clears the "survey due" marker. The survey belongs to the User, so no Workspace is read.
func (h *Handlers) SiteSignUpSurveyAnswersCreate(ctx context.Context, req *siteapi.SiteSignupSurveyInput) error {
	a := auth.GetSiteAuth(ctx)
	return h.SignupSurvey.Submit(ctx, a.User.ID, inputs.SignupSurvey(req))
}
