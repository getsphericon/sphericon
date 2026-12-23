import { useRef } from 'react'
import type { RefCallback, RefObject } from 'react'
import { flushSync } from 'react-dom'

// What a list's rows are removed through: its TanStack Form array field (`mode="array"`), or the
// removal of a list that is no such field.
interface RowList {
  removeValue: (row: number) => void
}

interface RowRemoval {
  // The list's Add button, which takes the focus when no Remove can.
  addRef: RefObject<HTMLButtonElement | null>
  // The props of the Remove button of a row.
  removeProps: (
    list: RowList,
    row: number,
  ) => { ref: RefCallback<HTMLButtonElement>; onClick: () => void }
}

// The removal of a row of a form's list, which keeps the focus in the list (WCAG 2.4.3, Focus Order;
// docs/standards/ui.md, "Forms and validation"). The pressed Remove leaves the page with its row (the
// last one where rows are keyed by their place, any where they have keys of their own) or is disabled
// on the only row left: the focus would then fall to the page's body and a keyboard user would start
// again from the top. Once the row is gone (flushSync), the focus goes to the Remove of the row now in
// its place, else of the row now last, else to Add.
export function useRowRemoval(): RowRemoval {
  const addRef = useRef<HTMLButtonElement>(null)
  const removes = useRef(new Map<number, HTMLButtonElement>())
  return {
    addRef,
    removeProps: (list, row) => ({
      ref: (button) => {
        if (button === null) {
          removes.current.delete(row)
        } else {
          removes.current.set(row, button)
        }
      },
      onClick: () => {
        flushSync(() => list.removeValue(row))
        const remove = removes.current.get(row) ?? removes.current.get(row - 1)
        const next = remove === undefined || remove.disabled ? addRef.current : remove
        next?.focus()
      },
    }),
  }
}
