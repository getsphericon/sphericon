// Package joinlinks owns the Join link of a Workspace (ADR 0317): the one shared link that admits
// anyone who follows it as a member. A Workspace has at most one; it is made on demand, ends 30 days
// after, and is revoked or replaced by a new one, which ends the old at once. Its token is sealed
// under the Encryption key so it can be shown again to copy. Joining by it makes a Membership, which
// is internal/domain/identity/users' (it makes or completes a User).
//
// The lookup by token takes the Unscoped: the token is the only handle, so no Workspace is known up
// front (ADR 0017). Everything else takes the Workspace's scope.
package joinlinks

import (
	"context"
	"strconv"
	"time"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// diffReplaced keys the Audit diff of a creation by whether it ended a standing link: no column holds it.
const diffReplaced = "replaced"

// TTL is how long a Join link stays valid after it is made.
const TTL = 30 * 24 * time.Hour

// The unique constraints of the table this package writes (ADR 0106).
var _ = db.Declare(
	db.Fault("joinlink_workspace_id", "Create deletes the Workspace's link in the same transaction before it inserts, under the Workspace's lock (WithinWorkspaceLockTx), so two creates take turns"),
	db.Fault("joinlink_token_hash", "a token is 32 random bytes"),
)

var (
	// ErrJoinLinkNotFound means a token names no Join link that admits anybody: unknown, revoked,
	// replaced, expired, or of a suspended Workspace or one in its deletion window.
	ErrJoinLinkNotFound = validation.NotFound("joinlinks: join link not found or expired", i18n.ErrorsJoinLinkNotFound)
	// ErrNoJoinLink means the Workspace has no Join link to revoke.
	ErrNoJoinLink = validation.NotFound("joinlinks: the workspace has no join link", i18n.ErrorsJoinLinkNone)
)

// Module reads and writes Join links.
type Module struct {
	unscoped *scoped.Unscoped
	bus      *events.Bus
	members  *memberships.Module
	cipher   *secrets.Cipher
	now      func() time.Time
}

// New builds the module; members reads the creator's right to invite, cipher seals the token at rest and now is the clock a link expires by.
func New(unscoped *scoped.Unscoped, bus *events.Bus, members *memberships.Module, cipher *secrets.Cipher, now func() time.Time) *Module {
	return &Module{unscoped: unscoped, bus: bus, members: members, cipher: cipher, now: now}
}

// Link is a Join link with its raw token, which only the Workspace's managers see.
type Link struct {
	Token         string
	ExpiresAt     time.Time
	NotifyCreator bool
}

// Current is the Workspace's Join link while it stands, nil when it has none or its has ended.
func (m *Module) Current(ctx context.Context, s *scoped.Scoped) (*Link, error) {
	row, err := s.JoinLink().Query().Where(m.unended()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	plain, err := m.cipher.Decrypt(row.TokenEncrypted)
	if err != nil {
		return nil, err
	}
	return &Link{Token: string(plain), ExpiresAt: row.ExpiresAt, NotifyCreator: row.NotifyCreator}, nil
}

// CreateInput is who makes a Join link (CreatorID, the member) and their "Tell me when someone
// joins" choice (Notify), kept with the link.
type CreateInput struct {
	CreatorID int64
	Notify    bool
}

// Create makes the Workspace's Join link, ending the one it had at once, and records
// `join_link.create`. The creator's right to invite is read again under the Workspace's lock: one who
// may no longer invite is refused (ADR 0354).
func (m *Module) Create(ctx context.Context, s *scoped.Scoped, actor events.Actor, in CreateInput) (*Link, error) {
	// The raw token travels in the link and is sealed at rest; only its hash is looked up by.
	token := credentials.GenerateTokenSecret()
	sealed, err := m.cipher.Encrypt([]byte(token))
	if err != nil {
		return nil, err
	}
	var made *ent.JoinLink
	// Under the Workspace's lock, as inviting is: two creates at once take turns, the second ending
	// the first's link, so the one link per Workspace is never a unique violation.
	err = m.bus.WithinWorkspaceLockTx(ctx, s, func(l *scoped.WorkspaceLocked) error {
		ts := l.Scope()
		if err := m.members.HoldManagerIn(ctx, ts, in.CreatorID); err != nil {
			return err
		}
		if _, err := m.members.RequireMemberIn(ctx, ts, in.CreatorID, memberships.PermMembersManage); err != nil {
			return err
		}
		replaced, err := ts.JoinLink().Delete().Exec(ctx)
		if err != nil {
			return err
		}
		made, err = ts.JoinLink().Create().
			SetTokenEncrypted(sealed).
			SetTokenHash(credentials.HashSecret(token)).
			SetCreatedBy(in.CreatorID).
			SetNotifyCreator(in.Notify).
			SetExpiresAt(m.now().Add(TTL)).
			Save(ctx)
		if err != nil {
			return err
		}
		return m.bus.RecordAuditIn(ctx, l.Scope(), &events.AuditEntry{
			WorkspaceID: s.WorkspaceID(),
			Actor:       actor,
			Action:      auditaction.JoinLinkCreate,
			TargetType:  joinlink.Label,
			TargetID:    strconv.FormatInt(made.ID, 10),
			Diff:        map[string]any{diffReplaced: events.Became(replaced > 0)},
		})
	})
	if err != nil {
		return nil, err
	}
	return &Link{Token: token, ExpiresAt: made.ExpiresAt, NotifyCreator: made.NotifyCreator}, nil
}

// Revoke ends the Workspace's Join link and records `join_link.revoke`. ErrNoJoinLink when it has
// none.
func (m *Module) Revoke(ctx context.Context, s *scoped.Scoped, actor events.Actor) error {
	return m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		ended, err := m.endIn(ctx, ts, actor)
		if err == nil && !ended {
			return ErrNoJoinLink
		}
		return err
	})
}

