import { execFileSync } from 'node:child_process'
import { join } from 'node:path'

import { findContractSurfaceDependencies } from './surface-boundaries.ts'

const goDependencies = execFileSync('go', ['run', './tools/surfacecheck'], { encoding: 'utf8' })
  .trimEnd()
  .split('\n')
  .filter(Boolean)
const contractDependencies = await findContractSurfaceDependencies(
  join(process.cwd(), 'typespec'),
  join(process.cwd(), 'ee', 'typespec'),
)
const current = new Set([
  ...goDependencies.map((dependency) => `Go ${dependency}`),
  ...contractDependencies.map((dependency) => `TypeSpec ${dependency}`),
])

for (const dependency of current) {
  process.stderr.write(
    `rule 5 (ADR 0331): each surface owns its transport contract: ${dependency}\n`,
  )
  process.exitCode = 1
}
