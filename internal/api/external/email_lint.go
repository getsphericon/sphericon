package external

import (
	"context"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/api/auth"
)

// EmailLintLint lints a message without saving it (ADR 0040): the one lint of the save paths
// and the send planner, with the Workspace's Brand kit. What cannot render is an error;
// everything else is a warning. It needs only the right to read Templates, as it stores nothing.
func (h *Handlers) EmailLintLint(ctx context.Context, req *externalapi.LintEmailInput) (*externalapi.LintEmailResult, error) {
	report, err := h.templates.Lint(ctx, auth.TokenScoped(ctx), inputs.EmailLint(req))
	if err != nil {
		return nil, err
	}
	return &externalapi.LintEmailResult{Errors: mapper.LintFindingsToResource(report.Errors()), Warnings: mapper.LintFindingsToResource(report.Warnings)}, nil
}
