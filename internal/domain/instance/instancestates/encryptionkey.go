package instancestates

import (
	"context"
	"errors"
	"fmt"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/instancestate"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/secrets"
)

// encryptionKeyCheck is the text the check value seals. Only whether it opens is read, so it is no
// secret and never changes.
const encryptionKeyCheck = "sphericon"

// ErrEncryptionKeyMismatch is returned when the configured keyset holds no key the secrets of this
// database were sealed under (ADR 0375).
var ErrEncryptionKeyMismatch = errors.New("SPHERICON_ENCRYPTION_KEY is not the key of this database: " +
	"the secrets stored in it were sealed under another key. Set the key this Instance ran with before, or point " +
	"SPHERICON_DATABASE_URL at the database this key belongs to. If that key is lost for good, " +
	"`sphericon encryption-key adopt` starts over with the new one, and every stored secret has to be entered again")

// EncryptionKey ties the Encryption key to the database (ADR 0375): the Instance state row keeps a
// value sealed under the key, which a wrong key does not open.
type EncryptionKey struct {
	ent    *scoped.Unscoped
	cipher *secrets.Cipher
}

// NewEncryptionKey builds the check of cipher's keyset over the Instance state row.
func NewEncryptionKey(unscoped *scoped.Unscoped, cipher *secrets.Cipher) *EncryptionKey {
	return &EncryptionKey{ent: unscoped, cipher: cipher}
}

// Verify reports ErrEncryptionKeyMismatch when the keyset does not open the check value. A
// database no server has started on has none, and any key fits it. It writes nothing.
func (k *EncryptionKey) Verify(ctx context.Context) error {
	row, err := k.ent.InstanceState.Get(ctx, stateID)
	if ent.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("read the check of the encryption key: %w", err)
	}
	if row.EncryptionKeyCheck == "" {
		return nil
	}
	if _, err := k.cipher.Decrypt(row.EncryptionKeyCheck); err != nil {
		return errors.Join(ErrEncryptionKeyMismatch, err)
	}
	return nil
}

// Claim is Verify at the start of a server: the first start on a database writes the check value,
// so its key becomes the database's. Of two servers that start at once with different keys, the
// one that wrote second is refused.
func (k *EncryptionKey) Claim(ctx context.Context) error {
	if _, err := ensureRow(ctx, k.ent); err != nil {
		return err
	}
	sealed, err := k.cipher.Encrypt([]byte(encryptionKeyCheck))
	if err != nil {
		return fmt.Errorf("seal the check of the encryption key: %w", err)
	}
	err = k.ent.InstanceState.Update().
		Where(instancestate.ID(stateID), instancestate.EncryptionKeyCheckIsNil()).
		SetEncryptionKeyCheck(sealed).
		Exec(ctx)
	if err != nil {
		return fmt.Errorf("write the check of the encryption key: %w", err)
	}
	return k.Verify(ctx)
}

// Adopt makes the configured keyset the database's although the check value was sealed under
// another, for a Self-hoster whose key is lost, and reports whether it did: a keyset that fits
// already changes nothing. The secrets sealed under the lost key stay as they are, unreadable, so
// setting the old key and adopting it again undoes it.
func (k *EncryptionKey) Adopt(ctx context.Context) (bool, error) {
	err := k.Claim(ctx)
	if !errors.Is(err, ErrEncryptionKeyMismatch) {
		return false, err
	}
	sealed, err := k.cipher.Encrypt([]byte(encryptionKeyCheck))
	if err != nil {
		return false, fmt.Errorf("seal the check of the encryption key: %w", err)
	}
	if err := k.ent.InstanceState.UpdateOneID(stateID).SetEncryptionKeyCheck(sealed).Exec(ctx); err != nil {
		return false, fmt.Errorf("write the check of the encryption key: %w", err)
	}
	return true, nil
}

// SecretSweeps cover the check value (secrets.Cipher.Reencrypt): sealed again with the secrets it
// stands for, it still opens once the older keys are retired.
func SecretSweeps(u *scoped.Unscoped) []secrets.Sweep {
	return []secrets.Sweep{{
		Column: instancestate.Table + "." + instancestate.FieldEncryptionKeyCheck,
		Page: func(ctx context.Context, after int64, n int) ([]secrets.Stored, error) {
			rows, err := u.InstanceState.Query().
				Where(instancestate.IDGT(after), instancestate.EncryptionKeyCheckNotNil()).
				Order(ent.Asc(instancestate.FieldID)).
				Limit(n).
				All(ctx)
			return lo.Map(rows, func(row *ent.InstanceState, _ int) secrets.Stored {
				return secrets.Stored{ID: row.ID, Value: row.EncryptionKeyCheck}
			}), err
		},
		Swap: func(ctx context.Context, id int64, prev, next string) (bool, error) {
			n, err := u.InstanceState.Update().
				Where(instancestate.ID(id), instancestate.EncryptionKeyCheck(prev)).
				SetEncryptionKeyCheck(next).
				Save(ctx)
			return n > 0, err
		},
	}}
}
