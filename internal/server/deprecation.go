package server

import (
	"maps"
	"net/http"
	"strconv"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// Retirement is when a deprecated operation was deprecated and when it goes, each the midnight (UTC)
// that opens the day the contract's `@sunset` names (ADR 0222).
type Retirement struct {
	Deprecated, Sunset time.Time
}

// Day is the midnight (UTC) that opens the day, how the generated table writes a day of `@sunset`.
func Day(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

// DeprecationHeaders answers every request of a deprecated external operation, a refused one too,
// with its `Deprecation` (RFC 9745: the day it was deprecated, as `@` and a Unix time) and `Sunset`
// (RFC 8594: the day it goes, as an HTTP-date) headers, so a client's monitoring sees the operation
// is going before it goes. The operation is found by the router of the server it wraps.
func DeprecationHeaders(srv *externalapi.Server, deprecated map[externalapi.OperationName]Retirement, next http.Handler) http.Handler {
	if len(deprecated) == 0 {
		return next
	}
	headers := make(map[externalapi.OperationName]http.Header, len(deprecated))
	for op, days := range deprecated {
		headers[op] = http.Header{
			"Deprecation": {"@" + strconv.FormatInt(days.Deprecated.Unix(), 10)},
			"Sunset":      {days.Sunset.UTC().Format(http.TimeFormat)},
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if route, ok := srv.FindPath(r.Method, r.URL); ok {
			maps.Copy(w.Header(), headers[route.Name()])
		}
		next.ServeHTTP(w, r)
	})
}
