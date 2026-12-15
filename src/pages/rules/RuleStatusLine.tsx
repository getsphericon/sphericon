import { Badge, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { StatusLine, StatusLineValue } from '../../components/StatusLine.tsx'
import type { SiteRuleResource, SiteRuleVersion } from '../../generated/site/types.gen.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { RuleActivityStateBadge } from './RuleActivityStateBadge.tsx'

// What the live version does, in words: its number, the events that fire it and its Actions in
// order, by name rather than as badges (as an Automation's status line says its own).
function LiveVersionLine({ version }: { version: SiteRuleVersion }) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  return (
    <>
      <Text size="sm">{t(($) => $.rules.liveVersion, { number: version.number })}</Text>
      <Text size="sm">
        {t(($) => $.rules.firesOn)}{' '}
        <StatusLineValue>
          {version.triggerEvents.map((event) => labelOf(event)).join(', ')}
        </StatusLineValue>
      </Text>
      <Text size="sm">
        {t(($) => $.rules.then)}{' '}
        <StatusLineValue>
          {version.actions
            .map((action) =>
              action.tag
                ? `${t(($) => $.rules.actionType[action.type])}: ${action.tag}`
                : t(($) => $.rules.actionType[action.type]),
            )
            .join(', ')}
        </StatusLineValue>
      </Text>
    </>
  )
}

// A Rule's status line, on its page and its edit page (docs/standards/ui.md, "Page header"): its
// status, what its live version does, or that it is not published yet, and when it last changed.
export function RuleStatusLine({
  rule,
}: {
  rule: Pick<SiteRuleResource, 'activityState' | 'discardedAt' | 'live' | 'updatedAt'>
}) {
  const { t } = useTranslation()
  return (
    <StatusLine
      status={
        rule.discardedAt ? (
          <Badge variant="light" color="red">
            {t(($) => $.rules.statusDeleted)}
          </Badge>
        ) : (
          <RuleActivityStateBadge rule={rule} />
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
