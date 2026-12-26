import { ProviderSetup } from '../../../generated/site-orval/models.ts'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { readStoreOAuth, rememberStoreOAuth } from '../../../utils/storeOAuth.ts'
import type { AccountPage } from '../../../utils/storeOAuth.ts'
import { DataSourceConnectionForm } from './DataSourceConnectionForm.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'

// The form of a new Connection to a Provider whose account the app keeps: a store's or an Ad
// platform's. One authorized by OAuth leaves for the Provider, and `page` is where the return
// leads; the next opening starts from the draft kept in this tab.
export function NewAccountConnection({
  workspaceId,
  provider,
  page,
  onCancel,
  onSaved,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  page?: AccountPage
  onCancel: () => void
  onSaved: (id: string) => void
}) {
  const { providerId } = provider
  if (provider.setup === ProviderSetup.oauth) {
    const attempt = readStoreOAuth(workspaceId)
    return (
      <OAuthConnectionForm
        key={providerId}
        onCancel={onCancel}
        workspaceId={workspaceId}
        providerId={providerId}
        accountSchema={provider.accountSchema}
        draft={attempt?.providerId === providerId ? attempt.draft : undefined}
        onRedirect={(url, draft) =>
          rememberStoreOAuth(workspaceId, url, { providerId, draft, ...(page && { page }) })
        }
      />
    )
  }
  return (
    <DataSourceConnectionForm
      key={providerId}
      workspaceId={workspaceId}
      provider={provider}
      onCancel={onCancel}
      onSaved={onSaved}
    />
  )
}
