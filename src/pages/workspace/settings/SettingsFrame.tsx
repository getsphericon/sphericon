import { Alert, Stack } from '@mantine/core'
import { useQuery } from '@tanstack/react-query'
import type { ReactElement, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { PageConcept } from '../../../components/pageConcepts.ts'
import { PageHeader } from '../../../components/PageHeader.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import type { SiteWorkspaceResource } from '../../../generated/site-orval/models.ts'
import { workspaceOptions } from '../../../utils/workspace.ts'

// SettingsFrame is the chrome every settings page shares, and Results and the Control group in Analytics: its title, with the page's add control
// (an AddButton) beside it, or the pages it is under when it is of one resource (its `logo` and `trail`), then the loaded workspace handed to `children` (or the load error / spinner while
// it is not there).
export function SettingsFrame({
  workspaceId,
  title,
  trail,
  description,
  logo,
  renderAdd,
  renderStatus,
  children,
}: {
  workspaceId: string
  title: string
  trail?: ReactElement | ReactElement[]
  description?: PageConcept
  logo?: ReactNode
  renderAdd?: (workspace: SiteWorkspaceResource) => ReactNode
  // The status of the resource the page is of, beside its name.
  renderStatus?: (workspace: SiteWorkspaceResource) => ReactNode
  children: (workspace: SiteWorkspaceResource) => ReactNode
}) {
  const { t } = useTranslation()
  const workspaceQuery = useQuery(workspaceOptions(workspaceId))
  const workspace = workspaceQuery.data

  return (
    <Stack>
      <PageHeader
        title={title}
        leftSection={logo}
        rightSection={workspace && renderStatus ? renderStatus(workspace) : null}
        description={description}
        {...(trail && { trail })}
      >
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
