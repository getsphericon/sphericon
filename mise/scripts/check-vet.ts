// The quick compile check: go vet. It runs outside the heavy queue: with the build cache shared
// across worktrees it takes seconds, and a queued run waited minutes behind another checkout's lint.
//
//   mise run check:vet [-- <packages and go vet flags>]
//
// With arguments it vets what they name (`-- -tags e2e ./e2e` for the end-to-end suite). Without, it
// vets the Go packages changed against origin/main (committed, staged, unstaged or untracked, a moved
// file's old directory included, since it can break by losing the file) and the packages that
// import them, which break with them.
import { spawnSync } from 'node:child_process'

import { changedPackages, importers } from './go-packages.ts'

let args = process.argv.slice(2)
if (args.length === 0) {
  const changed = changedPackages()
  if (changed.length === 0) {
    process.stdout.write('no package of this module changed against origin/main\n')
    process.exit(0)
  }
  const all = new Set([...changed, ...importers(new Set(changed))])
  process.stdout.write(
    `go vet: ${changed.length} changed packages and their importers, ${all.size} in all\n`,
  )
  args = [...all].toSorted()
}
const vet = spawnSync('go', ['vet', ...args], { stdio: 'inherit' })
process.exit(vet.status ?? 1)
