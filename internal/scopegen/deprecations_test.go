package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

func TestGenerateExternalDeprecationsDatesEachOperationTheContractDeprecates(t *testing.T) {
	src, err := scopegen.ExternalDeprecations.Generate([]byte(`{"paths":{
	 "/tags":{"get":{"operationId":"Tags_list","deprecated":true,"x-sunset":{"deprecated":"2027-01-15","sunset":"2027-07-01"}}},
	 "/contacts":{"get":{"operationId":"Contacts_list"}}}}`))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "package server")
	require.Regexp(t, `externalapi\.TagsListOperation:\s+\{Deprecated: Day\(2027, 1, 15\), Sunset: Day\(2027, 7, 1\)\},`, out)
	require.NotContains(t, out, "ContactsList")
}

func TestGenerateExternalDeprecationsRefusesASunsetTheServerCouldNotAnswer(t *testing.T) {
	for name, c := range map[string]struct{ op, want string }{
		"not deprecated":   {`{"operationId":"Tags_list","x-sunset":{"deprecated":"2027-01-15","sunset":"2027-07-01"}}`, "is not deprecated"},
		"without a sunset": {`{"operationId":"Tags_list","deprecated":true}`, "declares no x-sunset"},
		"not a day":        {`{"operationId":"Tags_list","deprecated":true,"x-sunset":{"deprecated":"soon","sunset":"2027-07-01"}}`, `cannot parse "soon"`},
		"sunset not after": {`{"operationId":"Tags_list","deprecated":true,"x-sunset":{"deprecated":"2027-07-01","sunset":"2027-01-15"}}`, "sunset is not after the deprecation"},
		"not an object":    {`{"operationId":"Tags_list","deprecated":true,"x-sunset":"2027-07-01"}`, "x-sunset is not {deprecated, sunset}"},
	} {
		_, err := scopegen.ExternalDeprecations.Generate([]byte(`{"paths":{"/tags":{"get":` + c.op + `}}}`))

		require.ErrorContains(t, err, c.want, name)
	}
}
