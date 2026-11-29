// Package analyzers is the golangci-lint module plugin that carries the project's own
// go/analysis checks (docs/standards/review-rules.md). `golangci-lint custom` builds it into
// .bin/custom-gcl through .custom-gcl.yml; .golangci.yml enables it as the linter "sphericon".
package analyzers

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/getsphericon/sphericon/tools/analyzers/callshape"
	"github.com/getsphericon/sphericon/tools/analyzers/closedenum"
	"github.com/getsphericon/sphericon/tools/analyzers/coreport"
	"github.com/getsphericon/sphericon/tools/analyzers/driverops"
	"github.com/getsphericon/sphericon/tools/analyzers/entityaccess"
	"github.com/getsphericon/sphericon/tools/analyzers/entityupdate"
	"github.com/getsphericon/sphericon/tools/analyzers/foreignrefusal"
	"github.com/getsphericon/sphericon/tools/analyzers/handmapper"
	"github.com/getsphericon/sphericon/tools/analyzers/noprint"
	"github.com/getsphericon/sphericon/tools/analyzers/nowriter"
	"github.com/getsphericon/sphericon/tools/analyzers/rawsql"
	"github.com/getsphericon/sphericon/tools/analyzers/statemoment"
	"github.com/getsphericon/sphericon/tools/analyzers/testwrites"
)

func init() {
	register.Plugin("sphericon", New)
}

// Plugin is the linter "sphericon": every analyzer of this module.
type Plugin struct{}

// New builds the plugin; it takes no settings.
func New(any) (register.LinterPlugin, error) {
	return Plugin{}, nil
}

// BuildAnalyzers lists the analyzers; add a new one here.
func (Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return []*analysis.Analyzer{noprint.Analyzer, rawsql.Analyzer, handmapper.Analyzer, entityaccess.Analyzer, statemoment.Analyzer, testwrites.Analyzer, callshape.Analyzer, nowriter.Analyzer, driverops.Analyzer, foreignrefusal.Analyzer, entityupdate.Analyzer, closedenum.Analyzer, coreport.Analyzer}, nil
}

// GetLoadMode asks for types, which every analyzer here needs.
func (Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
