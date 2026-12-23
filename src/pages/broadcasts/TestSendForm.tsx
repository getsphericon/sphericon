import { Box, Button, Group, Popover } from '@mantine/core'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

// The test send opens from the editor's action row as a button, so the row holds buttons only and
// reads the same on every Channel that has one; the Channel's own form (where the preview goes) is
// in the dropdown. A test sends the saved Broadcast, so the button waits while the editor holds
// changes, as Send now does. The dropdown stays mounted while closed (`keepMounted`), so a typed
// address and the last result are there when it reopens.
export function TestSend({ disabled, children }: { disabled: boolean; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Popover position="top-start" width={360} trapFocus keepMounted>
      <Popover.Target>
        <Button variant="default" disabled={disabled}>
          {t(($) => $.broadcasts.testSendOpen)}
        </Button>
      </Popover.Target>
      <Popover.Dropdown>{children}</Popover.Dropdown>
    </Popover>
  )
}

// A test send form's field with its Send test button beside it, as the field's `inputContainer`.
export function TestSendRow({ pending, children }: { pending: boolean; children: ReactNode }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs" wrap="nowrap">
      <Box flex={1}>{children}</Box>
      <Button type="submit" variant="default" loading={pending}>
        {t(($) => $.broadcasts.testSendButton)}
      </Button>
    </Group>
  )
}
