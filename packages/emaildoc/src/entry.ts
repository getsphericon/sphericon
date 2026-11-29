// The render path of @react-email/editor without a browser: a document (the editor's JSON) is parsed
// by ProseMirror's own schema, and the editor's own `composeReactEmail` turns it into HTML. Only the
// four members of the editor object that `composeReactEmail` reads are provided, so no DOM is needed.
import { StarterKit } from '@react-email/editor/extensions'
import { EmailTheming } from '@react-email/editor/plugins'
import { getSchemaByResolvedExtensions, resolveExtensions } from '@tiptap/core'

import { composeReactEmail } from '#compose-react-email'
import { t as createImageExtension } from '#editor-image-extension'

type Schema = ReturnType<typeof getSchemaByResolvedExtensions>
type Doc = ReturnType<Schema['nodeFromJSON']>

declare global {
  // What the bundle gives its host: the Go side (internal/kernel/emaildoc) and build.ts.
  var emaildoc: { check: typeof check; render: typeof render; schema: typeof listSchema }
}

// The same extensions the editor UI mounts (StarterKit, the basic theme, the image node). The UI
// passes an upload function to the image node; a render never calls it.
const extensions = resolveExtensions([
  StarterKit.configure(),
  EmailTheming.configure({ theme: 'basic' }),
  createImageExtension({
    uploadImage: async () => Promise.reject(new Error('upload is not available')),
  }),
])
const schema = getSchemaByResolvedExtensions(extensions)

function parse(json: string): Doc {
  return schema.nodeFromJSON(JSON.parse(json))
}

// The editor's containerEnforcer plugin wraps a document that has no container node in one before
// anything is exported (extensions/container.tsx); this does the same.
function withContainer(doc: Doc): Doc {
  const nodes: Doc[] = []
  for (let index = 0; index < doc.childCount; index += 1) {
    nodes.push(doc.child(index))
  }
  if (nodes.some((node) => node.type.name === 'container')) {
    return doc
  }
  const globals = nodes.filter((node) => node.type.name === 'globalContent')
  const rest = nodes.filter((node) => node.type.name !== 'globalContent')
  const content = rest.length > 0 ? rest : [nodeType('paragraph').create()]
  return doc.type.create(doc.attrs, [...globals, nodeType('container').create(null, content)])
}

function nodeType(name: string) {
  const type = schema.nodes[name]
  if (type === undefined) {
    throw new Error(`the editor's schema has no ${name} node`)
  }
  return type
}

// The document parsed and checked against the editor's schema, or ProseMirror's reason it does not
// fit.
function checked(json: string): { doc: Doc } | { invalid: string } {
  try {
    const doc = parse(json)
    doc.check()
    return { doc }
  } catch (error) {
    return { invalid: error instanceof Error ? error.message : String(error) }
  }
}

// Returns null when the document fits the editor's schema, else ProseMirror's reason.
function check(json: string): string | null {
  const result = checked(json)
  return 'invalid' in result ? result.invalid : null
}

// Returns a promise of {"html"} as a JSON string, or of {"invalid"} with check's reason for a
// document that does not fit the editor's schema: a render checks the document itself, so the host
// does not call check first.
async function render(json: string): Promise<string> {
  const result = checked(json)
  if ('invalid' in result) {
    return JSON.stringify({ invalid: result.invalid })
  }
  const doc = withContainer(result.doc)
  if (doc !== result.doc) {
    doc.check()
  }
  const editor = {
    schema,
    state: { doc },
    extensionManager: { extensions },
    getJSON: () => doc.toJSON(),
  }
  // The HTML is stored and sent, and read as source only in the Test inbox's HTML tab: Prettier's
  // pass would be most of a render's time under goja and inflate the body, so it is skipped and
  // `html` is the unformatted export. The plain-text part composeReactEmail would derive from it is
  // not computed (build.ts): the sender derives its own from the final HTML.
  const { html } = await composeReactEmail({ editor, pretty: false })
  return JSON.stringify({ html })
}

// What an agent may write: every node and mark with its content expression and its attributes'
// defaults. ProseMirror keeps no attribute types or allowed values, so those are not here: the Go
// side (internal/kernel/emaildoc) adds them to make the contract's listing.
function attrDefaults(attrs: Record<string, { default?: unknown }> | undefined) {
  return Object.fromEntries(
    Object.entries(attrs ?? {}).map(([attr, spec]) => [attr, spec.default ?? null]),
  )
}

function listSchema() {
  const nodes = Object.entries(schema.nodes).map(
    ([name, type]) =>
      [
        name,
        {
          ...(type.spec.content ? { content: type.spec.content } : {}),
          ...(type.spec.group ? { group: type.spec.group } : {}),
          attrs: attrDefaults(type.spec.attrs),
        },
      ] as const,
  )
  const marks = Object.entries(schema.marks).map(
    ([name, type]) => [name, { attrs: attrDefaults(type.spec.attrs) }] as const,
  )
  return { nodes: Object.fromEntries(nodes), marks: Object.fromEntries(marks) }
}

globalThis.emaildoc = { check, render, schema: listSchema }
