package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// /email-lint-reports reads a From typed in Unicode as the address it is: its ASCII form, whose local
// part the no-reply check reads (ADR 0244).
// The domain is a verified Sending domain of the Workspace, and the address is read as on it.
func TestExternalEmailLintReadsAFromOnAnInternationalizedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.SqIdnID, apitokens.ScopeTemplatesRead))
	domain := env.Unscoped.SendingDomain.GetX(t.Context(), fixtures.SendingDomainSqIdnID).Domain

	res, err := c.EmailLintReportsCreate(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[{"type":"paragraph","content":[{"type":"variable","props":{"name":"unsubscribe_url"}},{"type":"text","text":" ","styles":{}},{"type":"variable","props":{"name":"postal_address"}}]}]`),
		FromEmail: externalapi.NewOptEmailAddress("NoReply@bücher.de"),
	})

	require.NoError(t, err)
	found := lo.Map(res.Warnings, func(f externalapi.LintFinding, _ int) [2]string { return [2]string{string(f.Code), f.Detail.Or("")} })
	assert.Equal(t, [][2]string{{string(externalapi.LintCodeNoReplySender), "noreply@" + domain}}, found)
	assert.Equal(t, "xn--bcher-kva.de", domain, "the verified Sending domain, in ASCII")
}

// A From that is no address is refused (400) naming the field, not passed over by the checks.
// The contract lets this one through, as it holds an @: the refusal is the lint's own.
func TestExternalEmailLintRefusesAFromThatIsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	_, err := c.EmailLintReportsCreate(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[]`),
		FromEmail: externalapi.NewOptEmailAddress("jane@exa mple.com"),
	})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), testhelper.FieldPointer("fromEmail"))
}
