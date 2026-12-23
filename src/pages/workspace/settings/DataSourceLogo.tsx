import { Avatar } from '@mantine/core'
import {
  IconApi,
  IconDatabase,
  IconDeviceMobile,
  IconFileTypeCsv,
  IconForms,
  IconServer,
  IconRoute,
  IconWorldWww,
} from '@tabler/icons-react'

import { Icon } from '../../../components/Icon.tsx'
import { ProviderLogo } from '../../../components/ProviderLogo.tsx'
import type { SiteProviderCatalogEntry } from '../../../generated/site-orval/models.ts'
import { dataSourceKind } from '../../../utils/dataSourceLink.ts'

const providerIcons = { adapter: IconDatabase, guide: IconRoute }

// The mark of a source a Provider supplies.
export function DataSourceLogo({
  entry,
  workspaceId,
  size,
}: {
  entry: SiteProviderCatalogEntry | undefined
  workspaceId: string
  size?: number
}) {
  const kind = (entry && dataSourceKind(entry)) ?? 'adapter'
  return (
    <ProviderLogo
      entry={entry}
      workspaceId={workspaceId}
      fallbackIcon={providerIcons[kind]}
      size={size}
    />
  )
}

const ownIcons = {
  website: IconWorldWww,
  httpApi: IconApi,
  mobile: IconDeviceMobile,
  backend: IconServer,
  forms: IconForms,
  csv: IconFileTypeCsv,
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
      <Icon icon={SourceIcon} size={size * 0.65} />
    </Avatar>
  )
}
