import { Alert, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { PageHeader } from '../../../components/PageHeader.tsx'
import type { PageKind } from '../../../components/PageHeader.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'

// SettingsFrame is the chrome every settings page shares: its title, with the page's add control
// (an AddButton) beside it, or what the resource is when the page is of one (its `logo` and `kind`), then the loaded workspace handed to `children` (or the load error / spinner while
// it is not there).
export function SettingsFrame({
  workspaceId,
  title,
  kind,
  logo,
  renderAdd,
  children,
}: {
  workspaceId: string
  title: string
  kind?: PageKind
  logo?: ReactNode
  renderAdd?: (workspace: SiteWorkspaceResource) => ReactNode
  children: (workspace: SiteWorkspaceResource) => ReactNode
}) {
  const { t } = useTranslation()
  const workspaceQuery = useQuery(workspaceOptions(workspaceId))
  const workspace = workspaceQuery.data

  return (
    <Stack>
      <PageHeader title={title} leftSection={logo} {...(kind && { kind })}>
        {workspace && renderAdd ? renderAdd(workspace) : null}
      </PageHeader>

      {workspaceQuery.isError ? (
        <Alert color="red" title={t(($) => $.settings.loadErrorTitle)}>
          {t(($) => $.settings.loadErrorTitle)}
        </Alert>
      ) : null}

      {workspaceQuery.isLoading ? <BlockSkeleton /> : null}

      {workspace ? children(workspace) : null}
    </Stack>
  )
}
