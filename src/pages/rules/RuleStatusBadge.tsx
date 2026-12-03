import { Badge } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import type { SiteRuleResource } from '../../generated/site/types.gen.ts'

// Whether a Rule fires: Active or Inactive, on the list and on its page.
export function RuleStatusBadge({ rule }: { rule: Pick<SiteRuleResource, 'status'> }) {
  const { t } = useTranslation()
  const active = rule.status === 'active'
  return (
    <Badge variant="light" color={active ? 'teal' : 'gray'}>
      {active ? t(($) => $.rules.statusActive) : t(($) => $.rules.statusInactive)}
    </Badge>
  )
}
