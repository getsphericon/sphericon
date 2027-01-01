// Package idempotencykeys owns the Idempotency-Keys of the external API (ADR 0222): the key a token
// sent with a request that creates or acts, a hash of the request, and the answer the first
// request got, kept 24 hours so a repeat is answered the same and does nothing more. The key is the
// token's own, so two tokens may use the same value. The keys of an API token and of an
// Organization token (ADR 0412) are kept in tables of their own, so the two never share one even
// with the same token id. The package knows no HTTP: the driver that serves the API begins a
// request, completes it with the answer or abandons it.
package idempotencykeys

import (
	"context"
	"log/slog"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/idempotencykey"
	"github.com/getsphericon/sphericon/ent/organizationidempotencykey"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/idempotencykeysbounds"
	"github.com/getsphericon/sphericon/internal/kernel/drain"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/operation"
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
	db.Fault("organizationidempotencykey_organization_token_id_key",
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
	ent *scoped.Unscoped
	now func() time.Time
}

// New builds the module over the Instance clock.
func New(unscoped *scoped.Unscoped, now func() time.Time) *Module {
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
//
// req.TokenID is an API token of the Workspace of s; an Organization token's request is
// RunOfOrganization's.
func (m *Module) Run(ctx context.Context, s *scoped.Scoped, req Request, run func(context.Context) (Answer, bool)) (Outcome, error) {
	// The row's id is the operation's (ADR 0245), which the writes of a Workspace find their own by.
	return m.once(ctx, workspaceKeys{s: s, tokenID: req.TokenID}, req, func(ctx context.Context, id int64) (Answer, bool) {
		return run(operation.With(ctx, id))
	})
}

// RunOfOrganization is Run for a request of an Organization token, whose id req.TokenID is. Its
// row is the operation too (ADR 0245), named apart (operation.WithOrganization): the ids of its table
// are another sequence.
func (m *Module) RunOfOrganization(ctx context.Context, req Request, run func(context.Context) (Answer, bool)) (Outcome, error) {
	return m.once(ctx, organizationKeys{ent: m.ent, tokenID: req.TokenID}, req, func(ctx context.Context, id int64) (Answer, bool) {
		return run(operation.WithOrganization(ctx, id))
	})
}

func (m *Module) once(ctx context.Context, k keys, req Request, run func(context.Context, int64) (Answer, bool)) (Outcome, error) {
	row, stored, err := m.begin(ctx, k, req)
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
			if err := k.abandon(settle, row); err != nil {
				slog.WarnContext(ctx, "could not free an idempotency key", "error", err)
			}
		}
	}()
	answer, keep := run(ctx, row.id)
	if keep {
		if err := k.complete(settle, row, answer, m.now()); err != nil {
			// The request is done and answered, and its answer is lost. The row stays: it lapses, and the
			// retry that takes it over keeps its id, so the operation finds what this attempt made
			// instead of making it again (ADR 0245).
			slog.WarnContext(ctx, "could not keep the answer of an idempotency key", "error", err)
		}
		kept = true
	}
	return Outcome{Answer: answer}, nil
}

// attempt is the row an attempt holds and the generation it began with.
type attempt struct {
	id         int64
	generation int
}

// held is a kept key as a later request with it finds it.
type held struct {
	attempt

	hash   string
	answer *Answer
}

// keys are the rows of one token's keys: the Workspace's table for an API token, the
// Organization's for an Organization token. Each method is one statement.
type keys interface {
	// forget deletes the key's row made at or before before.
	forget(ctx context.Context, key string, before time.Time) error
	// claim inserts the key's row, or nothing when there is one (db.Inserted).
	claim(ctx context.Context, req Request, now time.Time) (int64, error)
	find(ctx context.Context, key string) (held, error)
	// takeOver raises the generation of an unfinished row leased at or before lapsed.
	takeOver(ctx context.Context, a attempt, lapsed, now time.Time) (int, error)
	// complete keeps answer under the key of an unfinished row, at now. A newer generation's row is
	// not touched.
	complete(ctx context.Context, a attempt, answer Answer, now time.Time) error
	abandon(ctx context.Context, a attempt) error
}

