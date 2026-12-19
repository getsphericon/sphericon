// Package templateediting is the use case that edits an Email template (ADR 0132): the edit of the
// Templates module, refused first when it is made through an Agent connection without mcp:send to a
// Template a Transactional send has referenced. The Templates module is content and knows no
// Outbound send, so the refusal, which sending owns (templateuse), is made here.
package templateediting

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/content/emailtemplates"
	"github.com/getsphericon/sphericon/internal/domain/sending/templateuse"
)

// UseCase edits a Template. Every call receives the Workspace-scoped client (ADR 0017) built by
// the entry point.
type UseCase struct {
	templates *emailtemplates.Module
	uses      *templateuse.Module
}

// New builds the use case over the Templates module and the Latch of the Templates a send used.
func New(templates *emailtemplates.Module, uses *templateuse.Module) *UseCase {
	return &UseCase{templates: templates, uses: uses}
}

// Update is emailtemplates.Module.Update, refused with templateuse.ErrSendLocked first when the
// context is that of an Agent connection without mcp:send and a Transactional send has referenced
// the Template id.
func (u *UseCase) Update(ctx context.Context, s *ent.Scoped, id int64, in emailtemplates.UpdateInput) (*ent.EmailTemplate, error) {
	if err := u.uses.RefuseSendLocked(ctx, s, id); err != nil {
		return nil, err
	}
	return u.templates.Update(ctx, s, id, in)
}
