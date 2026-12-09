package commandline

import (
	"context"
	"encoding/json"
	"io"

	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
)

// RecoverVerificationMail queues the latest applicable verification Notice per address and writes
// one JSON record for each affected job.
func RecoverVerificationMail(ctx context.Context, out io.Writer, recovery *noticedelivery.VerificationRecovery) error {
	encoder := json.NewEncoder(out)
	return recovery.Recover(ctx, func(result noticedelivery.VerificationRecoveryResult) error {
		return encoder.Encode(result)
	})
}
