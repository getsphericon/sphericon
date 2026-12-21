package response

import (
	"net/http"

	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// typespec/core/refusals.tsp declares validation.Code and the generic code of
// each status. A module may supply a more specific reason with RefusalError.Coded.
// Each surface decides which of those reasons its clients can act on.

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
