package staff

import "github.com/getsphericon/sphericon/ee/api/staff/resources"

var (
	staffMapper = &resources.StaffConverterImpl{}
	staffInputs = &resources.StaffInputsImpl{}
)
