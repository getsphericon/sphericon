import { Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import { StatusLine, StatusLineValue } from '../../components/StatusLine.tsx'
import type { SiteRuleResource, SiteRuleVersion } from '../../generated/site-orval/models.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { formatList } from '../../utils/list.ts'
import { useRuleActionsText } from './ruleActionText.ts'
import { RuleStatus } from './RuleStatus.tsx'

// What the live version does, in words: its number, the events that fire it and its Actions in
// order, by name rather than as badges (as an Automation's status line says its own).
function LiveVersionLine({ version }: { version: SiteRuleVersion }) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const actionsText = useRuleActionsText()
  return (
    <>
      <Text size="sm">{t(($) => $.rules.liveVersion, { number: version.number })}</Text>
      <Text size="sm">
        {t(($) => $.rules.firesOn)}{' '}
        <StatusLineValue>
          {formatList(version.triggerEvents.map(({ selection }) => labelOf(selection.action)))}
        </StatusLineValue>
      </Text>
      <Text size="sm">
        {t(($) => $.rules.then)} <StatusLineValue>{actionsText(version.actions)}</StatusLineValue>
      </Text>
    </>
  )
}

// A Rule's status line, on its page and its edit page (docs/standards/ui.md, "Page header"): its
// status, what its live version does, or that it is not published yet, and when it last changed.
export function RuleStatusLine({
  rule,
}: {
  // contractcopy-ignore-next-line -- these are resource property names, not Path preview version values.
  rule: Pick<SiteRuleResource, 'activityState' | 'discardedAt' | 'live' | 'draft' | 'updatedAt'>
}) {
  const { t } = useTranslation()
  return (
    <StatusLine
      status={
        rule.discardedAt ? (
          <StatusIndicator type="stopped">{t(($) => $.rules.statusDeleted)}</StatusIndicator>
        ) : (
          <RuleStatus rule={rule} />
        )
      }
      updatedAt={rule.updatedAt}
    >
      {rule.live ? (
        <LiveVersionLine version={rule.live} />
      ) : (
        <Text size="sm">{t(($) => $.draft.notPublished)}</Text>
      )}
    </StatusLine>
  )
}
