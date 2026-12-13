package external_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// /emails/lint reads a From typed in Unicode as the address it is: its ASCII form, whose local
// part the no-reply check reads (ADR 0244).
func TestExternalEmailLintReadsAFromOnAnInternationalizedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	res, err := c.EmailLintLint(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[]`),
		FromEmail: externalapi.NewOptEmailAddress("NoReply@пример.рф"),
	})

	require.NoError(t, err)
	found := lo.Map(res.Warnings, func(f externalapi.LintFinding, _ int) [2]string { return [2]string{string(f.Code), f.Detail.Or("")} })
	assert.Equal(t, [][2]string{{string(externalapi.LintCodeNoReplySender), "noreply@xn--e1afmkfd.xn--p1ai"}}, found)
}
