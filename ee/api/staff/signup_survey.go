package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"

	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
)

// StaffSignUpSurveyCounts is the Sign-up survey answers counted per question.
func (h *Handlers) StaffSignUpSurveyCounts(ctx context.Context) (*staffeeapi.StaffSignupSurveyCounts, error) {
	c, err := h.module.SignupSurveyCounts(ctx)
	if err != nil {
		return nil, err
	}
	res := staffMapper.SignupSurveyCountsToResource(c)
	return &res, nil
}

// StaffSignUpSurveyGet is one User's Sign-up survey answers.
func (h *Handlers) StaffSignUpSurveyGet(ctx context.Context, params staffeeapi.StaffSignUpSurveyGetParams) (*staffeeapi.StaffSignupSurveyResponseResource, error) {
	row, err := h.module.SignupSurveyResponse(ctx, resources.StaffeeEntityKey(params.UserID))
	if err != nil {
		return nil, err
	}
	res := staffMapper.SignupSurveyResponseToResource(row)
	return &res, nil
}
