// Rule 6 inside the contract (docs/standards/review-rules.md): an enum whose own members repeat
// every member of another enum repeats it, and `...Other` belongs there. The generated OpenAPI
// cannot tell a spread from a copy, so the check reads the compiled program: the compiler resolves
// a spread into members that record the member they came from (`sourceMember`), and the members
// without one are the ones written by hand. Run by `mise run check:copies`; its tests are in
// enumcopies.test.ts.
import { readdirSync } from 'node:fs'
import { join, relative } from 'node:path'

import { compile, getSourceLocation, NodeHost } from '@typespec/compiler'
import type { Enum, Namespace, Program } from '@typespec/compiler'

// An enum of fewer members than this is never the copied one: the closed pairs and triples (active
// and inactive, the sending channels) are vocabularies of their own contracts that agree today, and
// a spread would tie them together. A copy of four members or more is knowledge stated twice.
const minCopied = 4

interface Declared {
  enum: Enum
  file: string
  line: number
}

function allEnums(namespace: Namespace, out: Enum[] = []): Enum[] {
  out.push(...namespace.enums.values())
  for (const child of namespace.namespaces.values()) {
    allEnums(child, out)
  }
  return out
}

/** A member as the contract reads it: its name and its value, which is its name when implicit. */
function key(name: string, value: string | number | undefined): string {
  return `${name}=${JSON.stringify(value ?? name)}`
}

/** Every enum `e` spreads, however deep. */
function spreadFrom(e: Enum, out = new Set<Enum>()): Set<Enum> {
  for (const member of e.members.values()) {
    const from = member.sourceMember?.enum
    if (from !== undefined && !out.has(from)) {
      out.add(from)
      spreadFrom(from, out)
    }
  }
  return out
}

/** The findings of one compiled program, each `<file relative to root>:<line>: rule 6: …`. */
export function findEnumCopies(program: Program, root: string): string[] {
  const declared: Declared[] = []
  for (const e of allEnums(program.getGlobalNamespaceType())) {
    const location = getSourceLocation(e.node)
    if (location === undefined || location.file.path.includes('node_modules')) {
      continue
    }
    const line = location.file.getLineAndCharacterOfPosition(location.pos).line + 1
    declared.push({ enum: e, file: relative(root, location.file.path), line })
  }
  declared.sort((a, b) => a.file.localeCompare(b.file) || a.line - b.line)

  const out: string[] = []
  for (const [i, a] of declared.entries()) {
    const own = new Set(
      [...a.enum.members.values()]
        .filter((m) => m.sourceMember === undefined)
        .map((m) => key(m.name, m.value)),
    )
    for (const [j, b] of declared.entries()) {
      if (i === j || b.enum.members.size < minCopied) {
        continue
      }
      // The Site error contract owns its enums (ADR 0332). Spreading the legacy Problem catalog
      // would couple its recovery codes and detail types back to the other surfaces.
      const siteErrors = 'typespec/site/errors.tsp'
      if (a.file !== b.file && (a.file === siteErrors || b.file === siteErrors)) {
        continue
      }
      const all = [...b.enum.members.values()].map((m) => key(m.name, m.value))
      if (all.some((k) => !own.has(k)) || spreadFrom(b.enum).has(a.enum)) {
        continue
      }
      // Of two enums with the same members the later one is the copy.
      if (all.length === own.size && j > i) {
        continue
      }
      out.push(
        `${a.file}:${a.line}: rule 6: enum ${a.enum.name} repeats every member of ${b.enum.name}; fix: spread it (...${b.enum.name})`,
      )
      break
    }
  }
  return out
}

/** The findings of every contract of `root`: each `<dir>/<project>/main.tsp` but the libraries. */
export async function findContractEnumCopies(root: string, dirs: string[]): Promise<string[]> {
  const projects = dirs.flatMap((dir) =>
    readdirSync(join(root, dir), { withFileTypes: true })
      .filter((entry) => entry.isDirectory() && entry.name !== 'lib' && entry.name !== 'common')
      .map((entry) => join(root, dir, entry.name, 'main.tsp')),
  )
  const programs = await Promise.all(
    projects.map(async (main) => compile(NodeHost, main, { noEmit: true })),
  )
  const found = new Set(programs.flatMap((program) => findEnumCopies(program, root)))
  return [...found].toSorted()
}
