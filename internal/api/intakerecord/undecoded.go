package intakerecord

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"

	"github.com/ogen-go/ogen/ogenerrors"

	"github.com/getsphericon/sphericon/internal/api/problem/response"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/infra/trackingattempts"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// Undecoded records the call ogen could not decode: ogen hands that failure to the surface's
// NewError before the middleware would see the request. Its Events are counted as refused, and it
// is stored as rejected, with detail, the problem's, as the reason of a body that is JSON. Any other
// err is the middleware's to record.
func (rec Recorder) Undecoded(ctx context.Context, err error, detail string) {
	decode, ok := errors.AsType[*ogenerrors.DecodeRequestError](err)
	if !ok {
		return
	}
	op, ok := operations[decode.Name]
	req := response.Request(ctx)
	if !ok || req == nil {
		return
	}
	s := op.scoped(ctx)
	if s == nil {
		return
	}
	// ogen puts the body it read back on the request it was handed. A layer between
	// response.Middleware and ogen that copies the request (the API version header of /api) keeps
	// that from this one, whose body is then read to its end: the call is stored without its items,
	// and they are counted from the body read again.
	raw := readAll(req.Body)
	whole := raw
	if len(whole) == 0 {
		whole = readAgain(req.Body)
	}
	eventintake.Unread(ctx, op.entry, eventsIn(whole))
	r, items := rec.request(decode.Name, raw, req)
	reason := UndecodedReason(ctx, raw, err, detail)
	if _, writeErr := r.Begin(ctx, s, items, trackingattempts.Result{Outcome: trackingattempts.OutcomeRejected, Reason: reason}); writeErr != nil {
		slog.WarnContext(ctx, "could not store rejected tracking request", "request_id", r.ID, "error", writeErr)
	}
}

// UndecodedReason is why the body raw was not decoded, as Live Events says it. A body that is no
// JSON has one reason. Of one that is, an English Instance says the problem's detail, and any other
// each refused property with the catalog's words for its failure, or the catalog's words for the
// whole body when the failure names no property: the decoder's own are English.
func UndecodedReason(ctx context.Context, raw []byte, err error, detail string) string {
	undecoded := i18n.T(i18n.ErrorsLiveRequestUndecoded, nil)
	if !json.Valid(raw) {
		return undecoded
	}
	if i18n.Instance() == i18n.English {
		return cmp.Or(detail, undecoded)
	}
	if reason, ok := response.DecodeReason(ctx, i18n.Instance(), err); ok {
		return reason
	}
	return undecoded
}

// ReadBody is a body the server has read whole, to hand on as the request's: it can be read again,
// so Undecoded can count its Events after a decoder consumed it.
func ReadBody(raw []byte) io.ReadCloser { return readBody{bytes.NewReader(raw)} }

type readBody struct{ *bytes.Reader }

func (readBody) Close() error { return nil }

// readAll is what is left of body; nothing of a body that fails.
func readAll(body io.Reader) []byte {
	if body == nil {
		return nil
	}
	raw, err := io.ReadAll(body)
	if err != nil {
		return nil
	}
	return raw
}

// readAgain is the whole of a body that can be read again (ReadBody), nothing of any other.
func readAgain(body io.Reader) []byte {
	seeker, ok := body.(io.ReadSeeker)
	if !ok {
		return nil
	}
	if _, err := seeker.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	return readAll(seeker)
}
