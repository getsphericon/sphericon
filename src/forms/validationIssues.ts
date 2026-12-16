import type { core } from 'zod'

interface ValidationIssue {
  path: PropertyKey[]
  message: string
}

export function isUnionIssue(issue: unknown): issue is core.$ZodIssueInvalidUnion {
  return (
    typeof issue === 'object' &&
    issue !== null &&
    'code' in issue &&
    issue.code === 'invalid_union' &&
    'errors' in issue &&
    Array.isArray(issue.errors)
  )
}

// The generator uses an ordinary union when a discriminated member is lazy. In that case
// Zod reports errors for all members together. Keep the errors from the member whose kind
// matched, carrying its field path through each level of the union.
export function leafIssues(issues: readonly core.$ZodIssue[]): ValidationIssue[] {
  return issues.flatMap((issue): ValidationIssue[] => {
    const own =
      issue.code === 'invalid_union' &&
      issue.errors.some((branch) => branch.some(({ path }) => path[0] === 'kind'))
        ? issue.errors.find((branch) => branch.every(({ path }) => path[0] !== 'kind'))
        : undefined
    return own === undefined
      ? [{ path: issue.path, message: issue.message }]
      : leafIssues(own).map(({ path, message }) => ({ path: [...issue.path, ...path], message }))
  })
}
