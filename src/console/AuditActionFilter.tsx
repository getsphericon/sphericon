import { useNavigate } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { SelectChip } from '../components/FilterInputs.tsx'
import { useAuditActionLabel } from '../hooks/useAuditActionLabel.ts'
import { labelledActionFilter } from '../utils/actionFilter.ts'

// The action filter of an audit log, kept in the route's search: a change of it starts again from the
// first page.
export function AuditActionFilter({ actions, value }: { actions: string[]; value: string | null }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const labelOf = useAuditActionLabel()
  return (
    <SelectChip
      label={t(($) => $.console.instance.auditLog.action)}
      shown={value === null ? null : labelOf(value)}
      filter={labelledActionFilter}
      placeholder={t(($) => $.settings.auditLog.anyAction)}
      value={value}
      onChange={(next) =>
        void navigate({
          to: '.',
          search: (prev) => ({ ...prev, action: next ?? undefined, page: 1 }),
        })
      }
      data={actions.map((action) => ({ value: action, label: labelOf(action) }))}
    />
  )
}