// begin claims the key for the request. It answers nil and the attempt's row when the request is the
// first one with the key (or has taken a lapsed one over), and the stored Answer when the key's first
// request finished with the same request.
func (m *Module) begin(ctx context.Context, k keys, req Request) (attempt, *Answer, error) {
	if err := validation.HeaderLength(fieldname.IdempotencyKey, req.Key, idempotencykeysbounds.IdempotencyKeyMinLength, idempotencykeysbounds.IdempotencyKeyMaxLength); err != nil {
		return attempt{}, nil, err
	}
	now := m.now()
	// A key past its lifetime is forgotten.
	if err := k.forget(ctx, req.Key, now.Add(-Lifetime)); err != nil {
		return attempt{}, nil, err
	}
	id, err := k.claim(ctx, req, now)
	inserted, err := db.Inserted(err)
	if err != nil {
		return attempt{}, nil, err
	}
	if inserted {
		return attempt{id: id, generation: 1}, nil, nil
	}
	row, err := k.find(ctx, req.Key)
	if ent.IsNotFound(err) {
		// The holder went between the claim and the read: the key is free again.
		return attempt{}, nil, ErrInUse
	}
	if err != nil {
		return attempt{}, nil, err
	}
	switch {
	case row.hash != req.Hash:
		return attempt{}, nil, ErrReused
	case row.answer != nil:
		return attempt{}, row.answer, nil
	}
	// A claim whose request is gone is taken over in place: the row keeps its id, and its generation
	// rises, so the attempt that lost the lease settles nothing of this one's.
	n, err := k.takeOver(ctx, row.attempt, now.Add(-Lease), now)
	if err != nil {
		return attempt{}, nil, err
	}
	if n == 0 {
		return attempt{}, nil, ErrInUse
	}
	return attempt{id: row.id, generation: row.generation + 1}, nil, nil
}

// MadeWorkspace is the Workspace the request of the Organization key row id already made, or nil.
// It holds the row until the transaction of unscoped ends, so two attempts of one key take turns
// and the second finds what the first made (ADR 0245).
func (m *Module) MadeWorkspace(ctx context.Context, unscoped *scoped.Unscoped, id int64) (*int64, error) {
	row, err := unscoped.OrganizationIdempotencyKey.Query().Where(organizationidempotencykey.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, err
	}
	return row.MadeWorkspaceID, nil
}

// KeepWorkspace records, in the transaction that made it, the Workspace the request of the key row
// id made.
func (m *Module) KeepWorkspace(ctx context.Context, unscoped *scoped.Unscoped, id, workspaceID int64) error {
	return unscoped.OrganizationIdempotencyKey.UpdateOneID(id).SetMadeWorkspaceID(workspaceID).Exec(ctx)
}

// MadeInvitations is what the request of the Organization key row id already invited, as
// KeepInvitations stored it, or nil.
func (m *Module) MadeInvitations(ctx context.Context, unscoped *scoped.Unscoped, id int64) ([]byte, error) {
	row, err := unscoped.OrganizationIdempotencyKey.Query().Where(organizationidempotencykey.ID(id)).ForUpdate().Only(ctx)
	if err != nil {
		return nil, err
	}
	return row.MadeInvitations, nil
}

// KeepInvitations stores what the request of the Organization key row id invited, on the
// transaction that did.
func (m *Module) KeepInvitations(ctx context.Context, unscoped *scoped.Unscoped, id int64, made []byte) error {
	return unscoped.OrganizationIdempotencyKey.UpdateOneID(id).SetMadeInvitations(made).Exec(ctx)
}

// Prune deletes the keys older than Lifetime, drain.Size rows per DELETE, across every Workspace
// and Organization,
// and returns how many went. A key is forgotten at its lifetime whether or not it is pruned; this
// only frees the storage.
func (m *Module) Prune(ctx context.Context) (int, error) {
	before := m.now().Add(-Lifetime)
	old := db.BatchBy(drain.Size, idempotencykey.FieldCreatedAt, idempotencykey.CreatedAtLT(before))
	ofWorkspaces, err := drain.Batches(drain.Size, func() (int, error) {
		return m.ent.IdempotencyKey.Delete().Where(old).Exec(ctx)
	})
	if err != nil {
		return ofWorkspaces, err
	}
	oldOfOrganizations := db.BatchBy(drain.Size, organizationidempotencykey.FieldCreatedAt, organizationidempotencykey.CreatedAtLT(before))
	ofOrganizations, err := drain.Batches(drain.Size, func() (int, error) {
		return m.ent.OrganizationIdempotencyKey.Delete().Where(oldOfOrganizations).Exec(ctx)
	})
	return ofWorkspaces + ofOrganizations, err
}
