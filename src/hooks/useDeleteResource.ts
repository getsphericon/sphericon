import type { ReactNode } from 'react'

import { useConfirmation } from './useConfirmation.tsx'

interface DeleteResourceOptions {
  remove: (id: string) => void
  consequence: ReactNode
  title?: ReactNode
  confirmLabel?: ReactNode
}

// Confirm the resource removal. Passing its name asks for additional typed confirmation.
export function useDeleteResource({
  remove,
  consequence,
  title,
  confirmLabel,
}: DeleteResourceOptions) {
  const confirmDelete = useConfirmation()

  return (id: string, typedName?: string) =>
    confirmDelete({
      title,
      description: consequence,
      confirmLabel,
      typedName,
      onConfirm: () => remove(id),
    })
}
