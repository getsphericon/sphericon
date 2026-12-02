import { expect, test } from 'vitest'

import { handleSiteTemplatesGet, handleSiteTemplatesUpdate } from '../../generated/site/msw.gen.ts'
import { siteTemplatesGet, siteTemplatesUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteEmailTemplateResource } from '../../generated/site/types.gen.ts'
import { zUpdateTemplateInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import {
  editorSessionRaces,
  resourceSessionRig,
  revisionedServer,
} from '../../test/editorSessionRaces.ts'
import { TIMESTAMPS, testId } from '../../test/payloads.ts'
import { templateSchema } from './templateSchema.ts'

// The Template's editor session, as its edit page assembles it (defineResource).
const adapter = resourceEditorAdapter({
  id: 'templateId',
  schema: templateSchema,
  update: withRevision(siteTemplatesUpdate),
  operations: {},
})
const PATH = { workspaceId: 'TestWs01', id: testId(7) }
const RESOURCE: SiteEmailTemplateResource = {
  id: testId(7),
  name: 'Welcome',
  subject: 'Hi',
  body: '<p>Hello</p>',
  doc: null,
  editorVersion: null,
  authors: [],
  revision: 1,
  ...TIMESTAMPS,
}

const serveTemplate = revisionedServer({
  initial: RESOURCE,
  get: handleSiteTemplatesGet,
  update: handleSiteTemplatesUpdate,
  parse: (body) => zUpdateTemplateInput.parse(body),
  merge: (server, { name, subject, body }) => ({
    ...server,
    name: (name ?? server.name).trim(),
    subject: subject ?? server.subject,
    body: body ?? server.body,
  }),
  elsewhere: { subject: 'Saved elsewhere' },
})

// The server, with `unseen`: another writer's save of nothing the form shows.
function serve(options: { refuse: boolean }) {
  const server = serveTemplate(options)
  return { ...server, unseen: () => server.write({ updatedAt: '2026-02-01T00:00:00Z' }) }
}

async function stored() {
  const { data } = await siteTemplatesGet({ path: PATH, throwOnError: true })
  return data
}

const { startForm, capture, idle, races, conflicts } = resourceSessionRig(adapter, {
  path: PATH,
  resource: RESOURCE,
  stored,
})

editorSessionRaces(({ refuse }) =>
  races(serve({ refuse }).gate, {
    edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
  }),
)
conflicts('subject', serve)

// A write that changed nothing the form shows (another form of the row, a column no form sends)
// moves the revision: the refresh that brings it moves the base with no notice, and the next Save
// names it (ADR 0119).
test('a refetch whose newer revision changes nothing the form shows moves the base silently', async () => {
  const server = serve({ refuse: false })
  server.gate.release()
  const form = startForm()
  form.edit((content) => ({ ...content, subject: 'Mine' }))

  form.actor.send({ type: 'REFRESH', resource: server.unseen() })
  // `changed` is what the page's changed notice reads.
  const { changed } = form.actor.getSnapshot().context
  form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
  const { context } = await idle(form)

  expect(changed).toBe(false)
  expect(server.sent).toEqual([2])
  expect(context.result).toBe('success')
  expect(form.page.toasts).toEqual(['accepted SAVE'])
  const written = await stored()
  expect(written.subject).toBe('Mine')
})

test('a notice already given stays when a later refetch changes nothing the form shows', async () => {
  const server = serve({ refuse: false })
  server.gate.release()
  const form = startForm()
  form.edit((content) => ({ ...content, subject: 'Mine' }))
  form.actor.send({ type: 'REFRESH', resource: server.elsewhere() })

  form.actor.send({ type: 'REFRESH', resource: { ...RESOURCE, revision: 3 } })
  const { changed } = form.actor.getSnapshot().context
  form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
  const { context } = await idle(form)

  expect(changed).toBe(true)
  expect(server.sent).toEqual([1])
  expect(context.result).toBe('error')
  expect(context.changed).toBe(true)
  const kept = await stored()
  expect(kept.subject).toBe('Saved elsewhere')
})

test('a newer revision that arrives while a Save is pending is left to that Save', async () => {
  const server = serve({ refuse: false })
  const form = startForm()
  form.edit((content) => ({ ...content, subject: 'Mine' }))
  form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
  await server.gate.received

  form.actor.send({ type: 'REFRESH', resource: server.unseen() })
  const { changed } = form.actor.getSnapshot().context
  server.gate.release()
  const { context } = await idle(form)

  expect(changed).toBe(true)
  expect(server.sent).toEqual([1])
  expect(context.result).toBe('error')
  expect(context.changed).toBe(true)
  expect(form.page.toasts).toEqual([])
  const kept = await stored()
  expect(kept.subject).toBe('Hi')
})
