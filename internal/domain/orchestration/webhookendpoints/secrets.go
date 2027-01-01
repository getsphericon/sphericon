package webhookendpoints

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/webhookendpoint"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// SecretSweeps are the signing secrets of the Webhook endpoints of every Workspace, as the Secret
// re-encryption sweeps them (secrets.Cipher.Reencrypt). They read and swap on the raw client, and
// use it for nothing else (docs/architecture/workspace-scoping.md, Workspace scoping).
func SecretSweeps(c *scoped.Unscoped) []secrets.Sweep {
	// page reads the secrets of one column, ascending by id, of the endpoints that hold one.
	page := func(holds predicate.WebhookEndpoint, of func(*ent.WebhookEndpoint) string) func(context.Context, int64, int) ([]secrets.Stored, error) {
		return func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rs, err := c.WebhookEndpoint.Query().Where(webhookendpoint.IDGT(after), holds).Order(ent.Asc(webhookendpoint.FieldID)).Limit(n).All(ctx)
			return lo.Map(rs, func(e *ent.WebhookEndpoint, _ int) secrets.Stored { return secrets.Stored{ID: e.ID, Value: of(e)} }), err
		}
	}
	return []secrets.Sweep{
		{
			Column: webhookendpoint.Table + "." + webhookendpoint.FieldSecretEncrypted,
			Page:   page(webhookendpoint.IDGT(0), func(e *ent.WebhookEndpoint) string { return e.SecretEncrypted }),
			Swap: func(ctx context.Context, id int64, prev, next string) (bool, error) {
				n, err := c.WebhookEndpoint.Update().Where(webhookendpoint.ID(id), webhookendpoint.SecretEncrypted(prev)).SetSecretEncrypted(next).Save(ctx)
				return n > 0, err
			},
		},
		{
			// The secret a rotation replaced signs beside the new one during its overlap, so it is read
			// under the keys that remain too.
			Column: webhookendpoint.Table + "." + webhookendpoint.FieldPreviousSecretEncrypted,
			Page:   page(webhookendpoint.PreviousSecretEncryptedNotNil(), func(e *ent.WebhookEndpoint) string { return lo.FromPtr(e.PreviousSecretEncrypted) }),
			Swap: func(ctx context.Context, id int64, prev, next string) (bool, error) {
				n, err := c.WebhookEndpoint.Update().Where(webhookendpoint.ID(id), webhookendpoint.PreviousSecretEncrypted(prev)).SetPreviousSecretEncrypted(next).Save(ctx)
				return n > 0, err
			},
		},
	}
}