// EndOfCreatorIn ends the Workspace's Join link when userID made it, and answers whether it did, on the transaction ts is bound
// to (ADR 0354): a member who may no longer invite admits no one. It records
// `join_link.revoke` with the system as the actor, so a link made by someone else stays and nothing
// is recorded for it. The change that takes the right away (the teammembers and userdeletion use
// cases) calls it in the same transaction.
func (m *Module) EndOfCreatorIn(ctx context.Context, ts *scoped.Scoped, userID int64) (bool, error) {
	return m.endIn(ctx, ts, events.Actor{Kind: events.ActorSystem}, joinlink.CreatedBy(userID))
}

// HasOfCreatorIn reports whether EndOfCreatorIn would end the Join link now. It locks nothing.
func (m *Module) HasOfCreatorIn(ctx context.Context, ts *scoped.Scoped, userID int64) (bool, error) {
	return ts.JoinLink().Query().Where(joinlink.CreatedBy(userID)).Exist(ctx)
}

// endIn deletes the Workspace's Join link that which admits and records `join_link.revoke` by actor,
// on the transaction ts is bound to; false, with nothing recorded, when there is none.
func (m *Module) endIn(ctx context.Context, ts *scoped.Scoped, actor events.Actor, which ...predicate.JoinLink) (bool, error) {
	row, err := ts.JoinLink().Query().Where(which...).Only(ctx)
	if ent.IsNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := ts.JoinLink().DeleteOneID(row.ID).Exec(ctx); err != nil {
		return false, err
	}
	return true, m.bus.RecordAuditIn(ctx, ts, &events.AuditEntry{
		WorkspaceID: ts.WorkspaceID(),
		Actor:       actor,
		Action:      auditaction.JoinLinkRevoke,
		TargetType:  joinlink.Label,
		TargetID:    strconv.FormatInt(row.ID, 10),
	})
}

// CreatorID is the User who made the Workspace's Join link while it stands. It is nil when the
// Workspace has none, or it has ended or its creator is gone.
func (m *Module) CreatorID(ctx context.Context, s *scoped.Scoped) (*int64, error) {
	row, err := s.JoinLink().Query().Where(m.unended()).Only(ctx)
	if ent.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return row.CreatedBy, nil
}

// Standing looks up the Join link whose token is raw, with its Workspace, while it has not ended.
// ErrJoinLinkNotFound when there is none. The token is the authorization, so no Workspace is known
// up front. A Workspace that admits nobody (suspended, or in its deletion window) has no standing link.
func (m *Module) Standing(ctx context.Context, token string) (*ent.JoinLink, error) {
	return m.standing(ctx, m.unscoped, joinlink.TokenHash(credentials.HashSecret(token)))
}

// StandingByID is Standing for the Join link with id, found already, read through u (the
// Unscoped of the transaction a step of its own runs in). ErrJoinLinkNotFound when it has ended or
// its Workspace admits nobody.
func (m *Module) StandingByID(ctx context.Context, u *scoped.Unscoped, id int64) (*ent.JoinLink, error) {
	return m.standing(ctx, u, joinlink.ID(id))
}

// unended is the one definition of a Join link that has not ended: its 30 days have not passed.
// A revoked or replaced link is a deleted row, so it is no row at all.
func (m *Module) unended() predicate.JoinLink { return joinlink.ExpiresAtGT(m.now()) }

func (m *Module) standing(ctx context.Context, u *scoped.Unscoped, which predicate.JoinLink) (*ent.JoinLink, error) {
	row, err := u.JoinLink.Query().
		Where(which, m.unended()).
		WithWorkspace().
		Only(ctx)
	if err != nil {
		return nil, db.NotFoundAs(err, ErrJoinLinkNotFound)
	}
	if suspension.AdmitsNobody(row.Edges.Workspace) {
		return nil, ErrJoinLinkNotFound
	}
	return row, nil
}

// SecretSweeps are the sealed tokens of every Workspace's Join link, as the Secret re-encryption
// sweeps them (secrets.Cipher.Reencrypt).
func SecretSweeps(u *scoped.Unscoped) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: joinlink.Table + "." + joinlink.FieldTokenEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := u.JoinLink.Query().Where(joinlink.IDGT(after)).Order(ent.Asc(joinlink.FieldID)).Limit(n).All(ctx)
			stored := make([]secrets.Stored, 0, len(rows))
			for _, r := range rows {
				stored = append(stored, secrets.Stored{ID: r.ID, Value: r.TokenEncrypted})
			}
			return stored, err
		},
		Swap: func(ctx context.Context, id int64, prev, next string) (bool, error) {
			n, err := u.JoinLink.Update().Where(joinlink.ID(id), joinlink.TokenEncrypted(prev)).SetTokenEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}}
}
