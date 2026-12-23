import { Text } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { EventActionName } from '../../components/EventActionName.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { StatusLine, StatusLineValue } from '../../components/StatusLine.tsx'
import type {
  AutomationVersion,
  SiteAutomationResource,
} from '../../generated/site-orval/models.ts'
import { Route as automationsRoute } from '../../routes/workspaces/$workspaceId/automations.tsx'
import { Route as workspaceRoute } from '../../routes/workspaces/$workspaceId/route.tsx'
import { AutomationStatus } from './AutomationStatus.tsx'

// The live version on the status line, in words: its number, what enrolls a contact and its goal,
// the events by name rather than as badges.
function LiveVersionLine({ version }: { version: AutomationVersion }) {
  const { t } = useTranslation()
  return (
    <>
      <Text size="sm">{t(($) => $.automations.liveVersion, { number: version.number })}</Text>
      {version.trigger.kind === 'event' ? (
        <Text size="sm">
          {t(($) => $.automations.report.enrollsOn)}{' '}
          <StatusLineValue>
            <EventActionName action={version.trigger.selection.action} />
          </StatusLineValue>
        </Text>
      ) : null}
      {version.trigger.kind === 'date' && (
        <Text size="sm">{t(($) => $.automations.report.enrollsOnDate)}</Text>
      )}
      {version.goalEvent === null ? null : (
        <Text size="sm">
          {t(($) => $.automations.report.goal)}{' '}
          <StatusLineValue>
            <EventActionName action={version.goalEvent.selection.action} />
          </StatusLineValue>
        </Text>
      )}
    </>
  )
}

// The header of an Automation's builder and report, and its status line under it: its status, what
// its live version does and when it last changed (docs/standards/ui.md, "Page header").
export function AutomationHeader({
  automation,
  editing = false,
  children,
}: {
  automation: SiteAutomationResource
  // The builder: its title says it is the edit page.
  editing?: boolean
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  return (
    <>
      <PageHeader
        title={editing ? t(($) => $.actions.editNamed, { name: automation.name }) : automation.name}
        description="automations"
        trail={
          <AnchorLink to={automationsRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.automations)}
          </AnchorLink>
        }
      >
        {children}
      </PageHeader>
      <StatusLine
        status={<AutomationStatus automation={automation} />}
        updatedAt={automation.updatedAt}
      >
        {automation.live ? (
          <LiveVersionLine version={automation.live} />
        ) : (
          <Text size="sm">{t(($) => $.draft.notPublished)}</Text>
        )}
      </StatusLine>
    </>
  )
}
