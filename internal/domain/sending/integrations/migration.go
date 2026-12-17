package integrations

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/integration"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
)

// SenderSettingsWriter binds the Integration write to the executor migration transaction.
// The revision and original ciphertext protect concurrent sender edits.
func SenderSettingsWriter() connections.SaveSenderSettings {
	return func(ctx context.Context, scope *ent.Scoped, row *ent.Integration, sealed string) error {
		return scope.Integration().UpdateOneID(row.ID).
			Where(integration.RevisionEQ(row.Revision), integration.ConfigEncryptedEQ(row.ConfigEncrypted)).
			SetConfigEncrypted(sealed).Exec(ctx)
	}
}
