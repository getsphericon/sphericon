import { DataList } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteRuleVersion } from '../../generated/site-orval/models.ts'
import { useEventActionLabel } from '../../hooks/useEventActionLabel.ts'
import { formatList } from '../../utils/list.ts'
import { useRuleActionsText } from './ruleActionText.ts'

// What a Rule's live version does: the events that fire it and its Actions in order.
export function RuleFacts({ version }: { version: SiteRuleVersion }) {
  const { t } = useTranslation()
  const labelOf = useEventActionLabel()
  const actionsText = useRuleActionsText()
  return (
    <DataList>
      <DataList.Item>
        <DataList.ItemLabel>{t(($) => $.rules.firesOn)}</DataList.ItemLabel>
        <DataList.ItemValue>
          {formatList(version.triggerEvents.map(({ selection }) => labelOf(selection.action)))}
        </DataList.ItemValue>
      </DataList.Item>
      <DataList.Item>
        <DataList.ItemLabel>{t(($) => $.rules.then)}</DataList.ItemLabel>
        <DataList.ItemValue>{actionsText(version.actions)}</DataList.ItemValue>
      </DataList.Item>
    </DataList>
  )
}
