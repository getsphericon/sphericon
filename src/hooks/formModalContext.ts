import { createContext, useContext, useEffect } from 'react'

// What a form and a dialog tell the FormModal (`src/components/FormModal.tsx`) they are inside of.
export interface FormModalContextValue {
  // The close the person asks for: it asks first while a form of the modal holds edits.
  close: () => void
  // Each holds until the function it returns is called.
  holdUnsaved: () => () => void
  holdCovered: () => () => void
}

export const FormModalContext = createContext<FormModalContextValue | null>(null)

// Says that the modal around holds something closing it would drop. SaveForm says it for every
// form; a modal's input outside a form says it itself.
export function useUnsavedInModal(unsaved: boolean) {
  const hold = useContext(FormModalContext)?.holdUnsaved
  useEffect(() => (unsaved ? hold?.() : undefined), [unsaved, hold])
}

// Says that a dialog is open over the modal around, which then leaves Escape to that dialog:
// Mantine gives the key to every open Modal.
export function useCoversModal(covering: boolean) {
  const hold = useContext(FormModalContext)?.holdCovered
  useEffect(() => (covering ? hold?.() : undefined), [covering, hold])
}

// What a Cancel button does: in a modal, the close the person asks for; on a page, `onCancel`.
export function useModalCancel(onCancel: (() => void) | undefined) {
  const modal = useContext(FormModalContext)
  return onCancel && (modal?.close ?? onCancel)
}
