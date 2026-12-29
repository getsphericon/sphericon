package apitokens

import (
	"context"
	"crypto/subtle"
	"fmt"
	"strconv"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/bootstrapspend"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// bootstrapSpendID is the id of the one row that says the bootstrap is spent.
const bootstrapSpendID int64 = 1

// Bootstrap mints the first token of an Instance by its bootstrap token, once (ADR 0373). It is a
// type of its own: it mints in a bus transaction, for a request that names no Workspace.
type Bootstrap struct {
	bus        *events.Bus
	workspaces *workspaces.Module
	// token is the Instance's bootstrap token (SPHERICON_BOOTSTRAP_TOKEN), "" for none.
	token string
}

// NewBootstrap builds the bootstrap over the bus, whose transaction holds the mint, the Workspaces it
// mints into and the Instance's bootstrap token ("" when it has none).
func NewBootstrap(bus *events.Bus, ws *workspaces.Module, token string) *Bootstrap {
	return &Bootstrap{bus: bus, workspaces: ws, token: token}
}

// Mint creates, for a request that presents the Instance's bootstrap token, a token with any scope
// of the vocabulary in the oldest live Workspace, and spends the bootstrap in the same transaction:
// the spend, the token and its `api_token.bootstrap` Audit entry commit together or not at all, so a
// refused input spends nothing. The token presented must be the one configured, compared in constant
// time, and an Instance without one admits none (ErrBootstrapTokenInvalid). Only then does the call
// learn that the bootstrap is spent (ErrBootstrapTokenSpent).
func (b *Bootstrap) Mint(ctx context.Context, presented string, in Input) (Minted, error) {
	if b.token == "" || subtle.ConstantTimeCompare([]byte(presented), []byte(b.token)) != 1 {
		return Minted{}, ErrBootstrapTokenInvalid
	}
	var minted Minted
	err := b.bus.WithinTx(ctx, func(tx *ent.Client) error {
		if err := spend(ctx, tx); err != nil {
			return err
		}
		// Read after the spend: a spent bootstrap says so also when no live Workspace is left.
		workspaceID, err := b.workspaces.OldestLiveID(ctx, tx)
		if err != nil {
			return fmt.Errorf("apitokens: bootstrap workspace: %w", err)
		}
		unscoped, err := b.bus.UnscopedIn(tx)
		if err != nil {
			return err
		}
		// No login names the Workspace, so the scope writes unaudited and the entry below says what
		// made the token.
		s := events.Ingest(unscoped.Scoped(workspaceID))
		minted, err = mintInput(ctx, s, in)
		if err != nil {
			return err
		}
		return b.bus.RecordAuditIn(ctx, tx, &events.AuditEntry{
			WorkspaceID: workspaceID,
			Actor:       events.Actor{Kind: events.ActorSystem},
			Action:      auditaction.APITokenBootstrap,
			TargetType:  apitoken.Label,
			TargetID:    strconv.FormatInt(minted.Token.ID, 10),
			TargetName:  minted.Token.Name,
			Diff:        map[string]any{apitoken.FieldScopes: events.Became(minted.Token.Scopes)},
		})
	})
	if err != nil {
		return Minted{}, err
	}
	return minted, nil
}

// spend takes the Instance's one bootstrap in tx, ErrBootstrapTokenSpent when it is taken. A second
// call at once waits on the row for the first to commit or roll back.
func spend(ctx context.Context, tx *ent.Client) error {
	err := tx.BootstrapSpend.Create().SetID(bootstrapSpendID).OnConflictColumns(bootstrapspend.FieldID).DoNothing().Exec(ctx)
	inserted, err := db.Inserted(err)
	if err != nil {
		return fmt.Errorf("apitokens: spend the bootstrap: %w", err)
	}
	if !inserted {
		return ErrBootstrapTokenSpent
	}
	return nil
}
