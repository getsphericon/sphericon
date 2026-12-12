import { Button, Group, Modal, Stack } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconFilter } from '@tabler/icons-react'
import { useTranslation } from 'react-i18next'

import type { ConditionDraft } from './condition.ts'
import { emptyGroup } from './condition.ts'
import type { ValueEditorContext } from './valueEditorContext.ts'

interface LineFilterButtonProps {
  context: ValueEditorContext
  // The filter of the Orders' lines as the value holds it, none when it tests nothing.
  filter: ConditionDraft | undefined
  onChange: (filter: ConditionDraft) => void
}

// LineFilterButton is the button of an order test's value editor that opens the filter of the
// lines of the Orders it reads (ADR 0162), edited in a modal as an event test's filter is. It shows
// nothing where the builder offers no line filter editor.
export function LineFilterButton({ context, filter, onChange }: LineFilterButtonProps) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure(false)
  const { lineFilterEditor: Editor, workspaceId } = context
  if (Editor === undefined || workspaceId === undefined) {
    return null
  }
  const tests = filter?.entries.length ?? 0
  return (
    <>
      <Button variant="subtle" leftSection={<IconFilter size={16} />} onClick={open}>
        {tests === 0
          ? t(($) => $.segments.lineFilterButton)
          : t(($) => $.segments.lineFilterTests, { count: tests })}
      </Button>
      <Modal opened={opened} onClose={close} size="xl" title={t(($) => $.segments.lineFilterTitle)}>
        <Stack>
          <Editor
            workspaceId={workspaceId}
            label={t(($) => $.segments.lineFilterTitle)}
            value={filter ?? emptyGroup}
            onChange={onChange}
          />
          <Group justify="flex-end">
            <Button onClick={close}>{t(($) => $.segments.lineFilterDone)}</Button>
          </Group>
        </Stack>
      </Modal>
    </>
  )
}
