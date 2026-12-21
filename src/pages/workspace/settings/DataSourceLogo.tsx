import { Avatar } from '@mantine/core'
import {
  IconApi,
  IconDatabase,
  IconDeviceMobile,
  IconServer,
  IconRoute,
  IconShoppingBag,
  IconWorldWww,
} from '@tabler/icons-react'

import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'

const providerIcons = { platform: IconDatabase, store: IconShoppingBag, guide: IconRoute }

// The mark of a source a Provider supplies. Without iconUrl: a remote icon loads through a button
// of its own, which neither a tile nor a row that is itself a link can hold.
export function DataSourceLogo({
  entry,
  workspaceId,
  kind,
  size,
}: {
  entry: SiteProviderCatalogEntry | undefined
  workspaceId: string
  kind: keyof typeof providerIcons
  size?: number
}) {
  return (
    <ProviderLogo
      entry={entry && { displayName: entry.displayName, logoHash: entry.logoHash }}
      workspaceId={workspaceId}
      fallbackIcon={providerIcons[kind]}
      {...(size !== undefined && { size })}
    />
  )
}

const ownIcons = {
  website: IconWorldWww,
  httpApi: IconApi,
  mobile: IconDeviceMobile,
  backend: IconServer,
}

// The mark of a source the app supplies itself.
export function OwnSourceLogo({
  source,
  size = 32,
}: {
  source: keyof typeof ownIcons
  size?: number
}) {
  const SourceIcon = ownIcons[source]
  return (
    <Avatar aria-hidden size={size} radius="sm" color="gray">
      <SourceIcon size={size * 0.65} />
    </Avatar>
  )
}
