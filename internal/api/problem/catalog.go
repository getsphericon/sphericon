package problem

import (
	"net/http"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// The error catalog (ADR 0222) has one declaration and one table.
//
// The declaration is the contract's ProblemCode enum (typespec/common/errors.tsp): every code, with
// its description, which `mise run generate` copies into validation.Code. A code a module's refusal
// carries is set where the sentinel is declared (validation.Conflict(...).Coded(validation.CodeX));
// the problem then answers with it as it is.
//
// The table below is for every answer that names no code: the status decides it, so no problem
// leaves without one (Body fills it). To add a code, add the enum member and regenerate; add a row
// here only when a status that had no code of its own, or a new status, needs one.
var statusCodes = map[int]validation.Code{
	http.StatusBadRequest:            validation.CodeInvalidRequest,
	http.StatusUnauthorized:          validation.CodeUnauthorized,
	http.StatusPaymentRequired:       validation.CodeLicenseRequired,
	http.StatusForbidden:             validation.CodeForbidden,
	http.StatusNotFound:              validation.CodeNotFound,
	http.StatusConflict:              validation.CodeInvalidState,
	http.StatusPreconditionFailed:    validation.CodeRevisionChanged,
	http.StatusGone:                  validation.CodeGone,
	http.StatusRequestEntityTooLarge: validation.CodePayloadTooLarge,
	http.StatusPreconditionRequired:  validation.CodeInputRequired,
	http.StatusTooManyRequests:       validation.CodeRateLimited,
	http.StatusInternalServerError:   validation.CodeInternalError,
	http.StatusServiceUnavailable:    validation.CodeUnavailable,
}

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
