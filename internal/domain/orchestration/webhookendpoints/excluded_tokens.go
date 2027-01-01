package webhookendpoints

import (
	"context"
	"slices"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/ent/webhookendpointexcludedtoken"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// The list of API tokens whose changes an endpoint leaves out (ADR 0420). It breaks the loop of a system
// that writes over /api and listens on the endpoint: it names its own token and does not hear of what it
// wrote itself.

// ErrExcludedToken refuses a list that gains a token that is no API token of this Workspace, or a revoked
// one. A token of another Workspace, a Personal token and an Agent connection are refused as one that does
// not exist (a 400 on `excludedApiTokenIds`).
var ErrExcludedToken = validation.RefuseField(fieldname.ExcludedAPITokenIDs, "webhooks: no such API token to leave out", i18n.ErrorsWebhookExcludedTokenInvalid)

// excludedTokensField is the list in the diff of the endpoint's Audit entry.
const excludedTokensField = "excluded_api_token_ids"

// hearing narrows q to the endpoints that do not leave out the changes of source: all of them for a change
// no API token made.
func hearing(q *ent.WebhookEndpointQuery, source events.ChangeSource) *ent.WebhookEndpointQuery {
	if source.APITokenID == 0 {
		return q
	}
	return q.Where(webhookendpoint.Not(webhookendpoint.HasTokenExclusionsWith(webhookendpointexcludedtoken.APITokenID(source.APITokenID))))
}

// excludedTokens is the ids of the API tokens whose changes the endpoint e leaves out, ascending, read
// from s when e was read without them.
func excludedTokens(ctx context.Context, s *scoped.Scoped, e *ent.WebhookEndpoint) ([]int64, error) {
	if e.Edges.TokenExclusions == nil {
		return storedTokens(ctx, s, e.ID)
	}
	return tokenIDs(e.Edges.TokenExclusions), nil
}

// storedTokens is excludedTokens of the endpoint of the id, read from s.
func storedTokens(ctx context.Context, s *scoped.Scoped, id int64) ([]int64, error) {
	rows, err := s.WebhookEndpointExcludedToken().Query().Where(webhookendpointexcludedtoken.WebhookEndpointID(id)).All(ctx)
	if err != nil {
		return nil, err
	}
	return tokenIDs(rows), nil
}

func tokenIDs(rows []*ent.WebhookEndpointExcludedToken) []int64 {
	ids := lo.Map(rows, func(row *ent.WebhookEndpointExcludedToken, _ int) int64 { return row.APITokenID })
	slices.Sort(ids)
	return ids
}

// listChanges reports whether an edit that sends a list gives the endpoint of id another one.
func listChanges(ctx context.Context, s *scoped.Scoped, id int64, sent patch.Field[[]int64]) (bool, error) {
	to, ok := sent.Get()
	if !ok {
		return false, nil
	}
	from, err := storedTokens(ctx, s, id)
	if err != nil {
		return false, err
	}
	removed, added := lo.Difference(from, to)
	return len(removed) > 0 || len(added) > 0, nil
}

// excludeTokens makes to the endpoint's list and returns the change for the endpoint's Audit entry, nil
// when the list stays as it was. Only a token the list gains is checked: a revoked one keeps its place
// until it is taken out. It runs under the Workspace lock, so no other edit of the list runs beside it.
func excludeTokens(ctx context.Context, l *scoped.WorkspaceLocked, e *ent.WebhookEndpoint, to []int64) (*scoped.AuditChange, error) {
	from, err := storedTokens(ctx, l.Scope(), e.ID)
	if err != nil {
		return nil, err
	}
	to = lo.Uniq(to)
	slices.Sort(to)
	removed, added := lo.Difference(from, to)
	if len(removed) == 0 && len(added) == 0 {
		return nil, nil
	}
	if err := addable(ctx, l.Scope(), added); err != nil {
		return nil, err
	}
	if len(removed) > 0 {
		if _, err := l.WebhookEndpointExcludedToken().Delete().
			Where(webhookendpointexcludedtoken.WebhookEndpointID(e.ID), webhookendpointexcludedtoken.APITokenIDIn(removed...)).Exec(ctx); err != nil {
			return nil, err
		}
	}
	if len(added) > 0 {
		if err := l.WebhookEndpointExcludedToken().CreateBulk(lo.Map(added, func(id int64, _ int) *scoped.WebhookEndpointExcludedTokenScopedCreate {
			return l.WebhookEndpointExcludedToken().Create().SetWebhookEndpointID(e.ID).SetAPITokenID(id)
		})...).Exec(ctx); err != nil {
			return nil, err
		}
	}
	return &scoped.AuditChange{
		Action:     auditaction.WebhookEndpointUpdate,
		TargetType: webhookendpoint.Label,
		TargetID:   strconv.FormatInt(e.ID, 10),
		TargetName: urlName(e.URL),
		Diff:       scoped.AuditDiff(map[string]any{excludedTokensField: from}, map[string]any{excludedTokensField: to}, nil),
	}, nil
}

// addable is ErrExcludedToken unless every one of ids is an API token of the Workspace that is not
// revoked.
func addable(ctx context.Context, s *scoped.Scoped, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	found, err := s.APIToken().Query().Where(apitoken.IDIn(ids...), apitokens.Unrevoked()).Count(ctx)
	if err != nil {
		return err
	}
	if found != len(ids) {
		return ErrExcludedToken
	}
	return nil
}
