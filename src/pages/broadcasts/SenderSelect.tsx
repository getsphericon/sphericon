import { Select } from '@mantine/core'
import type { ComboboxItem } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { useBoundField } from '../../forms/useBoundField.ts'
import { DEFAULT_SENDER } from './useBroadcastSender.ts'

// Keep a retired route selected while allowing the author to move to another sender or default.
export function SenderSelect({ options }: { options: ComboboxItem[] }) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string | null>()
  return (
    <Select
      name={field.name}
      label={t(($) => $.broadcasts.integrationLabel)}
      data={options}
      value={field.state.value ?? DEFAULT_SENDER}
      onChange={(value) => field.handleChange(value === DEFAULT_SENDER ? null : value)}
      allowDeselect={false}
      error={error}
    />
  )
}
