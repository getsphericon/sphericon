package validation

import (
	"errors"

	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// ErrUnknownAPIVersion is a version the API does not serve, named by a request or pinned by a
// credential.
var ErrUnknownAPIVersion = Refuse("api version: the version is not one the API serves",
	i18n.ErrorsUnknownApiVersion).Coded(CodeUnknownApiVersion)

// UnknownAPIVersion turns the error of apiversion.Begin or apiversion.Pin into the refusal the
// request gets: apiversion.ErrUnknown becomes ErrUnknownAPIVersion, any other error becomes an invalid value (ErrPatternMismatch).
func UnknownAPIVersion(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, apiversion.ErrUnknown):
		return ErrUnknownAPIVersion
	}
	return PatternRefusal("")
}
