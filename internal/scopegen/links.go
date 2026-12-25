package scopegen

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// SiteLinks are the links of the /ui operations a browser follows (its GET operations), one
// function per operation that fills its path parameters, so a link the Instance hands out to one
// of them (a download, a provider's callback) is built from the contract's path, not a copy of it.
var SiteLinks = Table{
	Spec:    siteSpec,
	Out:     "internal/kernel/sitelinks/links_gen.go",
	Package: "sitelinks",
	Imports: []string{
		`"github.com/getsphericon/sphericon/internal/kernel/applink"`,
		`"github.com/getsphericon/sphericon/internal/kernel/paths"`,
	},
	Decls: func(doc Document) (string, error) { return links(doc, "Site", "Site", paths.Site) },
}

// APILinks are the links of the external /api operations read with GET, one function per
// operation, so the Location a create answers (ADR 0222) is the contract's path of its read.
var APILinks = Table{
	Spec:    externalSpec,
	Out:     "internal/kernel/apilinks/links_gen.go",
	Package: "apilinks",
	Imports: []string{
		`"github.com/getsphericon/sphericon/internal/kernel/applink"`,
		`"github.com/getsphericon/sphericon/internal/kernel/paths"`,
	},
	Decls: func(doc Document) (string, error) { return links(doc, "", "API", paths.API) },
}

// pathParam is a parameter segment of an OpenAPI path template.
var pathParam = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)

// links renders a function per GET operation of doc, named by the operation without the surface's
// prefix (none when the surface's operations carry none), whose paths are under paths.<constant>,
// the URL prefix mount.
func links(doc Document, prefix, constant, mount string) (string, error) {
	var b strings.Builder
	for _, op := range doc.Operations {
		if !strings.EqualFold(op.Method, http.MethodGet) {
			continue
		}
		var params []string
		for _, m := range pathParam.FindAllStringSubmatch(op.Path, -1) {
			params = append(params, m[1])
		}
		name := strings.TrimPrefix(op.Name(), prefix)
		if name == "" {
			return "", fmt.Errorf("%s: no name left without the prefix %s", op, prefix)
		}
		list := strings.Join(params, ", ")
		signature := ""
		if len(params) > 0 {
			signature = list + " string"
		}
		fmt.Fprintf(&b, "// %s is the link of GET %s%s (%s).\n", name, mount, op.Path, op.ID)
		fmt.Fprintf(&b, "func %s(%s) applink.Link {\n", name, signature)
		fmt.Fprintf(&b, "\treturn applink.NewEndpoint(paths.%s + %q).Link(%s)\n}\n\n", constant, op.Path, list)
	}
	return b.String(), nil
}
