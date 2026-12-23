package testhelper

import (
	"context"
	"encoding/json/jsontext"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	collectapi "github.com/getsphericon/sphericon/gen/collect"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
)

// statusProblem is the error a surface's client returns for a refused or failed call: the
// contract's Problem with the status it came with (each surface's *ProblemDetailsStatusCodeWithHeaders).
type statusProblem[P any] interface {
	error
	GetStatusCode() int
	GetResponse() P
}

// refusal is the problem err carries, checked to have come with status. msgAndArgs, as testify
// takes them, say what the refusal is.
func refusal[P any, E statusProblem[P]](tb testing.TB, err error, status int, msgAndArgs ...any) P {
	tb.Helper()
	var refused E
	require.ErrorAs(tb, err, &refused, msgAndArgs...)
	require.Equal(tb, status, refused.GetStatusCode(), msgAndArgs...)
	return refused.GetResponse()
}

// SiteRefusal reads the console validation result and checks the HTTP status.
func SiteRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) siteapi.SiteError {
	tb.Helper()
	return refusal[siteapi.SiteError, *siteapi.SiteErrorStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// SiteMessage reads the response's general refusal or the first field message in name order.
func SiteMessage(body siteapi.SiteError) string {
	if message, ok := body.Form.Get(); ok {
		return message
	}
	names := slices.Sorted(maps.Keys(body.Fields))
	if len(names) > 0 {
		return body.Fields[names[0]]
	}
	return ""
}

// ExternalRefusal is the problem an /api call was refused with, checked to have come with status.
func ExternalRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) externalapi.ProblemDetails {
	tb.Helper()
	return refusal[externalapi.ProblemDetails, *externalapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// CollectRefusal is the problem a /collect call was refused with, checked to have come with status.
func CollectRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) collectapi.ProblemDetails {
	tb.Helper()
	return refusal[collectapi.ProblemDetails, *collectapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// StaffRefusal is the problem a core Staff call was refused with, checked to have come with status.
func StaffRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) staffapi.ProblemDetails {
	tb.Helper()
	return refusal[staffapi.ProblemDetails, *staffapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// StaffeeRefusal is the problem a call of the Staff console's Enterprise sections was refused
// with, checked to have come with status.
func StaffeeRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) staffeeapi.ProblemDetails {
	tb.Helper()
	return refusal[staffeeapi.ProblemDetails, *staffeeapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// ServiceRefusal is the problem a service endpoint call was refused with, checked to have come
// with status.
func ServiceRefusal(tb testing.TB, err error, status int, msgAndArgs ...any) serviceapi.ProblemDetails {
	tb.Helper()
	return refusal[serviceapi.ProblemDetails, *serviceapi.ProblemDetailsStatusCodeWithHeaders](tb, err, status, msgAndArgs...)
}

// FieldDetails is the field errors of a refused request, the details by the JSON Pointer of the
// field they are about (`/content/subject`, `/entries/1/name`), for a test that checks where a
// refusal is placed: errs is any surface's problem's `errors`.
func FieldDetails[F any, P interface {
	*F
	GetPointer() string
	GetDetail() string
}](errs []F) map[string][]string {
	details := map[string][]string{}
	for i := range errs {
		field := P(&errs[i])
		details[field.GetPointer()] = append(details[field.GetPointer()], field.GetDetail())
	}
	return details
}

// FieldPointer is the JSON Pointer of a field a test names the way a form does (`entries[1].name`,
// `steps.steps[1].doc[0]`), for a table whose rows name their field by suffix.
func FieldPointer(name string) string {
	var pointer jsontext.Pointer
	for part := range strings.SplitSeq(name, ".") {
		key, indexes, _ := strings.Cut(part, "[")
		if key != "" {
			pointer = pointer.AppendToken(key)
		}
		for index := range strings.SplitSeq(strings.TrimSuffix(indexes, "]"), "][") {
			if index != "" {
				pointer = pointer.AppendToken(index)
			}
		}
	}
	return string(pointer)
}

// RecordEvents sends req to POST /events and returns, as the error that Event alone would have been
// refused with, the problem of the first failed item (a request refused as a whole is that error
// already): a test of one Event reads its refusal the way it reads any other.
func RecordEvents(ctx context.Context, c *externalapi.Client, req *externalapi.RecordEventsInput) error {
	// test writes: each caller asserts its refusal, or the Event and Order it records
	res, err := c.EventsCreate(ctx, req, externalapi.EventsCreateParams{})
	if err != nil {
		return err
	}
	for i := range res.Results {
		if failure, ok := res.Results[i].Error.Get(); ok {
			return &externalapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: int(failure.Status.Or(0)), Response: failure}
		}
	}
	return nil
}

// CollectEvents sends req to POST /collect/events as a tracker does, sent now and each Event with an id
// of its own when it names none, and returns the problem of the first failed item as RecordEvents does.
func CollectEvents(ctx context.Context, c *collectapi.Client, req *collectapi.CollectEventsInput) error {
	sent := *req
	sent.SentAt = collectapi.Timestamp(time.Now())
	sent.Events = lo.Map(req.Events, func(e collectapi.CollectEventInput, _ int) collectapi.CollectEventInput {
		e.ClientEventID = lo.CoalesceOrEmpty(e.ClientEventID, collectapi.ClientEventID(uuid.NewString()))
		return e
	})
	// test writes: each caller asserts its refusal, or the Event it records
	res, err := c.CollectEventsCreate(ctx, &sent)
	if err != nil {
		return err
	}
	for i := range res.Results {
		if failure, ok := res.Results[i].Error.Get(); ok {
			return &collectapi.ProblemDetailsStatusCodeWithHeaders{StatusCode: int(failure.Status.Or(0)), Response: failure}
		}
	}
	return nil
}
