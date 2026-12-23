import { Group, Stack, Text, ThemeIcon } from '@mantine/core'
import { IconArrowRight, IconBolt } from '@tabler/icons-react'
import { Fragment } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { EventActionName } from '../../components/EventActionName.tsx'
import { Icon } from '../../components/Icon.tsx'
import type { SiteRuleVersion } from '../../generated/site-orval/models.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { useRuleActionsText } from './ruleActionText.ts'

// A line of the cell after its dimmed icon, cut at the column's edge.
function Line({ icon, children }: { icon: ReactNode; children: ReactNode }) {
  return (
    <Group gap={6} wrap="nowrap">
      <ThemeIcon variant="transparent" c="dimmed" size="sm">
        {icon}
      </ThemeIcon>
      {children}
    </Group>
  )
}

// A Trigger event: a System event by its words, its code on hover; a customer's own as tracked, with
// "(custom)" after it, as the Automation list's Trigger says "Custom event" under it.
function TriggerEvent({ action }: { action: string }) {
  const { t } = useTranslation()
  if (useEventActionLabel()(action) !== action) {
    return <EventActionName action={action} />
  }
  return (
    <>
      {action}{' '}
      <Text span inherit c="dimmed">
        {t(($) => $.rules.customEventMark)}
      </Text>
    </>
  )
}

// RuleDoesCell is what a Rule does, in two lines: the events that fire it, any one of them, and the
// Actions it then runs, in order. It reads the live version, else the draft of a Rule never published.
export function RuleDoesCell({ version }: { version: SiteRuleVersion }) {
  const { t } = useTranslation()
  const actionsText = useRuleActionsText()
  const actions = actionsText(version.actions)
  return (
    <Stack gap={2}>
      <Line icon={<Icon icon={IconBolt} />}>
        <Text span inherit truncate="end">
          {version.triggerEvents.map(({ selection: { action } }, index) => (
            <Fragment key={action}>
              {index > 0 ? ` ${t(($) => $.rules.or)} ` : null}
              <TriggerEvent action={action} />
            </Fragment>
          ))}
        </Text>
      </Line>
      <Line icon={<Icon icon={IconArrowRight} />}>
        <Text span size="sm" c="dimmed" truncate="end" title={actions}>
          {actions}
        </Text>
      </Line>
    </Stack>
  )
}
