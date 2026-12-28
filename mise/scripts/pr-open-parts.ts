// The pure parts of `mise run pr:open` (pr-open.ts): how a rebase conflict reads and the exit status of a
// failed child.

// `git check-attr -z linguist-generated -- <files>` prints path, attribute, value, each NUL-ended.
export function generatedFiles(checkAttrOutput: string): Set<string> {
  const fields = checkAttrOutput.split('\0')
  const generated = new Set<string>()
  for (let i = 0; i + 2 < fields.length; i += 3) {
    if (fields[i + 2] === 'true') {
      generated.add(fields[i] ?? '')
    }
  }
  return generated
}

export function conflictMessage(conflicted: string[], generated: Set<string>): string {
  const lines = [
    'pr:open: rebase onto origin/main stopped on conflicts in:',
    ...conflicted.map((f) => `  ${f}`),
  ]
  if (conflicted.length > 0 && conflicted.every((file) => generated.has(file))) {
    lines.push(
      'all of them are generated (.gitattributes linguist-generated): do not merge them by hand.',
      '  1. `git checkout --ours -- <files>` (or --theirs: either side will do)',
      '  2. rerun the matching `mise run generate:*` (`mise run generate` regenerates everything)',
      '  3. `git add <files> && git rebase --continue`',
      '  4. run `mise run pr:open` again',
    )
  } else {
    lines.push(
      'resolve them, `git add` them, `git rebase --continue`, then run `mise run pr:open` again',
      '(`git rebase --abort` gives up the rebase).',
    )
  }
  return lines.join('\n')
}

// The exit status of a failed child process (execFileSync's error), 1 when it has none.
export function exitStatus(error: unknown): number {
  const status =
    typeof error === 'object' && error !== null ? Reflect.get(error, 'status') : undefined
  return typeof status === 'number' && status !== 0 ? status : 1
}
