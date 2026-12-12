// Gives every tracked file and directory of the checkout a modification time derived from its git
// object id, so the same content carries the same time on every run.
//
// `go test` reuses a cached result only when the files the test opened have the size and the
// modification time they had when the result was saved: Go does not hash their content
// (cmd/go/internal/test: hashOpen, hashWriteStat). actions/checkout writes every file anew, so
// each run dates them all to its own start, and every test that reads a file of the repository
// (testdata, templates, locales) ran again on every run, its result never reused.
//
// The time is a fixed epoch plus the first seven hex digits of the object id in seconds, about
// eight years of spread: a file whose content changes gets another time, unless the new id
// starts with the same seven digits and its size is unchanged too (about one change in 2^28).
// `git restore-mtime` dates files by their last commit instead, which needs the whole history
// that the test jobs do not fetch.
import { execFileSync } from 'node:child_process'
import { utimesSync } from 'node:fs'

const epoch = Date.UTC(2001, 0, 1) / 1000

function timeOf(objectId: string): number {
  return epoch + Number.parseInt(objectId.slice(0, 7), 16)
}

// Each entry of the listing as its mode, its object id and its path: both listings print
// `<mode> <word> <word>\t<path>`, the object id second in ls-files and third in ls-tree.
function entries(
  args: string[],
  idField: number,
): { mode: string; objectId: string; path: string }[] {
  return execFileSync('git', args, { encoding: 'utf8', maxBuffer: 64 << 20 })
    .split('\0')
    .filter((entry) => entry !== '')
    .map((entry) => {
      const tab = entry.indexOf('\t')
      const fields = entry.slice(0, tab).split(' ')
      const mode = fields[0]
      const objectId = fields[idField]
      if (tab < 0 || mode === undefined || objectId === undefined) {
        throw new Error(`git ${args.join(' ')}: unexpected entry ${entry}`)
      }
      return { mode, objectId, path: entry.slice(tab + 1) }
    })
}

// A submodule (160000) and a symbolic link (120000) are left as they are, the time of a link
// being the time of its target.
let files = 0
for (const { mode, objectId, path } of entries(['ls-files', '--stage', '-z'], 1)) {
  if (mode !== '100644' && mode !== '100755') {
    continue
  }
  const time = timeOf(objectId)
  utimesSync(path, time, time)
  files++
}

// A test that lists a directory hashes the times of its entries, so the directories are dated by
// their tree, after their files: setting a file's time does not change its directory's. The
// root, which ls-tree does not list, last.
let directories = 0
for (const { objectId, path } of entries(['ls-tree', '-r', '-d', '-z', 'HEAD'], 2)) {
  const time = timeOf(objectId)
  utimesSync(path, time, time)
  directories++
}
const root = timeOf(execFileSync('git', ['rev-parse', 'HEAD^{tree}'], { encoding: 'utf8' }).trim())
utimesSync('.', root, root)

process.stdout.write(`dated ${files} files and ${directories + 1} directories by their content\n`)
