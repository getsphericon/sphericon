import { Stack, Text } from '@mantine/core'
import { modals } from '@mantine/modals'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { TypedConfirmation } from '../components/TypedConfirmation.tsx'

interface ConfirmationOptions {
  // The action's verb and the type of the record: "Delete template" (docs/standards/ui.md, "Deleting").
  title: ReactNode
  // The record the action is about, shown in bold above the consequence: its name, or what its row
  // shows when it has none. Left out for the Workspace or the page as a whole. With `typedName` the
  // field that asks to type the name shows it, and this one is not drawn.
  name?: ReactNode
  // What the action does and what to do first, in the resource's own words. Required: there is
  // no generic text (docs/standards/ui.md, "Deleting").
  description: ReactNode
  confirmLabel?: ReactNode
  cancelLabel?: ReactNode
  // The additional confirmation: the confirm button stays disabled until this exact name is typed.
  // For a deletion that cannot be undone, or a credential or endpoint something live depends on.
  typedName?: string | undefined
  onConfirm: () => void
}

export function useConfirmation() {
  const { t } = useTranslation()

  return ({
    title,
    name,
    description,
    confirmLabel,
    cancelLabel,
    typedName,
    onConfirm,
  }: ConfirmationOptions) => {
    const resolvedLabel = confirmLabel ?? t(($) => $.actions.delete)

    if (typedName === undefined) {
      modals.openConfirmModal({
        title,
        children: (
          <Stack gap="xs">
            {name === undefined ? null : <Text variant="strong">{name}</Text>}
            <Text>{description}</Text>
          </Stack>
        ),
        labels: { cancel: cancelLabel ?? t(($) => $.actions.cancel), confirm: resolvedLabel },
        onConfirm,
      })
      return
    }

    const id = modals.open({
      title,
      children: (
        <TypedConfirmation
          warning={description}
          inputLabel={t(($) => $.confirmations.typeToConfirm, { name: typedName })}
          name={typedName}
          confirmLabel={resolvedLabel}
          onCancel={() => modals.close(id)}
          onConfirm={() => {
            modals.close(id)
            onConfirm()
          }}
        />
      ),
    })
  }
}
