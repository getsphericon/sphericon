import { describe, expect, it } from 'vitest'

import {
  codeownersPatterns,
  matchesCodeowners,
  pushedRemoteRefs,
  refusalMessage,
  refusalReason,
} from './push-scope.ts'

const owners = codeownersPatterns(`# comment
/.github/           @owner
/hk.pkl             @owner
AGENTS.md           @owner
/docs/agents/       @owner
`)

const refs = (command: string) => pushedRemoteRefs(command.split(' '), 'worktree-x')

describe('pushedRemoteRefs', () => {
  it('reads the destination of a refspec', () => {
    expect(refs('git push origin HEAD:main')).toEqual(['refs/heads/main'])
    expect(refs('git push origin HEAD:refs/heads/main')).toEqual(['refs/heads/main'])
    expect(refs('git push -u origin worktree-x')).toEqual(['refs/heads/worktree-x'])
    expect(refs('git push --force-with-lease origin +HEAD')).toEqual(['refs/heads/worktree-x'])
    expect(refs('git -C /w push -o ci.skip origin a:b c:main')).toEqual([
      'refs/heads/b',
      'refs/heads/main',
    ])
  })

  it('pushes the current branch without a refspec', () => {
    expect(refs('git push')).toEqual(['refs/heads/worktree-x'])
    expect(refs('/usr/bin/git push origin')).toEqual(['refs/heads/worktree-x'])
  })

  it('counts --all and --mirror as a push to main and ignores a deletion', () => {
    expect(refs('git push --all origin')).toEqual(['refs/heads/main'])
    expect(refs('git push origin :old')).toEqual([])
  })

  it('does not read a command that is not a push', () => {
    expect(refs('node push.js')).toBeUndefined()
    expect(refs('git commit -m push')).toBeUndefined()
  })
})

describe('matchesCodeowners', () => {
  it('matches a directory, an anchored file and a name at any depth', () => {
    expect(matchesCodeowners('.github/workflows/ci.yml', owners)).toBe(true)
    expect(matchesCodeowners('hk.pkl', owners)).toBe(true)
    expect(matchesCodeowners('src/AGENTS.md', owners)).toBe(true)
    expect(matchesCodeowners('docs/agents/worktrees.md', owners)).toBe(true)
  })

  it('does not match a similar path', () => {
    expect(matchesCodeowners('src/hk.pkl', owners)).toBe(false)
    expect(matchesCodeowners('docs/agents-guide.md', owners)).toBe(false)
  })
})

describe('refusalReason', () => {
  it('refuses a contract or schema path', () => {
    expect(refusalReason(['typespec/a.tsp'], owners)).toContain('typespec/a.tsp')
    expect(refusalReason(['ent/schema/user.go'], owners)).toContain('ent/schema/user.go')
  })

  it('refuses a CODEOWNERS path', () => {
    expect(refusalReason(['hk.pkl'], owners)).toContain('CODEOWNERS')
  })

  it('refuses more than one file that is not Markdown', () => {
    expect(refusalReason(['a.go', 'b.go'], owners)).toContain('2 files')
  })

  it('passes a Markdown change, however large', () => {
    expect(refusalReason(['README.md', 'docs/a.md', 'docs/b.md'], [])).toBeUndefined()
  })

  it('passes one file that is not Markdown, with any Markdown', () => {
    expect(refusalReason(['a.go', 'docs/a.md', 'docs/b.md'], owners)).toBeUndefined()
  })
})

describe('refusalMessage', () => {
  it('names the reason and the way forward', () => {
    expect(refusalMessage('touches x')).toBe(
      'direct push to main is for docs and one-file fixes; this push touches x: open a pull request with mise run land',
    )
  })
})
