import { Select } from '@mantine/core'
import { useTranslation } from 'react-i18next'

// ResultPicker picks the one Result a report answers for (ADR 0404). A select, since the list holds
// up to 20 of them. Its value is pickedResult's, so it is always one of the list.
export function ResultPicker({
  results,
  value,
  onChange,
}: {
  results: readonly { id: string; name: string }[]
  value: string
  onChange: (id: string) => void
}) {
  const { t } = useTranslation()
  return (
    <Select
      w={280}
      label={t(($) => $.workspaceResults.picker)}
      data={results.map(({ id, name }) => ({ value: id, label: name }))}
      value={value}
      allowDeselect={false}
      onChange={(id) => {
        if (id !== null) {
          onChange(id)
        }
      }}
    />
  )
}
