import { ProviderSetup } from '../../../../generated/site-orval/models.ts'
import type { SiteProviderCatalogEntry } from '../../../../generated/site-orval/models.ts'
import { readOAuthDraft } from '../../../../utils/oauthDraft.ts'
import { DataSourceConnectionForm } from './DataSourceConnectionForm.tsx'
import { OAuthConnectionForm } from './OAuthConnectionForm.tsx'

// The form of a new Connection to a Provider whose account the app keeps. One authorized by OAuth
// leaves for the Provider; the next opening starts from the draft kept in this tab.
export function NewAccountConnection({
  workspaceId,
  provider,
  onCancel,
  onSaved,
}: {
  workspaceId: string
  provider: SiteProviderCatalogEntry
  onCancel: () => void
  onSaved: (id: string) => void
}) {
  const { providerId } = provider
  if (provider.setup === ProviderSetup.oauth) {
    const kept = readOAuthDraft(workspaceId)
    return (
      <OAuthConnectionForm
        key={providerId}
        onCancel={onCancel}
        workspaceId={workspaceId}
        providerId={providerId}
        accountSchema={provider.accountSchema}
        draft={kept?.providerId === providerId ? kept.draft : undefined}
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
