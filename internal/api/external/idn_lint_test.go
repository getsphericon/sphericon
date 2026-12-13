package external_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/sendingdomain"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/sending/sendingdomains"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// /emails/lint reads a From typed in Unicode as the address it is: its ASCII form, whose local
// part the no-reply check reads (ADR 0244).
// The domain is a verified Sending domain of the Workspace, and the address is read as on it.
func TestExternalEmailLintReadsAFromOnAnInternationalizedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)
	// test writes: the Sending domain is created through its module, the state the lint is read against.
	created, err := testhelper.Module[*sendingdomains.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), sendingdomains.CreateInput{Domain: "пример.рф"})
	require.NoError(t, err)
	domain := created.Domain.Domain
	// test writes: the Sending domain is verified here, the state the lint's From is read against.
	env.Unscoped.SendingDomain.Update().Where(sendingdomain.Domain(domain)).SetVerifiedAt(time.Now()).ExecX(t.Context())

	res, err := c.EmailLintLint(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[]`),
		FromEmail: externalapi.NewOptEmailAddress("NoReply@пример.рф"),
	})

	require.NoError(t, err)
	found := lo.Map(res.Warnings, func(f externalapi.LintFinding, _ int) [2]string { return [2]string{string(f.Code), f.Detail.Or("")} })
	assert.Equal(t, [][2]string{{string(externalapi.LintCodeNoReplySender), "noreply@" + domain}}, found)
	assert.Equal(t, "xn--e1afmkfd.xn--p1ai", domain, "the verified Sending domain, in ASCII")
}

// A From that is no address is refused (400) naming the field, not passed over by the checks.
func TestExternalEmailLintRefusesAFromThatIsNoAddress(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeTemplatesRead)

	_, err := c.EmailLintLint(t.Context(), &externalapi.LintEmailInput{
		Subject: externalapi.NewOptString("Hello"), Doc: testhelper.Blocks[[]externalapi.EmailBlock](t, `[]`),
		FromEmail: externalapi.NewOptEmailAddress("not an address"),
	})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Detail.Or(""), "fromEmail")
}
