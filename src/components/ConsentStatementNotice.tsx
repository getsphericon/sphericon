import { Alert } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { Route as generalRoute } from '../routes/workspaces/$workspaceId/settings/index.tsx'
import { workspaceOptions } from '../utils/workspace.ts'
import { QueryBoundary } from './QueryBoundary.tsx'
import { AnchorLink } from './RouterLink.tsx'

interface ConsentStatementNoticeProps {
  workspaceId: string
}

// ConsentStatementNotice is the Content check of the Workspace's missing Consent statement (ADR
// 0268): marketing email is not scheduled, sent or published until an Owner or Admin states that the
// list agreed to receive it, so the email editor says so before it is refused, with a link to the
// setting. A Test send still goes out.
export function ConsentStatementNotice(props: ConsentStatementNoticeProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary fallback={null} errorTitle={t(($) => $.consentStatementNotice.loadError)}>
      <Notice {...props} />
    </QueryBoundary>
  )
}

// Notice renders nothing while the statement is not required.
function Notice({ workspaceId }: ConsentStatementNoticeProps) {
  const { t } = useTranslation()
  const { data: workspace } = useSuspenseQuery(workspaceOptions(workspaceId))
  if (!workspace?.consentStatementRequired) {
    return null
  }
  return (
    <Alert color="yellow" variant="light">
      {t(($) => $.consentStatementNotice.text)}{' '}
      <AnchorLink to={generalRoute.to} params={{ workspaceId }}>
        {t(($) => $.consentStatementNotice.link)}
      </AnchorLink>
    </Alert>
  )
}
