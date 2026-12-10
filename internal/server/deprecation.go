package server

import (
	"fmt"
	"maps"
	"net/http"
	"strconv"
	"time"

	externalapi "github.com/getsphericon/sphericon/gen/external"
)

// Retirement is when a deprecated operation was deprecated and when it goes, each a day written
// YYYY-MM-DD, as the contract's `@sunset` names them (ADR 0222).
type Retirement struct {
	Deprecated, Sunset string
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
		// Both days were checked by the contract and by scopegen; a malformed one is a bug of the table.
		since, err := time.Parse(time.DateOnly, days.Deprecated)
		if err != nil {
			panic(fmt.Sprintf("server: deprecation day of %s: %v", op, err))
		}
		until, err := time.Parse(time.DateOnly, days.Sunset)
		if err != nil {
			panic(fmt.Sprintf("server: sunset day of %s: %v", op, err))
		}
		headers[op] = http.Header{
			"Deprecation": {"@" + strconv.FormatInt(since.Unix(), 10)},
			"Sunset":      {until.UTC().Format(http.TimeFormat)},
		}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if route, ok := srv.FindPath(r.Method, r.URL); ok {
			maps.Copy(w.Header(), headers[route.Name()])
		}
		next.ServeHTTP(w, r)
	})
}
