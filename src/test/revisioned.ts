import { HttpResponse } from 'msw'

// revisioned is a record a fake server keeps as /site does (ADR 0205): a console write names no
// revision and is written as it comes, the last write winning, and each write moves the revision
// (ADR 0119). A test's handlers answer from it, so the test itself never branches on a revision
// (review rule 14).
export function revisioned<T extends { revision: number }>(initial: T) {
  let stored = initial
  return {
    get current() {
      return stored
    },
    // Another writer changes the record: its revision moves on.
    changeElsewhere(change: Partial<T>) {
      stored = { ...stored, ...change, revision: stored.revision + 1 }
    },
    // The answer to a write: the stored record with `change` applied and its revision moved,
    // answered as `answer` builds it (the record itself by default).
    write(
      change: (current: T) => Partial<T>,
      answer: (current: T) => Response = (current) => HttpResponse.json(current),
    ) {
      stored = { ...stored, ...change(stored), revision: stored.revision + 1 }
      return answer(stored)
    },
  }
}
