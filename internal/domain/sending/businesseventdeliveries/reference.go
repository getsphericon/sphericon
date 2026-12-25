package businesseventdeliveries

import (
	"context"
	"fmt"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"
	"google.golang.org/protobuf/proto"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/businesseventdelivery"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
	"github.com/getsphericon/sphericon/internal/vocabulary/businesseventprocessing"
)

// factsPlace is what the sealed part of a Notification reference is bound to: the unique key of its
// delivery, known before the row is written.
func factsPlace(workspaceID, connectionID int64, key string) string {
	return fmt.Sprintf("%s.%s:%d:%d:%s", businesseventdelivery.Table, businesseventdelivery.FieldNotificationFactsEncrypted, workspaceID, connectionID, key)
}

func (m *Module) sealReference(workspaceID, connectionID int64, key string, private *v1.NotificationReference) (string, error) {
	raw, err := proto.Marshal(private)
	if err != nil {
		return "", err
	}
	return m.cipher.EncryptAt(raw, factsPlace(workspaceID, connectionID, key))
}

// OpenReference adds to the reference a delivery keeps what is sealed beside it, so that the adapter is
// given the reference as it sent it. Only that call may read it.
func (m *Module) OpenReference(delivery *ent.BusinessEventDelivery, reference *v1.NotificationReference) error {
	if delivery.NotificationFactsEncrypted == "" {
		return nil
	}
	raw, err := m.cipher.DecryptAt(delivery.NotificationFactsEncrypted, factsPlace(delivery.WorkspaceID, delivery.ConnectionID, delivery.DeliveryKey))
	if err != nil {
		return err
	}
	return proto.UnmarshalOptions{Merge: true}.Unmarshal(raw, reference)
}

// SettleErasedIn ends a delivery that waits or has failed as ignored, with the operations an Erasure left
// of it (ForgetPerson).
func (m *Module) SettleErasedIn(ctx context.Context, ts *ent.Scoped, delivery *ent.BusinessEventDelivery, left Remainder) error {
	if err := ts.BusinessEventDelivery().UpdateOneID(delivery.ID).SetOperations(left.Operations).Exec(ctx); err != nil {
		return err
	}
	return m.move(ctx, ts, delivery, businesseventprocessing.Ignored)
}

// SecretSweeps are the sealed Notification references of every Workspace, as the Secret re-encryption
// sweeps them: each row is opened and sealed again at its own place.
func SecretSweeps(c *ent.Unscoped) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: businesseventdelivery.Table + "." + businesseventdelivery.FieldNotificationFactsEncrypted,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			ids, err := c.BusinessEventDelivery.Query().
				Where(businesseventdelivery.IDGT(after), businesseventdelivery.NotificationFactsEncryptedNotNil()).
				Order(ent.Asc(businesseventdelivery.FieldID)).Limit(n).IDs(ctx)
			return lo.Map(ids, func(id int64, _ int) secrets.Stored { return secrets.Stored{ID: id} }), err
		},
		Rewrite: func(ctx context.Context, cipher *secrets.Cipher, id int64) (secrets.Outcome, error) {
			row, err := c.BusinessEventDelivery.Query().Where(businesseventdelivery.ID(id)).Only(ctx)
			if ent.IsNotFound(err) {
				return secrets.RowCurrent, nil
			}
			if err != nil || row.NotificationFactsEncrypted == "" {
				return secrets.RowCurrent, err
			}
			next, changed, err := cipher.RewrapAt(row.NotificationFactsEncrypted, factsPlace(row.WorkspaceID, row.ConnectionID, row.DeliveryKey))
			if err != nil || !changed {
				return secrets.RowCurrent, err
			}
			swapped, err := c.BusinessEventDelivery.Update().
				Where(businesseventdelivery.ID(id), businesseventdelivery.NotificationFactsEncryptedEQ(row.NotificationFactsEncrypted)).
				SetNotificationFactsEncrypted(next).Save(ctx)
			if err != nil || swapped == 0 {
				return secrets.RowRaced, err
			}
			return secrets.RowRewritten, nil
		},
	}}
}
