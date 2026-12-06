import { Text } from '@mantine/core'
import { modals } from '@mantine/modals'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { TypedConfirmation } from '../components/TypedConfirmation.tsx'

interface ConfirmationOptions {
  title?: ReactNode
  // What the action does and what to do first, in the resource's own words. Required: there is
  // no generic text (docs/standards/ui.md, "Deleting").
  description: ReactNode
  confirmLabel?: ReactNode
  cancelLabel?: ReactNode
  // The action deletes or loses what cannot be restored (a deletion, an erasure, a secret
  // regenerated): its button is red. Any other confirmation is in the default color
  // (docs/standards/ui.md, "Lists and tables"). The typed confirmation is always red.
  destructive?: boolean | undefined
  // The additional confirmation: the confirm button stays disabled until this exact name is typed.
  // For a deletion that cannot be undone, or a credential or endpoint something live depends on.
  typedName?: string | undefined
  onConfirm: () => void
}

export function useConfirmation() {
  const { t } = useTranslation()

  return ({
    title,
    description,
    confirmLabel,
    cancelLabel,
    destructive,
    typedName,
    onConfirm,
  }: ConfirmationOptions) => {
    const resolvedTitle = title ?? t(($) => $.confirmations.deleteTitle)
    const resolvedLabel = confirmLabel ?? t(($) => $.actions.delete)

    if (typedName === undefined) {
      modals.openConfirmModal({
        title: resolvedTitle,
        children: <Text>{description}</Text>,
        labels: { cancel: cancelLabel ?? t(($) => $.actions.cancel), confirm: resolvedLabel },
        confirmProps: destructive ? { color: 'red' } : {},
        onConfirm,
      })
      return
    }

    const id = modals.open({
      title: resolvedTitle,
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
