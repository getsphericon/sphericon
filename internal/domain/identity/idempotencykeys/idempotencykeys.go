// Package idempotencykeys owns the Idempotency-Keys of the external API (ADR 0222): the key an API
// token sent with a request that creates or acts, a hash of the request, and the answer the first
// request got, kept 24 hours so a repeat is answered the same and does nothing more. The key is the
// token's own, so two tokens may use the same value. The package knows no HTTP: the driver that
// serves the API begins a request, completes it with the answer or abandons it.
package idempotencykeys

import (
	"context"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// Lifetime is how long a key is kept: a key older than this is forgotten, and a request that sends
// it is a first request again.
const Lifetime = 24 * time.Hour

// Lease is how long the first request of a key may run before a repeat takes the key over. It
// outlasts the server's request timeout, so a key whose request is gone (the process stopped) frees
// itself and a retry is not stuck for 24 hours behind it.
const Lease = time.Minute

var (
	// ErrReused: the key was used for another request: another operation or another body.
	ErrReused = validation.Unprocessable("idempotency keys: the key was used for a different request", i18n.ErrorsIdempotencyKeyReused).
			Coded(validation.CodeIdempotencyKeyReused)
	// ErrInUse: the first request with this key is still running.
	ErrInUse = validation.Conflict("idempotency keys: a request with this key is still running", i18n.ErrorsIdempotencyKeyInUse).
			Coded(validation.CodeIdempotencyKeyInUse)
)

var _ = db.Declare(
	db.Fault("idempotencykey_workspace_id_api_token_id_key",
		"a key is claimed with ON CONFLICT DO NOTHING, and the row that holds it is judged"),
)

// Request is one request that carries a key: the token it came with, the key, and the hash of what
// it asks for (the operation and the body).
type Request struct {
	TokenID int64
	Key     string
	Hash    string
}

// Answer is what the first request of a key answered: its status, the headers a client reads and
// its body.
type Answer struct {
	Status  int
	Headers map[string][]string
	Body    []byte
}

// Module keeps the keys.
type Module struct {
	ent *ent.Unscoped
	now func() time.Time
}

// New builds the module over the Instance clock.
func New(unscoped *ent.Unscoped, now func() time.Time) *Module {
	if now == nil {
		panic("idempotencykeys: the Instance clock is required")
	}
	return &Module{ent: unscoped, now: now}
}

// Outcome is how a request with a key ended: the answer it gets and whether it is the first
// request's, kept and given again.
type Outcome struct {
	Answer   Answer
	Replayed bool
}

// Run is the request with its key (ADR 0222), once: the first request with a key runs, and its
// answer, when run says it is worth keeping, is stored under the key for the repeats. run does the
// request and returns the answer it gave, and whether to keep it: an answer of the server's own
// failure is not kept, so the client's retry runs the request again.
//
// A repeat of a key whose first request finished with the same request is Replayed: run is not
// called, and the stored answer is the Outcome's. A key kept for another request is ErrReused; a
// key whose first request still runs is ErrInUse. A key outside the contract's length is refused as any
// length is (validation.ErrTooShort, validation.ErrTooLong).
//
// Only the attempt that holds the key's current generation settles it (ADR 0245): a request that
// outlived its lease and was taken over completes and abandons nothing of the newer attempt's.
func (m *Module) Run(ctx context.Context, s *ent.Scoped, req Request, run func(context.Context) (Answer, bool)) (Outcome, error) {
	row, stored, err := m.begin(ctx, s, req)
	if err != nil {
		return Outcome{}, err
	}
	if stored != nil {
		return Outcome{Answer: *stored, Replayed: true}, nil
	}

	// The client may leave before the request finishes; the key is settled all the same, and freed
	// when the request has nothing to keep, or panics.
	settle := context.WithoutCancel(ctx)
	kept := false
	defer func() {
		if !kept {
			if err := m.abandon(settle, s, row); err != nil {
				slog.WarnContext(ctx, "could not free an idempotency key", "error", err)
			}
		}
	}()
	answer, keep := run(withOperation(ctx, row.id))
	if !keep {
		return Outcome{Answer: answer}, nil
	}
	if err := m.complete(settle, s, row, answer); err != nil {
		// The request is done and answered, and its answer is lost. The row stays: it lapses, and the
		// retry that takes it over keeps its id, so the operation finds what this attempt made
		// instead of making it again (ADR 0245).
		slog.WarnContext(ctx, "could not keep the answer of an idempotency key", "error", err)
		kept = true
		return Outcome{Answer: answer}, nil
	}
	kept = true
	return Outcome{Answer: answer}, nil
}

type operationContext struct{}

func withOperation(ctx context.Context, id int64) context.Context {
	return context.WithValue(ctx, operationContext{}, id)
}

// OperationOf is the id of the key row the request runs under (ADR 0245), when run by Run: stable
// for the key's life, whichever attempt holds it, so an effect keyed by it is made once.
func OperationOf(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(operationContext{}).(int64)
	return id, ok
}

// attempt is the row an attempt holds and the generation it began with.
type attempt struct {
	id         int64
	generation int
}

// begin claims the key for the request. It answers nil and the attempt's row when the request is the
// first one with the key (or has taken a lapsed one over), and the stored Answer when the key's first
// request finished with the same request.
func (m *Module) begin(ctx context.Context, s *ent.Scoped, req Request) (attempt, *Answer, error) {
	if err := validation.HeaderLength(fieldname.IdempotencyKey, req.Key, bounds.IdempotencyKeyMinLength, bounds.IdempotencyKeyMaxLength); err != nil {
		return attempt{}, nil, err
	}
	now := m.now()
	// A key past its lifetime is forgotten.
	if _, err := s.IdempotencyKey().Delete().Where(
		idempotencykey.APITokenID(req.TokenID), idempotencykey.Key(req.Key),
		idempotencykey.CreatedAtLTE(now.Add(-Lifetime)),
	).Exec(ctx); err != nil {
		return attempt{}, nil, err
	}
	id, err := s.IdempotencyKey().Create().
		SetAPITokenID(req.TokenID).
		SetKey(req.Key).
		SetRequestHash(req.Hash).
		SetCreatedAt(now).
		SetLeasedAt(now).
		OnConflictColumns(idempotencykey.FieldWorkspaceID, idempotencykey.FieldAPITokenID, idempotencykey.FieldKey).
		DoNothing().
		ID(ctx)
	inserted, err := db.Inserted(err)
	if err != nil {
		return attempt{}, nil, err
	}
	if inserted {
		return attempt{id: id, generation: 1}, nil, nil
	}
	held, err := s.IdempotencyKey().Query().
		Where(idempotencykey.APITokenID(req.TokenID), idempotencykey.Key(req.Key)).
		Only(ctx)
	if ent.IsNotFound(err) {
		// The holder went between the claim and the read: the key is free again.
		return attempt{}, nil, ErrInUse
	}
	if err != nil {
		return attempt{}, nil, err
	}
	switch {
	case held.RequestHash != req.Hash:
		return attempt{}, nil, ErrReused
	case held.CompletedAt != nil:
		return attempt{}, &Answer{Status: *held.ResponseStatus, Headers: held.ResponseHeaders, Body: held.ResponseBody}, nil
	}
	// A claim whose request is gone is taken over in place: the row keeps its id, and its generation
	// rises, so the attempt that lost the lease settles nothing of this one's.
	n, err := s.IdempotencyKey().Update().
		Where(idempotencykey.ID(held.ID), idempotencykey.Generation(held.Generation),
			idempotencykey.CompletedAtIsNil(), idempotencykey.LeasedAtLTE(now.Add(-Lease))).
		AddGeneration(1).
		SetLeasedAt(now).
		Save(ctx)
	if err != nil {
		return attempt{}, nil, err
	}
	if n == 0 {
		return attempt{}, nil, ErrInUse
	}
	return attempt{id: held.ID, generation: held.Generation + 1}, nil, nil
}

// complete keeps the answer of the attempt's request under its key, for a repeat to get. A newer
// generation's row is not touched.
func (m *Module) complete(ctx context.Context, s *ent.Scoped, a attempt, answer Answer) error {
	return lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		n, err := s.IdempotencyKey().Update().
			Where(idempotencykey.ID(a.id), idempotencykey.Generation(a.generation), idempotencykey.CompletedAtIsNil()).
			SetCompletedAt(m.now()).
			SetResponseStatus(answer.Status).
			SetResponseHeaders(answer.Headers).
			SetResponseBody(answer.Body).
			Save(ctx)
		return n > 0, err
	})
}

// abandon frees the key of an attempt that has no answer to keep (the server failed): the client's
// retry runs again. A newer generation's row stays.
func (m *Module) abandon(ctx context.Context, s *ent.Scoped, a attempt) error {
	_, err := s.IdempotencyKey().Delete().
		Where(idempotencykey.ID(a.id), idempotencykey.Generation(a.generation), idempotencykey.CompletedAtIsNil()).
		Exec(ctx)
	return err
}

// Prune deletes the keys older than Lifetime, drain.Size rows per DELETE, across every Workspace,
// and returns how many went. A key is forgotten at its lifetime whether or not it is pruned; this
// only frees the storage.
func (m *Module) Prune(ctx context.Context) (int, error) {
	old := db.BatchBy(drain.Size, idempotencykey.FieldCreatedAt, idempotencykey.CreatedAtLT(m.now().Add(-Lifetime)))
	return drain.Batches(drain.Size, func() (int, error) {
		return m.ent.IdempotencyKey.Delete().Where(old).Exec(ctx)
	})
}
