import { problem } from './problem.ts'

// The answers a fake keeps, given out without a branch in the test (review rule 14). A request the
// test planned no answer for is recorded and fails the test that made it (src/test/setup.tsx),
// rather than being answered with an empty fallback that lets a wrong run pass.

const unplanned: string[] = []

function refuse(what: string): never {
  unplanned.push(what)
  throw new Error(what)
}

// answerOf is the answer a fake keeps for `key`: a request's parameter (null when it is absent), a
// filter, an address.
export function answerOf<K, V>(answers: ReadonlyMap<K, V>, key: K): V {
  const answer = answers.get(key)
  if (answer === undefined) {
    return refuse(`no answer planned for ${JSON.stringify(key)}`)
  }
  return answer
}

// inTurn answers each request with the next of `answers`, in order: the first attempt, then the
// retry.
export function inTurn<T>(...answers: (() => T)[]): () => T {
  return () => {
    const next = answers.shift()
    if (next === undefined) {
      return refuse('no answer planned for one more request')
    }
    return next()
  }
}

// takeUnplanned empties the record of the requests the test planned no answer for.
export function takeUnplanned(): string[] {
  return unplanned.splice(0)
}

// revisionChanged is the refusal of a write that names a revision the record has moved past (ADR 0119).
export function revisionChanged() {
  return problem(409, { title: 'Changed', code: 'revision_changed' })
}
