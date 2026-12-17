import { Select, Stack } from '@mantine/core'
import type { ComboboxItem } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { EditorSenderSetup } from '../../components/sending-setup/EditorSenderSetup.tsx'
import { useBoundField } from '../../forms/useBoundField.ts'
import type { IntegrationChannel, SiteIntegrationResource } from '../../generated/site/types.gen.ts'
import { DEFAULT_SENDER } from './useBroadcastSender.ts'

// Keep a retired route selected while allowing the author to move to another sender or default.
export function SenderSelect({
  channel,
  options,
  selected,
}: {
  channel: IntegrationChannel
  options: ComboboxItem[]
  selected: SiteIntegrationResource | undefined
}) {
  const { t } = useTranslation()
  const { field, error } = useBoundField<string | null>()
  return (
    <Stack gap="xs">
      <Select
        name={field.name}
        label={t(($) => $.broadcasts.integrationLabel)}
        data={options}
        value={field.state.value ?? DEFAULT_SENDER}
        onChange={(value) => field.handleChange(value === DEFAULT_SENDER ? null : value)}
        allowDeselect={false}
        error={error}
      />
      <EditorSenderSetup channel={channel} sender={selected} onSelect={field.handleChange} />
    </Stack>
  )
}
