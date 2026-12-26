package resources

import (
	"time"

	"github.com/getsphericon/sphericon/ee/domain/insights/workspaceoversight"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
)

// ServiceInputs maps the service API's requests onto the module's inputs: the input direction of
// the contract, so a handler only hands the module what the request says. The extends below bind the
// generated option types of this surface to the shared conversions of internal/kernel/convert. The
// Service credential comes from the request's authentication, never its body: each method ignores
// it and the handler assigns it after the call.
//
// goverter:converter
// goverter:annotate:unmapped
// goverter:name ServiceInputsImpl
// goverter:output:file ./service_inputs_gen.go
// goverter:matchIgnoreCase
// goverter:enum:unknown @panic
// goverter:useZeroValueOnPointerInconsistency
// goverter:extend ServiceEntityID
// goverter:extend ServiceEntityKey
// goverter:extend serviceTimestampIn
// goverter:extend serviceHoldActionURLIn
type ServiceInputs interface {
	HoldSet(source *serviceapi.HoldInput) holds.Input
	// The hold's key is the path's, which the handler assigns.
	// goverter:map . Hold
	// goverter:ignore Credential Key
	SetHold(source *serviceapi.HoldInput) workspaceoversight.SetHoldInput
	// goverter:map HoldKey Key
	// goverter:ignore Credential
	ClearHold(source serviceapi.ServiceHoldsClearParams) workspaceoversight.ClearHoldInput
}

func serviceTimestampIn(t serviceapi.Timestamp) time.Time { return time.Time(t) }
func serviceHoldActionURLIn(o serviceapi.OptNilHoldActionURL) *string {
	return convert.PtrVia(o, func(v serviceapi.HoldActionURL) string { return string(v) })
}
