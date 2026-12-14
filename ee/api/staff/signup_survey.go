package staff

import (
	"context"

	"github.com/getsphericon/sphericon/ee/api/staff/resources"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
)

// StaffSignupSurveyCounts is the Sign-up survey answers counted per question.
func (h *Handlers) StaffSignupSurveyCounts(ctx context.Context) (*staffeeapi.StaffSignupSurveyCounts, error) {
	c, err := h.module.SignupSurveyCounts(ctx)
	if err != nil {
		return nil, err
	}
	res := staffMapper.SignupSurveyCountsToResource(c)
	return &res, nil
}

// StaffSignupSurveyGet is one User's Sign-up survey answers.
func (h *Handlers) StaffSignupSurveyGet(ctx context.Context, params staffeeapi.StaffSignupSurveyGetParams) (*staffeeapi.StaffSignupSurveyResponseResource, error) {
	row, err := h.module.SignupSurveyResponse(ctx, resources.StaffeeEntityKey(params.UserId))
	if err != nil {
		return nil, err
	}
	res := staffMapper.SignupSurveyResponseToResource(row)
	return &res, nil
}
