import { HttpResponse } from 'msw'

import { problem } from './problem.ts'

// revisioned is a record a fake server keeps as the API does (ADR 0119): a write that names the
// revision it was made on is refused with revision_changed when that one is stale, one that names
// none is written as it comes, the last write winning (ADR 0205), and an accepted one moves the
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
    // revision_changed refusal when `revision` is given and is not the stored one.
    write(
      revision: number | undefined,
      change: (current: T) => Partial<T>,
      answer: (current: T) => Response = (current) => HttpResponse.json(current),
    ) {
      if (revision !== undefined && revision !== stored.revision) {
        refused.push(revision)
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      stored = { ...stored, ...change(stored), revision: stored.revision + 1 }
      return answer(stored)
    },
  }
}
