import { Avatar } from '@mantine/core'
import type { Icon as TablerIcon } from '@tabler/icons-react'

import type { SiteProviderCatalogEntry } from '../generated/site-orval/models.ts'
import { getSiteConnectionsLogoUrl } from '../generated/site-orval/site-connections/site-connections.ts'
import { Icon } from './Icon.tsx'

export function ProviderLogo({
  entry,
  workspaceId,
  fallbackIcon: FallbackIcon,
  size = 32,
}: {
  entry: Pick<SiteProviderCatalogEntry, 'logoHash'> | undefined
  workspaceId: string
  fallbackIcon?: TablerIcon
  // In pixels: a tile's and a header's by default, less in a table's row.
  size?: number | undefined
}) {
  if (!entry?.logoHash && !FallbackIcon) {
    return null
  }

  const src = entry?.logoHash ? getSiteConnectionsLogoUrl(workspaceId, entry.logoHash) : null
  return (
    <Avatar src={src} alt="" aria-hidden size={size} radius="sm" color="gray">
      {FallbackIcon && <Icon icon={FallbackIcon} size={size * 0.65} />}
    </Avatar>
  )
}
