package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

func idempotentTable(t *testing.T, paths string) (string, error) {
	t.Helper()
	src, err := scopegen.ExternalIdempotent.Generate([]byte(`{"paths":{` + paths + `}}`))
	return string(src), err
}

func TestGenerateExternalIdempotentListsThePostsThatCreateOrAct(t *testing.T) {
	out, err := idempotentTable(t, `
	 "/contacts":{"post":{"operationId":"Contacts_create","x-effect":"create","parameters":[{"$ref":"#/components/parameters/IdempotencyKeyHeader"}]}},
	 "/emails":{"post":{"operationId":"Emails_send","x-effect":"send","parameters":[{"name":"Idempotency-Key","in":"header"}]}},
	 "/email-lint-reports":{"post":{"operationId":"EmailLintReports_create","x-effect":"read"}},
	 "/initial-tokens":{"post":{"operationId":"InitialTokens_create","x-effect":"create","security":[{"BootstrapTokenAuth":[]}]}},
	 "/contacts/{id}":{"get":{"operationId":"Contacts_get","x-effect":"read"}}`)
	require.NoError(t, err)

	require.Contains(t, out, "externalapi.ContactsCreateOperation")
	require.Contains(t, out, "externalapi.EmailsSendOperation")
	require.NotContains(t, out, "EmailLintReportsCreate", "a POST that only reads takes no key")
	require.NotContains(t, out, "InitialTokens", "an operation with no API token has no key to scope")
}

func TestGenerateExternalIdempotentRefusesAnOperationThatDisagreesWithItsEffect(t *testing.T) {
	key := `"parameters":[{"$ref":"#/components/parameters/IdempotencyKeyHeader"}]`
	for name, c := range map[string]struct{ op, want string }{
		"a POST that acts takes none": {`"post":{"operationId":"Contacts_create","x-effect":"create"}`, "takes no Idempotency-Key"},
		"a read takes one":            {`"post":{"operationId":"Contacts_create","x-effect":"read",` + key + `}`, "only reads and takes an Idempotency-Key"},
		"a GET takes one":             {`"get":{"operationId":"Contacts_create","x-effect":"read",` + key + `}`, "is not a POST"},
		"an open operation takes one": {`"post":{"operationId":"Contacts_create","x-effect":"create","security":[{}],` + key + `}`, "takes no token"},
	} {
		_, err := idempotentTable(t, `"/contacts":{`+c.op+`}`)

		require.ErrorContains(t, err, c.want, name)
	}
}
