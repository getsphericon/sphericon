package problem

import (
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/problem/response"
)

func fieldProblems(fields []response.FieldFailure) []siteapi.FieldProblem {
	var problems []siteapi.FieldProblem
	for _, field := range fields {
		problems = append(problems, siteapi.FieldProblem{Pointer: field.Path.Pointer(), Code: mapper.Code(field.Code), Detail: field.Detail})
	}
	return problems
}
