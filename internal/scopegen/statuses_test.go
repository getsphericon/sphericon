package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

// statusSpec is a document whose ProblemCode enum has the given values and x-statuses rows.
func statusSpec(statuses string) []byte {
	return []byte(`{"components":{"schemas":{"ProblemCode":{"type":"string",
	 "enum":["invalid_request","not_found","already_exists","required"]` + statuses + `}}}}`)
}

const goodStatuses = `,"x-statuses":[
	 {"code":"invalid_request","status":400,"generic":true},
	 {"code":"not_found","status":404,"generic":true},
	 {"code":"already_exists","status":409}]`

func TestGenerateProblemStatusesMapsEachStatusToItsGenericCode(t *testing.T) {
	src, err := scopegen.ProblemStatuses.Generate(statusSpec(goodStatuses))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "package problem")
	require.Regexp(t, `400:\s+validation.CodeInvalidRequest,`, out)
	require.Regexp(t, `404:\s+validation.CodeNotFound,`, out)
	require.NotContains(t, out, "CodeAlreadyExists", "a code that is not the generic code of its status has no row")
}

func TestGenerateProblemStatusesRefusesADocumentWithoutTheDeclaration(t *testing.T) {
	_, err := scopegen.ProblemStatuses.Generate(statusSpec(""))

	require.ErrorContains(t, err, "ProblemCode declares no x-statuses")
}

func TestGenerateProblemStatusesRefusesACodeOutsideTheEnum(t *testing.T) {
	_, err := scopegen.ProblemStatuses.Generate(statusSpec(`,"x-statuses":[{"code":"missing","status":404,"generic":true}]`))

	require.ErrorContains(t, err, `x-statuses lists "missing", which is no ProblemCode`)
}

func TestGenerateProblemStatusesRefusesTwoGenericCodesOfOneStatus(t *testing.T) {
	_, err := scopegen.ProblemStatuses.Generate(statusSpec(`,"x-statuses":[
	 {"code":"invalid_request","status":400,"generic":true},{"code":"required","status":400,"generic":true}]`))

	require.ErrorContains(t, err, "status 400 has two generic codes: invalid_request and required")
}

func TestGenerateProblemStatusesRefusesAnImpossibleStatus(t *testing.T) {
	_, err := scopegen.ProblemStatuses.Generate(statusSpec(`,"x-statuses":[{"code":"required","status":200}]`))

	require.ErrorContains(t, err, `gives "required" the status 200, which is no error status`)
}
