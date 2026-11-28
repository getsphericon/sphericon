package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

func TestGenerateSiteLinksBuildsALinkOfEachGetOperationUnderTheSurfacePrefix(t *testing.T) {
	src, err := scopegen.SiteLinks.Generate([]byte(`{"paths":{
	 "/workspaces/{workspaceId}/contact-exports/{token}":{"get":{"operationId":"SiteContactCsvExports_download"}},
	 "/auth/signin/{provider}/callback":{"get":{"operationId":"SiteAuth_signinCallback"}},
	 "/me":{"get":{"operationId":"SiteUser_getMe"},"patch":{"operationId":"SiteUser_updateMe"}}}}`))
	require.NoError(t, err)

	out := string(src)
	require.Contains(t, out, "package sitelinks")
	require.Regexp(t, `func ContactCsvExportsDownload\(workspaceId, token string\) applink\.Link \{\n\s+return applink\.NewEndpoint\(paths\.Site ?\+ ?"/workspaces/\{workspaceId\}/contact-exports/\{token\}"\)\.Link\(workspaceId, token\)`, out)
	require.Regexp(t, `func AuthSigninCallback\(provider string\) applink\.Link`, out)
	require.Regexp(t, `func UserGetMe\(\) applink\.Link \{\n\s+return applink\.NewEndpoint\(paths\.Site ?\+ ?"/me"\)\.Link\(\)`, out)
	require.NotContains(t, out, "UserUpdateMe", "a link is followed with GET")
}
