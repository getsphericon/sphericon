// Package templateuse records which Email templates a Transactional send has referenced (ADR 0132)
// and refuses an edit of one through an Agent connection without mcp:send: the edit changes mail
// that goes out at once, with no Publish, so it is send-class. The Templates module is content and
// knows no Outbound send, so the latch lives here, in sending; the use case templateediting wraps
// the Template edit with the refusal.
package templateuse

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/emailtemplatetransactionaluse"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
)

// ErrSendLocked is an edit, through an Agent connection without mcp:send, of a Template a Transactional
// send has referenced (ADR 0132). Nothing is written.
var ErrSendLocked = validation.Denied("templates: a transactional send uses the template; editing it needs mcp:send", i18n.ErrorsTemplateSendLocked)

// Module holds the Latch of the Templates a Transactional send has referenced. It keeps no state.
type Module struct {
	templates *emailtemplates.Module
}

// New builds the module over the Templates module, which owns the Latch's row and writes it.
func New() *Module {
	return &Module{templates: emailtemplates.New()}
}

// Referenced sets the Latch of the Template id: a Transactional send references it from now on.
// A Template already latched keeps it as it is; the Latch is never cleared.
func (m *Module) Referenced(ctx context.Context, s *ent.Scoped, id int64) error {
	return m.templates.LatchTransactionalUse(ctx, s, id)
}

// RefuseSendLocked refuses an edit of the Template id made in the context of an Agent connection without
// mcp:send (events.IsSendLocked) once a Transactional send has referenced it: ErrSendLocked.
func (m *Module) RefuseSendLocked(ctx context.Context, s *ent.Scoped, id int64) error {
	if !events.IsSendLocked(ctx) {
		return nil
	}
	used, err := s.EmailTemplateTransactionalUse().Query().
		Where(emailtemplatetransactionaluse.TemplateID(id)).
		Exist(ctx)
	if err != nil {
		return fmt.Errorf("templateuse: read the transactional use of %d: %w", id, err)
	}
	if used {
		return ErrSendLocked
	}
	return nil
}
