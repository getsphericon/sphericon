import { useTranslation } from 'react-i18next'

import type { SiteRuleAction } from '../../generated/site-orval/models.ts'
import { formatList } from '../../utils/list.ts'

// useRuleActionsText says a Rule's Actions in order, by name, each tag Action with its tag: one line
// for its list row and its status line, so both say it the same way.
export function useRuleActionsText() {
  const { t } = useTranslation()
  return (actions: SiteRuleAction[]) =>
    formatList(
      actions.map((action) =>
        action.tag
          ? `${t(($) => $.rules.actionType[action.type])}: ${action.tag}`
          : t(($) => $.rules.actionType[action.type]),
      ),
    )
}
