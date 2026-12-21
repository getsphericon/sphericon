package response

import (
	"errors"
	"net/http"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/openapi"
	"github.com/ogen-go/ogen/validate"

	"github.com/getsphericon/sphericon/internal/kernel/etag"
)

// ifMatch is the request header of a conditional write (ADR 0222).
const ifMatch = "If-Match"

// missingIfMatch reports whether err is ogen's refusal of a request that lacks the If-Match header
// its operation declares required. Any operation that declares the header gets the 428 with no
// code of its own.
func missingIfMatch(err error) bool {
	param, ok := errors.AsType[*ogenerrors.DecodeParamError](err)
	if !ok || param.In != openapi.LocationHeader || param.Name != ifMatch {
		return false
	}
	missing, ok := errors.AsType[*validate.Error](param.Err)
	if !ok {
		return false
	}
	for _, field := range missing.Fields {
		if field.Name == ifMatch && errors.Is(field.Error, validate.ErrFieldRequired) {
			return true
		}
	}
	return false
}

// RevisionOf is the Revision the If-Match header ifMatch names: the ETag of a read the API answered,
// the Revision in double quotes (`"3"`). A value that is no such ETag (a weak one, a list, `*`)
// names no Revision and is refused.
func RevisionOf(ifMatch string) (int64, error) {
	revision, ok := etag.Revision(ifMatch)
	if !ok {
		return 0, &Error{
			Status: http.StatusBadRequest,
			Detail: `If-Match is not an ETag of this API: send the ETag of the resource as you read it, such as "3"`,
		}
	}
	return revision, nil
}
