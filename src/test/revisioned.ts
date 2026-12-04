import { HttpResponse } from 'msw'

import { problem } from './problem.ts'

// revisioned is a record a fake server keeps as the API does (ADR 0119): a write names the revision
// it was made on, a stale one is refused with revision_changed, and an accepted one moves the
// revision. A test's handlers answer from it, so the test itself never branches on a revision
// (review rule 14).
export function revisioned<T extends { revision: number }>(initial: T) {
  let stored = initial
  // The revisions of the writes refused as stale, in order.
  const refused: number[] = []
  return {
    get current() {
      return stored
    },
    refused,
    // Another writer changes the record: its revision moves on.
    changeElsewhere(change: Partial<T>) {
      stored = { ...stored, ...change, revision: stored.revision + 1 }
    },
    // The answer to a write made on `revision`: the stored record with `change` applied and its
    // revision moved, answered as `answer` builds it (the record itself by default), or a
    // revision_changed refusal when `revision` is not the stored one.
    write(
      revision: number,
      change: (current: T) => Partial<T>,
      answer: (current: T) => Response = (current) => HttpResponse.json(current),
    ) {
      if (revision !== stored.revision) {
        refused.push(revision)
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      stored = { ...stored, ...change(stored), revision: stored.revision + 1 }
      return answer(stored)
    },
  }
}
