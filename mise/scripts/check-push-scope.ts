// The `pre-push` hook (hk.pkl): refuses a push to `main` that is more than documentation or a
// one-file fix, since larger changes and those to contracts, schemas and CODEOWNERS paths go through
// a pull request (AGENTS.md). A push to any other ref passes.
//
// hk reads the pushed refs from the hook's stdin itself and gives a step the range it pushes
// (HK_FROM_REF..HK_TO_REF, origin/main for a new remote ref), not the remote ref, so the ref comes
// from the command line of the `git push` that runs the hook (pushedRemoteRefs). A push whose
// command line cannot be read is checked like a push to main.
import { execFileSync } from 'node:child_process'

import {
  codeownersPatterns,
  pushedRemoteRefs,
  refusalMessage,
  refusalReason,
} from './push-scope.ts'

function git(args: string[]): string {
  return execFileSync('git', args, { encoding: 'utf8' }).trim()
}

// The command line of the nearest ancestor process that is a `git push`.
function pushCommand(): string[] | undefined {
  let pid = process.ppid
  for (let depth = 0; depth < 8 && pid > 1; depth++) {
    const [ppid = '', ...argv] = execFileSync('ps', ['-o', 'ppid=,command=', '-p', String(pid)], {
      encoding: 'utf8',
    })
      .trim()
      .split(/\s+/)
    if (pushedRemoteRefs(argv, '') !== undefined) {
      return argv
    }
    pid = Number(ppid)
  }
  return undefined
}

const from = process.env.HK_FROM_REF
const to = process.env.HK_TO_REF
if (from === undefined || to === undefined) {
  process.stderr.write(
    'check-push-scope: run it through the pre-push hook (HK_FROM_REF is unset)\n',
  )
  process.exit(1)
}

const command = pushCommand()
const refs =
  command === undefined ? undefined : pushedRemoteRefs(command, git(['branch', '--show-current']))
if (refs !== undefined && !refs.includes('refs/heads/main')) {
  process.exit(0)
}

const files = git(['diff', '--name-only', '--no-renames', from, to])
  .split('\n')
  .filter((file) => file !== '')
// The patterns are read from the base, as the ruleset reads them, so a push cannot loosen them.
const codeowners = git(['show', `${from}:.github/CODEOWNERS`])
const reason = refusalReason(files, codeownersPatterns(codeowners))
if (reason !== undefined) {
  process.stderr.write(`${refusalMessage(reason)}\n`)
  process.exit(1)
}
