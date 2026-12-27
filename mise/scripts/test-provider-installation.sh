#!/usr/bin/env bash
set -euo pipefail

# Register the fixtures only in a copy of the pinned module. The same app
# sources then build against the new catalog through an alternate go.mod.
module=github.com/getsphericon/integrations
proof_dir=$(mktemp -d)
trap 'rm -rf "$proof_dir"' EXIT
go mod download "$module"
module_dir=$(go list -m -f '{{.Dir}}' "$module")
cp -R "$module_dir" "$proof_dir/integrations"
chmod -R u+w "$proof_dir/integrations"

catalog="$proof_dir/integrations/catalog/catalog.go"
sed '/"github.com\/getsphericon\/integrations"$/a\
	"github.com/getsphericon/integrations/integrationstest"
	/append(\[\]integrations.Provider{$/a\
		integrationstest.InstalledEmail().Provider(),\
		integrationstest.EventFeed(),\
		(&integrationstest.LifecycleSupportDesk{}).Provider(),
' "$catalog" > "$proof_dir/catalog.go"
grep -q 'integrationstest.InstalledEmail()' "$proof_dir/catalog.go" || {
  echo "the list of providers in $module/catalog/catalog.go was not found: change the sed above" >&2
  exit 1
}
cat "$proof_dir/catalog.go" > "$catalog"

cp go.mod "$proof_dir/proof.mod"
cp go.sum "$proof_dir/proof.sum"
go mod edit -modfile "$proof_dir/proof.mod" -replace "$module=$proof_dir/integrations"

mise run test -- \
  -modfile "$proof_dir/proof.mod" -tags provider_installation -vet=off -count=1 ./internal/api/site -run '^TestSiteEmbeddedProviderInstallation$'
