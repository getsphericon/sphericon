// The Go packages a branch changed against origin/main and the packages that import them, which
// check:vet vets and `mise run land` lints.
import { execFileSync } from 'node:child_process'
import { statSync } from 'node:fs'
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

export function changedPackages(): string[] {
  const base = output('git', ['merge-base', 'origin/main', 'HEAD']).trim()
  // NUL-separated: a quote, a space or a non-ASCII byte in a path comes through as it is.
  const files = [
    ...output('git', ['diff', '-z', '--no-renames', '--name-only', base]).split('\0'),
    ...output('git', ['ls-files', '-z', '--others', '--exclude-standard']).split('\0'),
  ].filter((file) => file.endsWith('.go'))
  const dirs = [...new Set(files.map((file) => `./${dirname(file)}`))].filter((dir) =>
    isDirectory(dir),
  )
  if (dirs.length === 0) {
    return []
  }
  // Packages of this module that build here: e2e/ needs -tags e2e, tools/analyzers is a module of
  // its own.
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
