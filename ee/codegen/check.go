package codegen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/getsphericon/sphericon/internal/boundgen"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/scopegen"
)

// bounds are the places of the Enterprise contracts that declare a bound the core checks on a write
// (boundgen.Bounds): each must declare the values the core's contract does.
var bounds = []boundgen.Bound{
	{Name: "HoldReasonCode", Spec: serviceSpec, Schema: "HoldInput", Property: "reasonCode"},
	{Name: "HoldMessage", Spec: serviceSpec, Schema: "HoldInput", Property: "message"},
	{Name: "HoldActionURL", Spec: serviceSpec, Schema: "HoldActionUrl"},
}

// transportOnly are the bounds of the Enterprise contracts that no write meets, each with the reason.
var transportOnly = []boundgen.TransportBound{
	{Spec: serviceSpec, Parameter: "UsagePeriodQuery", Doc: "is the period a read of the usage covers."},
	{Spec: serviceSpec, Operation: "ServiceTrackingHostFeed_list", Parameter: "limit", Doc: "is the size of a page of a /changes read."},
	{Spec: serviceSpec, Operation: "ServiceUserFeed_list", Parameter: "limit", Doc: "is the size of a page of a /changes read."},
	{Spec: serviceSpec, Operation: "ServiceWorkspaceFeed_list", Parameter: "limit", Doc: "is the size of a page of a /changes read."},
	{Spec: staffeeSpec, Schema: "StaffSuspendInput", Property: "reason", Doc: "rejects an empty reason in the console form; the domain trims it and refuses a blank one."},
}

// coreFields are the fields that the core refuses by name and only the Enterprise contracts take.
var coreFields = []string{fieldname.ActionURL, fieldname.Message, fieldname.Reason, fieldname.ReasonCode}

// Check fails unless every bound of the Enterprise contracts at root is one of bounds, with the
// core's values, or of transportOnly, and the contracts take every field of coreFields.
func Check(root string) error {
	specs, err := boundgen.ReadSpecs(root, boundgen.SpecDir)
	if err != nil {
		return err
	}
	own, err := boundgen.ReadSpecs(root, "ee/openapi")
	if err != nil {
		return err
	}
	fields, err := scopegen.RequestFields(own)
	if err != nil {
		return err
	}
	for _, name := range coreFields {
		if !fields[name] {
			return fmt.Errorf("codegen: the core refuses the field %q (internal/kernel/fieldname), which no Enterprise contract takes", name)
		}
	}
	maps.Copy(specs, own)
	_, err = boundgen.Generate(specs, slices.Concat(boundgen.Bounds, bounds), slices.Concat(boundgen.TransportOnly, transportOnly))
	return err
}
