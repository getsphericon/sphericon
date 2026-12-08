package emailtemplates

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplatetransactionaluse"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrSendLocked is an edit, through an Agent connection without mcp:send, of a Template a Transactional
// send has referenced (ADR 0132): the edit changes mail that goes out at once, with no Publish, so
// it is send-class. Nothing is written.
var ErrSendLocked = validation.Denied("templates: a transactional send uses the template; editing it needs mcp:send", i18n.ErrorsTemplateSendLocked)

var _ = db.Declare(
	db.Fault("email_template_transactional_uses_template_id_key",
		"the Latch is inserted ON CONFLICT (template_id) DO NOTHING (TransactionalUses.Referenced)"),
)

// TransactionalUses records that a Transactional send referenced a Template (ADR 0132), for the
// Outbound send, which references it.
type TransactionalUses struct{}

// NewTransactionalUses builds the recorder.
func NewTransactionalUses() *TransactionalUses {
	return &TransactionalUses{}
}

// Referenced sets the Latch of the Template id: a Transactional send references it from now on.
// A Template already latched keeps it as it is; the Latch is never cleared.
func (u *TransactionalUses) Referenced(ctx context.Context, s *ent.Scoped, id int64) error {
	_, err := s.EmailTemplateTransactionalUse().Create().
		SetTemplateID(id).
		OnConflictColumns(emailtemplatetransactionaluse.FieldTemplateID).
		DoNothing().
		ID(ctx)
	if _, err := db.Inserted(err); err != nil {
		return fmt.Errorf("templates: latch the transactional use of %d: %w", id, err)
	}
	return nil
}

// refuseSendLocked refuses an edit of the Template id made in the context of an Agent connection without
// mcp:send (events.IsSendLocked) once a Transactional send has referenced it: ErrSendLocked.
func refuseSendLocked(ctx context.Context, s *ent.Scoped, id int64) error {
	if !events.IsSendLocked(ctx) {
		return nil
	}
	used, err := s.EmailTemplateTransactionalUse().Query().
		Where(emailtemplatetransactionaluse.TemplateID(id)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("templates: read the transactional use of %d: %w", id, err)
	}
	if used {
		return ErrSendLocked
	}
	return nil
}
