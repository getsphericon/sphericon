package staffmembers

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/staffinvitation"
	"github.com/getsphericon/sphericon/ent/staffmember"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// SecretSweeps cover Staff TOTP secrets and the links of pending email deliveries
// (secrets.Cipher.Reencrypt). They read and swap on the raw client, and use it for nothing else
// (docs/architecture/workspace-scoping.md, Workspace scoping).
func SecretSweeps(c *ent.Client) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: staffmember.Table + "." + staffmember.FieldTotpSecretEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rs, err := c.StaffMember.Query().Where(staffmember.IDGT(after)).Order(ent.Asc(staffmember.FieldID)).Limit(n).All(ctx)
			return lo.Map(rs, func(e *ent.StaffMember, _ int) secrets.Stored {
				return secrets.Stored{ID: e.ID, Value: e.TotpSecretEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, prev, next string) (bool, error) {
			n, err := c.StaffMember.Update().Where(staffmember.ID(id), staffmember.TotpSecretEncrypted(prev)).SetTotpSecretEncrypted(next).Save(ctx)
			return n > 0, err
		},
	}, {
		Column: staffinvitation.Table + "." + staffinvitation.FieldTotpSecretEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.StaffInvitation.Query().
				Where(staffinvitation.IDGT(after), staffinvitation.TotpSecretEncryptedNotNil()).
				Order(ent.Asc(staffinvitation.FieldID)).
				Limit(n).
				All(ctx)
			return lo.Map(rows, func(invitation *ent.StaffInvitation, _ int) secrets.Stored {
				return secrets.Stored{ID: invitation.ID, Value: invitation.TotpSecretEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.StaffInvitation.Update().
				Where(staffinvitation.ID(id), staffinvitation.TotpSecretEncrypted(previous)).
				SetTotpSecretEncrypted(next).
				Save(ctx)
			return n > 0, err
		},
	}, {
		Column: staffinvitation.Table + "." + staffinvitation.FieldActivationURLEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := c.StaffInvitation.Query().
				Where(staffinvitation.IDGT(after), staffinvitation.ActivationURLEncryptedNotNil()).
				Order(ent.Asc(staffinvitation.FieldID)).
				Limit(n).
				All(ctx)
			return lo.Map(rows, func(invitation *ent.StaffInvitation, _ int) secrets.Stored {
				return secrets.Stored{ID: invitation.ID, Value: invitation.ActivationURLEncrypted}
			}), err
		},
		Swap: func(ctx context.Context, id int64, previous, next string) (bool, error) {
			n, err := c.StaffInvitation.Update().
				Where(staffinvitation.ID(id), staffinvitation.ActivationURLEncrypted(previous)).
				SetActivationURLEncrypted(next).
				Save(ctx)
			return n > 0, err
		},
	}}
}
