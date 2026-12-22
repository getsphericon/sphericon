// Package eventimport applies named historical actions from a connected Import stream.
package eventimport

import (
	"context"
	"fmt"
	"net/url"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

type UseCase struct {
	connections *connections.Module
	recording   *eventrecording.Module
}

func New(accounts *connections.Module, recording *eventrecording.Module) *UseCase {
	return &UseCase{connections: accounts, recording: recording}
}

func (u *UseCase) Run(ctx context.Context, s *ent.Scoped, run connections.ImportRun) (importstream.Progress, error) {
	return u.connections.RunImportPage(ctx, s, connections.ImportPageInput{Run: run, Reader: v1.ImportReader_IMPORT_READER_EVENTS, Prepare: u.Prepare(run.Target)})
}

// Prepare applies the pages of historical Events of the stream target (connections.PrepareImportEffects).
func (u *UseCase) Prepare(target connections.ImportTarget) connections.PrepareImportEffects {
	return func(_ context.Context, binding connections.AccountBinding, _ importstream.Settings, page *v1.ReadImportPageResponse) (func(context.Context, *ent.Scoped, *importstream.Progress) error, error) {
		namespace := fmt.Sprintf("history:%s:%s:%s", url.QueryEscape(string(binding.ProviderID)), url.QueryEscape(binding.AccountID), target.StreamID)
		return func(ctx context.Context, ts *ent.Scoped, progress *importstream.Progress) error {
			for _, item := range page.GetOperations() {
				if item.GetEvent() == nil {
					return eventintake.Reject("historical event stream returned an unsupported operation")
				}
				recorded, err := u.recording.RecordHistoricalBusinessEventIn(ctx, ts, item.GetEvent(), namespace)
				if err != nil {
					return err
				}
				if recorded {
					progress.Created++
				} else {
					progress.Skipped++
				}
			}
			return nil
		}, nil
	}
}
