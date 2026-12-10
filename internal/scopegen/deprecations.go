package scopegen

import (
	"encoding/json"
	"fmt"
	"time"
)

// sunsetExtension is the day a deprecated operation was deprecated and the day it goes (`@sunset`,
// ADR 0222), each written YYYY-MM-DD.
const sunsetExtension = "x-sunset"

// ExternalDeprecations is the external API's deprecated operations, each with the days the server
// answers as its `Deprecation` (RFC 9745) and `Sunset` (RFC 8594) headers. An operation the
// contract marks `deprecated` must carry `x-sunset`, and only such an operation may: a deprecated
// operation the server answered without the headers would go without warning.
var ExternalDeprecations = Table{
	Spec:    externalSpec,
	Out:     "internal/server/external_deprecations_gen.go",
	Package: "server",
	Imports: []string{`externalapi "github.com/getsphericon/sphericon/gen/external"`},
	Doc: []string{
		"externalDeprecations are the operations of the external API the contract marks deprecated,",
		"with the day each was deprecated and the day it goes (`@sunset`, ADR 0222), which every",
		"response of the operation answers as its Deprecation and Sunset headers.",
	},
	Var:  "externalDeprecations",
	Type: "map[externalapi.OperationName]Retirement",
	Rows: deprecationRows,
}

// deprecationRows dates every deprecated operation and refuses a sunset the server could not answer.
func deprecationRows(doc Document) ([]string, error) {
	var rows []string
	for _, op := range doc.Operations {
		raw, dated := op.Extensions[sunsetExtension]
		switch {
		case !dated && !op.Deprecated:
			continue
		case !dated:
			return nil, fmt.Errorf("%s is deprecated and declares no %s: date it with @sunset", op, sunsetExtension)
		case !op.Deprecated:
			return nil, fmt.Errorf("%s declares %s but is not deprecated", op, sunsetExtension)
		}
		var days struct {
			Deprecated string `json:"deprecated"`
			Sunset     string `json:"sunset"`
		}
		if err := json.Unmarshal(raw, &days); err != nil {
			return nil, fmt.Errorf("%s: %s is not {deprecated, sunset}: %w", op, sunsetExtension, err)
		}
		deprecated, err := time.Parse(time.DateOnly, days.Deprecated)
		if err != nil {
			return nil, fmt.Errorf("%s: %s deprecated: %w", op, sunsetExtension, err)
		}
		sunset, err := time.Parse(time.DateOnly, days.Sunset)
		if err != nil {
			return nil, fmt.Errorf("%s: %s sunset: %w", op, sunsetExtension, err)
		}
		if !sunset.After(deprecated) {
			return nil, fmt.Errorf("%s: %s sunset is not after the deprecation", op, sunsetExtension)
		}
		rows = append(rows, fmt.Sprintf("externalapi.%sOperation: {Deprecated: %s, Sunset: %s}", op.Name(), dayLiteral(deprecated), dayLiteral(sunset)))
	}
	return rows, nil
}

// dayLiteral is the Go expression of a day, a call of server.Day: the generated file imports no
// package for it, so a table with no deprecated operation compiles.
func dayLiteral(day time.Time) string {
	return fmt.Sprintf("Day(%d, %d, %d)", day.Year(), int(day.Month()), day.Day())
}
