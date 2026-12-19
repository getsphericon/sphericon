// Package analyzers is the golangci-lint module plugin that carries the project's own
// go/analysis checks (docs/standards/review-rules.md). `golangci-lint custom` builds it into
// .bin/custom-gcl through .custom-gcl.yml. The coreport run also checks generated files.
package analyzers

import (
	"github.com/golangci/plugin-module-register/register"
	"golang.org/x/tools/go/analysis"

	"github.com/getsphericon/sphericon/tools/analyzers/callshape"
	"github.com/getsphericon/sphericon/tools/analyzers/closedenum"
	"github.com/getsphericon/sphericon/tools/analyzers/contextapi"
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
	"github.com/getsphericon/sphericon/tools/analyzers/weakassert"
)

func init() {
	register.Plugin("sphericon", New)
	register.Plugin("coreport", func(any) (register.LinterPlugin, error) {
		return Plugin{analyzers: []*analysis.Analyzer{coreport.Analyzer}}, nil
	})
}

// Plugin supplies the analyzers for one golangci-lint run.
type Plugin struct {
	analyzers []*analysis.Analyzer
}

// New builds the plugin; it takes no settings.
func New(any) (register.LinterPlugin, error) {
	return Plugin{analyzers: []*analysis.Analyzer{noprint.Analyzer, rawsql.Analyzer, handmapper.Analyzer, entityaccess.Analyzer, statemoment.Analyzer, testwrites.Analyzer, callshape.Analyzer, nowriter.Analyzer, driverops.Analyzer, foreignrefusal.Analyzer, entityupdate.Analyzer, closedenum.Analyzer, weakassert.Analyzer, contextapi.Analyzer}}, nil
}

// BuildAnalyzers returns the checks registered for this linter.
func (p Plugin) BuildAnalyzers() ([]*analysis.Analyzer, error) {
	return p.analyzers, nil
}

// GetLoadMode asks for types, which every analyzer here needs.
func (Plugin) GetLoadMode() string {
	return register.LoadModeTypesInfo
}
