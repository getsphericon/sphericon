// The image build and hk.pkl name versions of tools that mise.lock also pins. This checks that they are
// the same, so an upgrade of a tool (the weekly pull request of tools.yml included) fails here until its
// copy follows.
import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'

import { z } from 'zod'

const copies = [
  { tool: 'node', file: 'Dockerfile', pattern: /^FROM node:([\d.]+)-/gm },
  { tool: 'go', file: 'Dockerfile', pattern: /^FROM golang:([\d.]+)-/gm },
  { tool: 'pnpm', file: 'Dockerfile', pattern: /\bpnpm@([\d.]+)/g },
  { tool: 'hk', file: 'hk.pkl', pattern: /\/hk\/releases\/download\/v([\d.]+)\/hk@([\d.]+)#/g },
]

// The version mise.lock resolves for each tool here, installed or not.
const locked = z
  .record(z.string(), z.array(z.object({ version: z.string() })))
  .parse(JSON.parse(execFileSync('mise', ['ls', '--current', '--json'], { encoding: 'utf8' })))

let failed = false
for (const { tool, file, pattern } of copies) {
  const version = locked[tool]?.[0]?.version
  const named = [...readFileSync(file, 'utf8').matchAll(pattern)].flatMap((m) => m.slice(1))
  if (version === undefined || named.length === 0) {
    process.stderr.write(
      `error: no version of ${tool} in ${version === undefined ? 'mise' : file}\n`,
    )
    failed = true
  } else if (named.some((copy) => copy !== version)) {
    const digest = file === 'Dockerfile' && tool !== 'pnpm' ? ', with the digest of that image' : ''
    process.stderr.write(
      `error: ${file} names ${tool} ${named.join(', ')}, mise.lock pins ${version}: set it to ${version}${digest}\n`,
    )
    failed = true
  }
}
process.exit(failed ? 1 : 0)
