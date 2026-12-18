// The pure parts of `mise run land` (land.ts): which of the cheap local checks a changed-file list
// triggers, what the pull request body says about them, and how a rebase conflict reads.

export interface Plan {
  // check:vet and check:be: any Go file changed (they pick the packages themselves).
  go: boolean
  // check:copies: its inputs are the Go and TypeScript sources, the fixtures, the contracts and the
  // click-to-load rule (internal/contractcopy).
  copies: boolean
  // check:fe is not run here (tsc and oxlint cover the whole project); the plan only says it was
  // left to CI.
  frontend: boolean
}

function isTypeScript(file: string): boolean {
  return file.endsWith('.ts') || file.endsWith('.tsx')
}

function isGoSource(file: string): boolean {
  return file.endsWith('.go') && !file.split('/').includes('testdata')
}

export function planFor(files: string[]): Plan {
  return {
    go: files.some((file) => file.endsWith('.go')),
    copies: files.some(
      (file) =>
        isGoSource(file) ||
        isTypeScript(file) ||
        (file.startsWith('fixtures/') && file.endsWith('.yml')) ||
        (file.startsWith('openapi/') && file.endsWith('.openapi.json')) ||
        file.startsWith('ast-grep/rules/'),
    ),
    frontend: files.some(
      (file) =>
        (file.startsWith('src/') || file.startsWith('packages/') || file.startsWith('libs/')) &&
        (isTypeScript(file) || file.endsWith('.css')),
    ),
  }
}

// The `Evidence` line of the pull request body: what ran before the push, and what is left to CI.
export function evidenceLine(ran: string[], leftToCi: string[]): string {
  const left = leftToCi.length === 0 ? '' : `; left to CI: ${leftToCi.join(', ')}`
  return `ran locally before the push: ${ran.join(', ')}${left}; CI runs the full suites`
}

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
    'land: rebase onto origin/main stopped on conflicts in:',
    ...conflicted.map((f) => `  ${f}`),
  ]
  if (conflicted.length > 0 && conflicted.every((file) => generated.has(file))) {
    lines.push(
      'all of them are generated (.gitattributes linguist-generated): do not merge them by hand.',
      '  1. `git checkout --ours -- <files>` (or --theirs: either side will do)',
      '  2. rerun the matching `mise run generate:*` (`mise run generate` regenerates everything)',
      '  3. `git add <files> && git rebase --continue`',
      '  4. run `mise run land` again',
    )
  } else {
    lines.push(
      'resolve them, `git add` them, `git rebase --continue`, then run `mise run land` again',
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

// A change to a widely imported package would lint most of the repo on every land, through heavy.
export const maxLintPackages = 40

// The packages check:be lints: the changed ones and their importers, or the changed ones alone when
// that is more than maxLintPackages; `importersLeftToCi` is then how many packages that leaves out.
export function lintPackages(
  changed: string[],
  importers: string[],
): { packages: string[]; importersLeftToCi: number } {
  const all = [...new Set([...changed, ...importers])].toSorted()
  if (all.length <= maxLintPackages) {
    return { packages: all, importersLeftToCi: 0 }
  }
  return {
    packages: [...new Set(changed)].toSorted(),
    importersLeftToCi: all.length - new Set(changed).size,
  }
}
