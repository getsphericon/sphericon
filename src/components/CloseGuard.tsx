import { useModalCloseGuard } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { UnsavedChangesDialog } from './LeaveDialog.tsx'

// CloseGuard asks before the person closes the Modal around it with `unsaved` edits (ADR 0372):
// the close button, Escape, a click outside and a Cancel made by `useModalCloseGuard()`. A write
// closes its modal by setting `opened`, which Mantine asks no guard about. Outside a modal it does
// nothing. SaveForm renders it for every form; an input outside a form renders it itself.
export function CloseGuard({ unsaved }: { unsaved: boolean }) {
  const { t } = useTranslation()
  const [answer, setAnswer] = useState<(leave: boolean) => void>()
  useModalCloseGuard(
    (): boolean | Promise<boolean> =>
      !unsaved ||
      new Promise<boolean>((resolve) => {
        setAnswer(() => resolve)
      }),
  )
  const reply = (leave: boolean) => {
    setAnswer(undefined)
    answer?.(leave)
  }
  return (
    <UnsavedChangesDialog
      opened={answer !== undefined}
      message={t(($) => $.leave.message)}
      onStay={() => reply(false)}
      onDiscard={() => reply(true)}
    />
  )
}
