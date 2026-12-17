import { Avatar } from '@mantine/core'
import type { Icon } from '@tabler/icons-react'

import { client } from '../generated/site/client.gen.ts'
import type {
  SiteConnectionsLogoData,
  SiteProviderCatalogEntry,
} from '../generated/site/types.gen.ts'
import { RemoteAvatar } from './RemoteAvatar.tsx'

export function ProviderLogo({
  entry,
  workspaceId,
  fallbackIcon: FallbackIcon,
  size = 32,
}: {
  entry: Pick<SiteProviderCatalogEntry, 'displayName' | 'iconUrl' | 'logoHash'> | undefined
  workspaceId: string
  fallbackIcon?: Icon
  // In pixels: a tile's and a header's by default, less in a table's row.
  size?: number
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
    <Avatar src={src} alt="" aria-hidden size={size} radius="sm" color="gray">
      {FallbackIcon && <FallbackIcon size={size * 0.65} />}
    </Avatar>
  )
}
