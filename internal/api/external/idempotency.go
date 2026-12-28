package external

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"maps"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/ogen-go/ogen/ogenerrors"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
	externalproblem "github.com/getsphericon/sphericon/internal/api/problem/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/idempotencykeys"
	"github.com/getsphericon/sphericon/internal/kernel/retryable"
)

// idempotencyHeader is the request header of a key (ADR 0222, the IETF httpapi draft). A replay
// answers with replayedHeader, as Stripe's API does, so a client tells it from a first answer.
const (
	idempotencyHeader = "Idempotency-Key"
	replayedHeader    = "Idempotent-Replayed"
)

// keptHeaders are the headers of the first answer a replay gives again: what a client reads of it.
var keptHeaders = []string{"Content-Type", "Location", "ETag"}

// Idempotency answers a request that carries an Idempotency-Key the way the first request with
// that key was answered (ADR 0222), for the operations the contract gives one (idempotent): the
// status and body are stored under the key for 24 hours, scoped to the token that sent it (an API token or an Organization token), with a hash of the request. The
// same key with another request is `422`, and a repeat while the first request still runs is `409`.
// It sits in front of the contract's server, so it works for every operation the same way and a
// handler knows nothing of it; it authenticates the token itself, as the server would (the token is
// authenticated once: the server finds the answer in the context), so a request that fails there is
// answered as the server answers it and holds no key.
//
// An answer of the server's own failure (5xx), of the rate limit (429) or of a Hold, or a batch's
// answer with an item that failed with a 5xx, is not kept: the key is freed, and the client's retry
// runs the request again.
type Idempotency struct {
	Server   *externalapi.Server
	Security Security
	Keys     *idempotencykeys.Module
}

// Handler wraps next, the contract's server.
func (i Idempotency) Handler(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		values, carried := r.Header[http.CanonicalHeaderKey(idempotencyHeader)]
		if r.Method != http.MethodPost || !carried {
			next.ServeHTTP(w, r)
			return
		}
		route, found := i.Server.FindPath(r.Method, r.URL)
		if !found {
			next.ServeHTTP(w, r)
			return
		}
		op := route.Name()
		if _, takes := idempotent[op]; !takes {
			next.ServeHTTP(w, r)
			return
		}
		token, bearer := bearerToken(r.Header)
		if !bearer {
			next.ServeHTTP(w, r)
			return
		}
		ctx, err := i.Security.HandleBearerAuth(r.Context(), op, externalapi.BearerAuth{Token: token})
		if err != nil {
			// As the server wraps what its security handler refuses with (ogen), so the answer is its own.
			refused := &ogenerrors.SecurityError{Security: "BearerAuth", Err: err}
			refused.Name = op
			err = refused
			externalproblem.ErrorHandler(r.Context(), w, r, err)
			return
		}
		r = r.WithContext(ctx)
		i.serve(w, r, next, op, values)
	})
}

func (i Idempotency) serve(w http.ResponseWriter, r *http.Request, next http.Handler, op externalapi.OperationName, values []string) {
	ctx := r.Context()
	body, err := io.ReadAll(r.Body)
	if err != nil {
		externalproblem.ErrorHandler(ctx, w, r, err)
		return
	}
	r.Body = io.NopCloser(bytes.NewReader(body))

	key := ""
	if len(values) == 1 {
		key = values[0]
	}
	req := idempotencykeys.Request{Key: key, Hash: RequestHash(op, r, body)}
	run := func(ctx context.Context) (idempotencykeys.Answer, bool) {
		ctx, retryable := retryable.WithRecorder(ctx)
		var written bytes.Buffer
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		ww.Tee(&written)
		next.ServeHTTP(ww, r.WithContext(ctx))
		answer, keep := answerOf(ww, written.Bytes())
		return answer, keep && !retryable.Load()
	}
	var outcome idempotencykeys.Outcome
	if token := auth.GetOrganizationTokenAuth(ctx); token != nil {
		req.TokenID = token.TokenID
		outcome, err = i.Keys.RunOfOrganization(ctx, req, run)
	} else {
		req.TokenID = auth.GetTokenAuth(ctx).TokenID
		outcome, err = i.Keys.Run(ctx, auth.TokenScoped(ctx), req, run)
	}
	if err != nil {
		externalproblem.ErrorHandler(ctx, w, r, err)
		return
	}
	if outcome.Replayed {
		replay(w, outcome.Answer)
	}
}

// RequestHash is what a key stands for: the operation, the address (its path parameters and query)
// and the body, byte for byte.
func RequestHash(op externalapi.OperationName, r *http.Request, body []byte) string {
	h := sha256.New()
	for _, part := range []string{op, r.URL.Path, r.URL.RawQuery} {
		h.Write([]byte(part))
		h.Write([]byte{0})
	}
	h.Write(body)
	return hex.EncodeToString(h.Sum(nil))
}

// replay writes the answer of the first request again.
func replay(w http.ResponseWriter, a idempotencykeys.Answer) {
	maps.Copy(w.Header(), a.Headers)
	w.Header().Set(replayedHeader, "true")
	w.WriteHeader(a.Status)
	_, _ = w.Write(a.Body)
}

// answerOf is what the request answered, and whether to keep it: an answer of the server's own
// failure (5xx) or of the rate limit (429) is not, so the client's retry runs the request again.
func answerOf(ww middleware.WrapResponseWriter, body []byte) (idempotencykeys.Answer, bool) {
	status := ww.Status()
	if status == 0 {
		status = http.StatusOK
	}
	headers := map[string][]string{}
	for _, name := range keptHeaders {
		if v := ww.Header().Values(name); len(v) > 0 {
			headers[http.CanonicalHeaderKey(name)] = v
		}
	}
	keep := status < http.StatusInternalServerError && status != http.StatusTooManyRequests
	return idempotencykeys.Answer{Status: status, Headers: headers, Body: body}, keep
}

// bearerToken is the token of the request's Bearer credential, found as the server finds it
// (ogen's findAuthorization, which it does not export): the scheme in any case, from any
// Authorization header. A credential the server accepts is never let past the key.
func bearerToken(h http.Header) (string, bool) {
	for _, v := range h.Values("Authorization") {
		scheme, token, ok := strings.Cut(v, " ")
		if ok && strings.EqualFold(scheme, "Bearer") {
			return token, true
		}
	}
	return "", false
}
