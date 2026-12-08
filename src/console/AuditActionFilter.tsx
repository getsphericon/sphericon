import { useTranslation } from 'react-i18next'

import { FilterSelect } from '../components/FilterInputs.tsx'
import { useAuditActionLabel } from '../hooks/useAuditActionLabel.ts'
import { labelledActionFilter } from '../utils/actionFilter.ts'

export function AuditActionFilter({
  actions,
  value,
  onChange,
}: {
  actions: string[]
  value: string | null
  onChange: (action: string | null) => void
}) {
  const { t } = useTranslation()
  const labelOf = useAuditActionLabel()
  const label = t(($) => $.console.instance.auditLog.action)
  return (
    <FilterSelect
      size="grid-toolbar"
      filter={labelledActionFilter}
      searchable
      clearable
      aria-label={label}
      placeholder={t(($) => $.settings.auditLog.anyAction)}
      value={value}
      onChange={onChange}
      data={actions.map((action) => ({ value: action, label: labelOf(action) }))}
    />
  )
}
