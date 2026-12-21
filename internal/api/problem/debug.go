package problem

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

func renderDebug(d *response.Diagnostics) siteapi.ProblemDebug {
	debug := siteapi.ProblemDebug{Error: d.Error, Method: d.Method, Path: d.Path}
	if d.Stack != "" {
		debug.Stack = siteapi.NewOptString(d.Stack)
	}
	if d.RequestID != "" {
		debug.RequestID = siteapi.NewOptString(d.RequestID)
	}
	return debug
}
