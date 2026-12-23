import { useState } from 'react'

import { withoutRefusedField, withUnplaced } from './refusedNodes.ts'
import type { NodeRefusal } from './refusedNodes.ts'

// The nodes the last refused Save is about, each with the server's messages: shown on the node and
// in its panel until what they are about is edited or Save is run again.
export function useRefusedNodes() {
  const [refused, setRefused] = useState<ReadonlyMap<string, NodeRefusal>>(new Map())
  // Changes the node's refusal, if it has one; null drops it.
  const update = (id: string, change: (refusal: NodeRefusal) => NodeRefusal | null) =>
    setRefused((current) => {
      const refusal = current.get(id)
      if (refusal === undefined) {
        return current
      }
      const next = new Map(current)
      const left = change(refusal)
      if (left === null) {
        next.delete(id)
      } else {
        next.set(id, left)
      }
      return next
    })
  return {
    refused,
    refuse: setRefused,
    // What an edit leaves of the node's refusal (withoutRefusedField): the field edited, null for
    // the node as a whole.
    unrefuse: (id: string, field: string | null) =>
      update(id, (refusal) => withoutRefusedField(refusal, field)),
    // The messages of a node's refusal that its panel has no field to show are the node's own.
    demote: (id: string, unplaced: Record<string, string[]>) =>
      update(id, (refusal) => withUnplaced(refusal, unplaced)),
  }
}
