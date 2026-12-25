package eventrecording

import (
	"context"
	"strings"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/eventintake"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
)

// RecordHistoricalBusinessEventIn records a Backfill for a Contact already known to the Workspace.
// Its stable message identity is scoped to the originating Import stream.
func (m *Module) RecordHistoricalBusinessEventIn(ctx context.Context, ts *ent.Scoped, event *v1.EventSourceResult, namespace string) (bool, error) {
	if event.GetIgnore() != nil {
		return false, nil
	}
	track := event.GetTrack()
	if track == nil || orders.IsOrderAction(track.GetAction()) {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsHistoryOperationUnsupported, nil))
	}
	if strings.TrimSpace(event.GetMessageId()) == "" || event.GetOccurredAt().CheckValid() != nil {
		return false, eventintake.Reject(i18n.Msg(i18n.ErrorsHistoryIdentityRequired, nil))
	}
	properties, err := businessObject(track.GetPropertiesJson())
	if err != nil {
		return false, err
	}
	input := Input{
		SubjectID: event.GetUserId(), Email: lo.EmptyableToPtr(event.GetEmail()), Phone: lo.EmptyableToPtr(event.GetPhone()),
		Action: track.GetAction(), Properties: properties, OccurredAt: event.GetOccurredAt().AsTime(), Backfill: true,
		ClientEventID: event.GetMessageId(),
	}
	if strings.TrimSpace(input.SubjectID) == "" && input.Email == nil && input.Phone == nil {
		return false, nil
	}
	if err := m.validateEvent(input); err != nil {
		return false, err
	}
	person, err := m.contacts.ResolveID(ctx, ts, contacts.AliasKeys{SubjectID: &input.SubjectID, Email: input.Email, Phone: input.Phone})
	if err != nil || person == 0 {
		return false, err
	}
	collected := m.collected(ts, input, namespace)
	collected.ContactID = person
	recorded := false
	err = m.accept(ctx, ts, input, collected, func() error {
		recorded = true
		return nil
	})
	return recorded, err
}
