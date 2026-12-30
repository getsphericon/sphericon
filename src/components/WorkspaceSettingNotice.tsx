import { Alert } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'

import type { SiteWorkspaceResource } from '../generated/site-orval/models.ts'
import type { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/_general/index.tsx'
import type { Route as privacyRoute } from '../routes/workspaces/$workspaceId/settings/privacy.tsx'
import { workspaceOptions } from '../utils/workspace.ts'
import { QueryBoundary } from './QueryBoundary.tsx'
import { AnchorLink } from './RouterLink.tsx'

interface WorkspaceSettingNoticeProps {
  workspaceId: string
  // missing is whether the Workspace lacks the setting; the notice renders nothing otherwise.
  missing: (workspace: SiteWorkspaceResource) => boolean
  text: string
  // The settings page that has the setting, and the words of the link to it.
  to: typeof generalRoute.to | typeof privacyRoute.to
  link: string
  loadError: string
}

// WorkspaceSettingNotice is the Content check of a setting the Workspace has not made yet: marketing
// email is refused until it is, so the email editor says so before the refusal, with a link to the
// settings page that has it. A Test send still goes out.
export function WorkspaceSettingNotice({ loadError, ...props }: WorkspaceSettingNoticeProps) {
  return (
    <QueryBoundary fallback={null} errorTitle={loadError}>
      <Notice {...props} />
    </QueryBoundary>
  )
}

function Notice({
  workspaceId,
  missing,
  text,
  to,
  link,
}: Omit<WorkspaceSettingNoticeProps, 'loadError'>) {
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  if (!workspace || !missing(workspace)) {
    return null
  }
  return (
    <Alert color="yellow" variant="light">
      {text}{' '}
      <AnchorLink to={to} params={{ workspaceId }}>
        {link}
      </AnchorLink>
    </Alert>
  )
}
