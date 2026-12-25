package goverterenum_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/goverterenum/enumcasts"
)

// The packages that map enums between ent, the modules and the contracts: each surface's
// converters, their handlers and error renderers, and the HTTP server.
var apiPackages = []string{
	"github.com/getsphericon/sphericon/internal/server",
	"github.com/getsphericon/sphericon/internal/api/problem",
	"github.com/getsphericon/sphericon/internal/api/collect/collecterror",
	"github.com/getsphericon/sphericon/internal/api/forms/formerror/mapping",
	"github.com/getsphericon/sphericon/internal/api/staff/stafferror/mapping",
	"github.com/getsphericon/sphericon/internal/api/problem/external",
	"github.com/getsphericon/sphericon/internal/api/collect",
	"github.com/getsphericon/sphericon/internal/api/site/resources",
	"github.com/getsphericon/sphericon/internal/api/external/resources",
	"github.com/getsphericon/sphericon/internal/api/staff/resources",
	"github.com/getsphericon/sphericon/internal/api/site",
	"github.com/getsphericon/sphericon/internal/api/external",
	"github.com/getsphericon/sphericon/internal/api/staff",
}

// An enum crosses into another enum only through a converter's enum method, whose switch goverter
// checks member by member. A plain conversion compiles whatever the value sets are, in a handler
// as in a converter, and goverter writes one itself when it cannot see an enum's members: when
// the converter's file does not import the enum's package, goverter reads the package through
// ent's export data, without its constants. Add an enum method to the surface's Converter
// (response) or Inputs (request), `goverter:enum:transform value`, in a file that imports the
// package, and call it.
func TestAPIConvertsNoEnumByCast(t *testing.T) {
	casts := enumcasts.In(t, apiPackages...)
	require.Empty(t, casts, "enums converted by a plain conversion")
}
