// The Go packages a branch changed against origin/main and the packages that import them, which
// check:vet vets and `mise run check:diff` lints.
import { execFileSync } from 'node:child_process'
import { readFileSync, statSync } from 'node:fs'
import { dirname } from 'node:path'

function output(command: string, args: string[]): string {
  return execFileSync(command, args, { encoding: 'utf8', maxBuffer: 256 * 1024 * 1024 })
}

// go list -e reports a package it cannot load in .Error instead of failing.
function goList(template: string, patterns: string[]): string[] {
  return output('go', ['list', '-e', '-f', template, ...patterns])
    .split('\n')
    .filter((line) => line !== '')
}

function isDirectory(path: string): boolean {
  try {
    return statSync(path).isDirectory()
  } catch {
    return false
  }
}

function mergeBase(): string {
  return output('git', ['merge-base', 'origin/main', 'HEAD']).trim()
}

function untrackedFiles(patterns: string[] = []): string[] {
  // NUL-separated: a quote, a space or a non-ASCII byte in a path comes through as it is.
  return output('git', ['ls-files', '-z', '--others', '--exclude-standard', '--', ...patterns])
    .split('\0')
    .filter((file) => file !== '')
}

// The files changed against origin/main: committed, staged, unstaged or untracked.
export function changedFiles(): string[] {
  return [
    ...output('git', ['diff', '-z', '--no-renames', '--name-only', mergeBase()]).split('\0'),
    ...untrackedFiles(),
  ].filter((file) => file !== '')
}

// The changed lines of the files that match the patterns, as a diff without context. A moved file is a
// removed and an added one, and an untracked file is added whole.
export function changedLines(patterns: string[]): string {
  const added = untrackedFiles(patterns).flatMap((file) =>
    readFileSync(file, 'utf8')
      .split('\n')
      .map((line) => `+${line}`),
  )
  return [
    output('git', ['diff', '--no-renames', '--no-ext-diff', '-U0', mergeBase(), '--', ...patterns]),
    ...added,
  ].join('\n')
}

export function changedGoFiles(): string[] {
  return changedFiles().filter((file) => file.endsWith('.go'))
}

export function changedPackages(): string[] {
  const files = changedGoFiles()
  const dirs = [...new Set(files.map((file) => `./${dirname(file)}`))].filter((dir) =>
    isDirectory(dir),
  )
  if (dirs.length === 0) {
    return []
  }
  // Packages of this module that build here: e2e/ needs -tags e2e, tools/analyzers and
  // libs/whatsapp are modules of their own.
  return goList(
    '{{if and (not .Error) (or .GoFiles .TestGoFiles .XTestGoFiles)}}{{.ImportPath}}{{end}}',
    dirs,
  )
}

export function importers(packages: Set<string>): string[] {
  const lines = goList(
    '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}',
    ['./...'],
  )
  return lines.flatMap((line) => {
    const [path, ...imports] = line.split(' ')
    return path !== undefined && imports.some((imported) => packages.has(imported)) ? [path] : []
  })
}

// The end-to-end suite (./e2e, behind the e2e build tag) does not build without the tag, so
// changedPackages and importers never see it. It is vetted when a file of it changed or when it
// imports a changed package.
export function e2eNeedsVet(goFiles: string[], changed: Set<string>): boolean {
  if (goFiles.some((file) => file.startsWith('e2e/'))) {
    return true
  }
  const [line] = goList(
    '{{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}',
    ['-tags', 'e2e', './e2e'],
  )
  return (line ?? '').split(' ').some((imported) => changed.has(imported))
}
