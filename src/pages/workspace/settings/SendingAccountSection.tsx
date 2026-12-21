import { Stack } from '@mantine/core'
import type { ReactNode } from 'react'
import { useId } from 'react'

import { PageHeader } from '../../../components/PageHeader.tsx'
import type {
  ConnectionResource,
  SiteProviderCatalogEntry,
  SiteWorkspaceResource,
} from '../../../generated/site-orval/models.ts'

// What a section of an account's page reads: the Workspace, the account, its Provider (absent when
// the catalog no longer lists it) and whether the person may change it. A section is one component
// over this, shown by the page in a row of them; a new part of the setup adds a section there.
export interface SendingAccountSectionProps {
  workspace: SiteWorkspaceResource
  connection: ConnectionResource
  provider: SiteProviderCatalogEntry | undefined
  canManage: boolean
}

// SendingAccountSection is a titled region of the page: its heading names it for a screen reader's
// list of regions and of headings, and `actions` sit at its right (docs/standards/ui.md, "Page
// header").
export function SendingAccountSection({
  title,
  actions,
  children,
}: {
  title: string
  actions?: ReactNode
  children: ReactNode
}) {
  const headingId = useId()
  return (
    <Stack component="section" aria-labelledby={headingId} gap="sm">
      <PageHeader order={4} title={title} headingProps={{ id: headingId }}>
        {actions}
      </PageHeader>
      {children}
    </Stack>
  )
}
