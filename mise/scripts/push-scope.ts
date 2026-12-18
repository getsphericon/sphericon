// The pure parts of the `pre-push` hook (check-push-scope.ts): what a direct push to `main` may
// carry. Documentation and one-file fixes land on `main` directly (AGENTS.md); contracts, schemas
// and the paths CODEOWNERS names go through a pull request.

const gitOptionsWithValue = new Set(['-C', '-c', '--git-dir', '--work-tree', '--namespace'])
const optionsWithValue = new Set(['-o', '--push-option', '--repo', '--receive-pack', '--exec'])

// The remote refs a `git push <command line>` updates. hk reads the pre-push stdin (the refs git
// pushes) itself and hands a step only the range (HK_FROM_REF..HK_TO_REF), so the destination is
// read from the command line of the `git push` that runs the hook. A line it cannot read as a push
// gives undefined: the caller then checks the range, since the hook cannot tell it is not main.
export function pushedRemoteRefs(argv: string[], currentBranch: string): string[] | undefined {
  if (!/(^|\/)git$/.test(argv[0] ?? '')) {
    return undefined
  }
  let push = 1
  while (argv[push]?.startsWith('-') === true) {
    push += gitOptionsWithValue.has(argv[push] ?? '') ? 2 : 1
  }
  if (argv[push] !== 'push') {
    return undefined
  }
  const positional: string[] = []
  let everything = false
  const rest = argv.slice(push + 1)
  for (let i = 0; i < rest.length; i++) {
    const arg = rest[i] ?? ''
    if (arg === '--all' || arg === '--mirror') {
      everything = true
    } else if (optionsWithValue.has(arg)) {
      i++
    } else if (!arg.startsWith('-')) {
      positional.push(arg)
    }
  }
  if (everything) {
    return ['refs/heads/main']
  }
  const refspecs = positional.slice(1)
  if (refspecs.length === 0) {
    return [`refs/heads/${currentBranch}`]
  }
  return refspecs.flatMap((refspec) => {
    const [source, destination] = refspec.replace(/^\+/, '').split(':')
    const name = destination ?? source
    if (name === undefined || name === '' || destination === '' || source === '') {
      return []
    }
    const branch = name === 'HEAD' ? currentBranch : name
    return [branch.startsWith('refs/') ? branch : `refs/heads/${branch}`]
  })
}

// The paths of a CODEOWNERS file, without the owners and the comments.
export function codeownersPatterns(codeowners: string): string[] {
  return codeowners
    .split('\n')
    .map((line) => line.replace(/#.*/, '').trim().split(/\s+/)[0] ?? '')
    .filter((pattern) => pattern !== '')
}

function patternRegExp(pattern: string): RegExp {
  const directory = pattern.endsWith('/')
  const body = directory ? pattern.slice(0, -1) : pattern
  const anchored = body.startsWith('/') || body.includes('/')
  const source = body
    .replace(/^\//, '')
    .split('*')
    .map((part) => part.replace(/[.+?^${}()|[\]\\]/g, '\\$&'))
    .join('[^/]*')
  // A pattern without a slash matches at any depth; one that names a directory (or a file that
  // happens to be one) covers everything under it.
  return new RegExp(`^${anchored ? '' : '(?:.*/)?'}${source}(?:/.*)?$`)
}

export function matchesCodeowners(file: string, patterns: string[]): boolean {
  return patterns.some((pattern) => patternRegExp(pattern).test(file))
}

const contractPrefixes = ['typespec/', 'ent/schema/']

function isMarkdown(file: string): boolean {
  return file.endsWith('.md')
}

// Undefined when the files may land directly; the reason a pull request is needed otherwise.
export function refusalReason(files: string[], codeownersPaths: string[]): string | undefined {
  const contract = files.find((file) => contractPrefixes.some((prefix) => file.startsWith(prefix)))
  if (contract !== undefined) {
    return `touches ${contract}, a contract or schema`
  }
  const owned = files.find((file) => matchesCodeowners(file, codeownersPaths))
  if (owned !== undefined) {
    return `touches ${owned}, a path CODEOWNERS names`
  }
  const code = files.filter((file) => !isMarkdown(file))
  if (code.length > 1) {
    return `changes ${code.length} files that are not Markdown`
  }
  return undefined
}

export function refusalMessage(reason: string): string {
  return (
    `direct push to main is for docs and one-file fixes; this push ${reason}: ` +
    'open a pull request with mise run land'
  )
}
