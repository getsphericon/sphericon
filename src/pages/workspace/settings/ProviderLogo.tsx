import { Avatar } from '@mantine/core'
import type { Icon } from '@tabler/icons-react'

import { RemoteAvatar } from '../../../components/RemoteAvatar.tsx'
import { client } from '../../../generated/site/client.gen.ts'
import type {
  SiteConnectionsLogoData,
  SiteProviderCatalogEntry,
} from '../../../generated/site/types.gen.ts'

export function ProviderLogo({
  entry,
  workspaceId,
  fallbackIcon: FallbackIcon,
}: {
  entry: Pick<SiteProviderCatalogEntry, 'displayName' | 'iconUrl' | 'logoHash'> | undefined
  workspaceId: string
  fallbackIcon?: Icon
}) {
  if (!entry?.logoHash && entry?.iconUrl) {
    return (
      <RemoteAvatar key={entry.iconUrl} url={entry.iconUrl} size="sm" name={entry.displayName} />
    )
  }

  if (!entry?.logoHash && !FallbackIcon) {
    return null
  }

  const src = entry?.logoHash
    ? client.buildUrl<SiteConnectionsLogoData>({
        url: '/workspaces/{workspaceId}/provider-catalog/logos/{hash}',
        path: { workspaceId, hash: entry.logoHash },
      })
    : null
  return (
    <Avatar src={src} alt="" aria-hidden size={32} radius="sm" color="gray">
      {FallbackIcon && <FallbackIcon size={20} />}
    </Avatar>
  )
}
