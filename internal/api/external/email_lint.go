package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// EmailLintLint lints a message without saving it (ADR 0040): its document rendered in Go with its
// style and preview text, the Brand kit's style when it names none (ADR 0218), then the one lint of
// the save paths and the send planner. What cannot render is an error; everything else is a warning. It needs only the right to read Templates, as it stores nothing.
func (h *Handlers) EmailLintLint(ctx context.Context, req *externalapi.LintEmailInput) (*externalapi.LintEmailResultHeaders, error) {
	report, err := h.templates.Lint(ctx, auth.TokenScoped(ctx), inputs.EmailLint(req))
	if err != nil {
		return nil, err
	}
	return &externalapi.LintEmailResultHeaders{Response: externalapi.LintEmailResult{Errors: mapper.LintFindingsToResource(report.Errors()), Warnings: mapper.LintFindingsToResource(report.Warnings)}}, nil
}
