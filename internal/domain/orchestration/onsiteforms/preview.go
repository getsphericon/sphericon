package onsiteforms

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/onsiteform"
	"github.com/getsphericon/sphericon/ent/onsiteformversion"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

const (
	previewPurpose = "sphericon:onsite-form-preview:v1"
	previewTTL     = 30 * time.Minute
)

var (
	errPreviewInvalid = validation.InvalidReference("onsiteforms: invalid preview reference", i18n.ErrorsOnsiteFormPreviewInvalid)
	errPreviewGone    = validation.Gone("onsiteforms: preview no longer available", i18n.ErrorsOnsiteFormPreviewGone)
	errPreviewNoDraft = validation.Conflict("onsiteforms: no draft to preview", i18n.ErrorsOnsiteFormPreviewNoDraft)
)

type previewClaims struct {
	WorkspaceID int64 `json:"ws"`
	FormID      int64 `json:"form"`
	VersionID   int64 `json:"version"`
	Revision    int64 `json:"revision"`
	ExpiresAt   int64 `json:"exp"`
}

type PreviewContent struct {
	Format  onsiteformdef.Format
	Content onsiteformdef.Content
	// RequireVerifiedAddress is the Workspace's switch, as PublicForm has it.
	RequireVerifiedAddress bool
}

func (m *Module) IssuePreview(ctx context.Context, s *scoped.Scoped, id, revision int64) (string, error) {
	form, err := m.Get(ctx, s, id)
	if err != nil {
		return "", err
	}
	if form.ArchivedAt != nil {
		return "", errArchived
	}
	if form.Revision != revision {
		return "", errRevisionChanged
	}
	draft := form.DraftVersion()
	if draft == nil {
		return "", errPreviewNoDraft
	}
	payload, err := json.Marshal(previewClaims{
		WorkspaceID: s.WorkspaceID(), FormID: form.ID, VersionID: draft.ID, Revision: revision,
		ExpiresAt: m.now().Add(previewTTL).Unix(),
	})
	if err != nil {
		return "", fmt.Errorf("encode form preview reference: %w", err)
	}
	return m.cipher.SealToken(payload, previewPurpose)
}

func (m *Module) ReadPreview(ctx context.Context, s *scoped.Scoped, token string) (PreviewContent, error) {
	payload, err := m.cipher.OpenToken(token, previewPurpose)
	if err != nil {
		return PreviewContent{}, errPreviewInvalid
	}
	var claims previewClaims
	if err := json.Unmarshal(payload, &claims); err != nil ||
		claims.WorkspaceID != s.WorkspaceID() || claims.FormID <= 0 ||
		claims.VersionID <= 0 || claims.Revision <= 0 || claims.ExpiresAt <= 0 {
		return PreviewContent{}, errPreviewInvalid
	}
	if m.now().Unix() >= claims.ExpiresAt {
		return PreviewContent{}, errPreviewGone
	}
	// Check the revision in the same query that reads the mutable draft document.
	version, err := s.OnsiteFormVersion().Query().Where(
		onsiteformversion.ID(claims.VersionID),
		onsiteformversion.OnsiteFormID(claims.FormID),
		onsiteformversion.PublicationStateEQ(definitionstate.PublicationStateDraft),
		onsiteformversion.HasOnsiteFormWith(onsiteform.RevisionEQ(claims.Revision), onsiteform.ArchivedAtIsNil()),
	).WithOnsiteForm(func(q *ent.OnsiteFormQuery) { q.Select(onsiteform.FieldFormat) }).Only(ctx)
	if err != nil {
		return PreviewContent{}, db.NotFoundAs(err, errPreviewGone)
	}
	ws, err := s.Workspace(ctx)
	if err != nil {
		return PreviewContent{}, err
	}
	return PreviewContent{
		Format: version.Edges.OnsiteForm.Format, Content: version.Content, RequireVerifiedAddress: ws.RequireVerifiedAddress,
	}, nil
}
