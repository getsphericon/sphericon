package response

import (
	"net/http"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The error catalog (ADR 0222) has one declaration and one table.
//
// The declaration is the external contract's ProblemCode enum (typespec/external/transport/errors.tsp): every code, with
// its description, which `mise run generate` copies into validation.Code. A code a module's refusal
// carries is set where the sentinel is declared (validation.Conflict(...).Coded(validation.CodeX));
// the problem then answers with it as it is.
//
// The statuses are in the contract too: each code's `@status`, and the generic code of a status
// (`@generic`), which `mise run generate` writes as statusCodes (status_gen.go). A status
// that names no code of its own is answered with the generic code of its class (StatusCode), so no
// problem leaves without one (Body fills it). To add a code, add the enum member with its
// `@status` and regenerate; make it generic only when a status that had no code of its own, or a
// new status, needs one.

// StatusCode is the generic code of an answer with status: its own row of the table, otherwise the
// generic code of its class (an input the server refuses, or a fault of its own).
func StatusCode(status int) validation.Code {
	if code, ok := statusCodes[status]; ok {
		return code
	}
	if status >= http.StatusInternalServerError {
		return validation.CodeInternalError
	}
	return validation.CodeInvalidRequest
}
