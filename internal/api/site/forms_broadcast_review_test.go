package site_test

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// scheduleForm schedules a Broadcast no one changed since the fixtures at a local date and time.
func scheduleForm(at siteapi.LocalDateTime) *siteapi.SiteScheduleBroadcastInput {
	return &siteapi.SiteScheduleBroadcastInput{
		Revision: 1,
		Schedule: siteapi.SiteBroadcastScheduleInput{OneOf: siteapi.NewSiteMomentScheduleInputSiteBroadcastScheduleInputSum(
			siteapi.SiteMomentScheduleInput{Kind: siteapi.SiteMomentScheduleInputKindMoment, At: at})},
	}
}
