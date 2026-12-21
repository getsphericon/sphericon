import { execFileSync } from 'node:child_process'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'

import { findContractSurfaceDependencies } from './surface-boundaries.ts'

const baselinePath = 'typespec/lib/surface-boundaries.baseline.txt'
const baseline = new Set(
  readFileSync(baselinePath, 'utf8')
    .split('\n')
    .filter((line) => line !== '' && !line.startsWith('#')),
)

const goDependencies = execFileSync('go', ['run', './tools/surfacecheck'], { encoding: 'utf8' })
  .trimEnd()
  .split('\n')
  .filter(Boolean)
const contractDependencies = await findContractSurfaceDependencies(join(process.cwd(), 'typespec'))
const current = new Set([
  ...goDependencies.map((dependency) => `Go ${dependency}`),
  ...contractDependencies.map((dependency) => `TypeSpec ${dependency}`),
])

for (const dependency of current.difference(baseline)) {
  process.stderr.write(
    `rule 5 (ADR 0331): each surface owns its transport contract: ${dependency}\n`,
  )
  process.exitCode = 1
}

for (const retired of baseline.difference(current)) {
  process.stderr.write(
    `rule 5 (ADR 0331): remove this retired exception from ${baselinePath}: ${retired}\n`,
  )
  process.exitCode = 1
}
