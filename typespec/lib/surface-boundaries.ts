import { readdirSync } from 'node:fs'
import { join, relative, resolve } from 'node:path'

import { compile, formatDiagnostic, getSourceLocation, NodeHost } from '@typespec/compiler'
import type { Program } from '@typespec/compiler'
import { getNodeForTarget, SyntaxKind, visitChildren } from '@typespec/compiler/ast'
import type { Node } from '@typespec/compiler/ast'

function declarationPath(node: Node): string {
  const names: string[] = []
  for (
    let current: Node | undefined = node;
    current !== undefined && current.kind !== SyntaxKind.TypeSpecScript;
    current = current.parent
  ) {
    if ('id' in current) {
      names.unshift(current.id.sv)
    }
  }
  return names.join('.')
}

// The path of a file inside the one of roots that holds it; its first element is the surface.
function withinRoots(roots: string[], path: string): string {
  const paths = roots.map((root) => relative(root, path))
  return paths.find((inside) => !inside.startsWith('..')) ?? path
}

function contractDependencies(
  program: Program,
  roots: string[],
  surfaces: ReadonlySet<string>,
): string[] {
  const findings = new Set<string>()
  for (const script of program.sourceFiles.values()) {
    const file = withinRoots(roots, script.file.path)
    const owner = file.split('/')[0] ?? ''
    if (!surfaces.has(owner) && owner !== 'common' && owner !== 'lib') {
      continue
    }
    function visit(node: Node): void {
      if (node.kind === SyntaxKind.ImportStatement && node.path.value.startsWith('.')) {
        const imported = withinRoots(roots, resolve(script.file.path, '..', node.path.value))
        const importedOwner = imported.split('/')[0] ?? ''
        if (surfaces.has(importedOwner) && importedOwner !== owner) {
          findings.add(`${file} -> ${imported}`)
        }
      }
      if (node.kind === SyntaxKind.TypeReference) {
        const type = program.checker.getTypeForNode(node)
        const target = getNodeForTarget(type)
        const location = getSourceLocation(target)
        if (target !== undefined && location !== undefined) {
          const targetFile = withinRoots(roots, location.file.path)
          const targetOwner = targetFile.split('/')[0] ?? ''
          const foreignSurface = surfaces.has(targetOwner) && targetOwner !== owner
          const sharedTransportType =
            (targetOwner === 'common' || targetOwner === 'lib') &&
            (type.kind === 'Model' ||
              type.kind === 'Union' ||
              type.kind === 'Enum' ||
              type.kind === 'EnumMember' ||
              type.kind === 'Scalar')
          if (foreignSurface || sharedTransportType) {
            findings.add(
              `${file}#${declarationPath(node)} -> ${targetFile}#${declarationPath(target)}`,
            )
          }
        }
      }
      visitChildren(node, visit)
    }
    visit(script)
  }
  return [...findings]
}

/**
 * Compare identities of references, so equally shaped declarations remain independent. The surfaces
 * are the directories of every root, so one of an Edition may not use one of the core either.
 */
export async function findContractSurfaceDependencies(...roots: string[]): Promise<string[]> {
  const projects = roots.flatMap((root) =>
    readdirSync(root, { withFileTypes: true })
      .filter((dir) => dir.isDirectory() && dir.name !== 'common' && dir.name !== 'lib')
      .map((dir) => ({ surface: dir.name, main: join(root, dir.name, 'main.tsp') })),
  )
  const surfaces = new Set(projects.map(({ surface }) => surface))
  const programs = await Promise.all(
    projects.map(async ({ main }) => compile(NodeHost, main, { noEmit: true })),
  )
  const dependencies = new Set<string>()
  for (const program of programs) {
    if (program.hasError()) {
      throw new Error(
        program.diagnostics.map((diagnostic) => formatDiagnostic(diagnostic)).join('\n'),
      )
    }
    for (const dependency of contractDependencies(program, roots, surfaces)) {
      dependencies.add(dependency)
    }
  }
  return [...dependencies].toSorted()
}
