import { HttpResponse } from 'msw'
import { expect, test } from 'vitest'

import { handleSiteTemplatesGet, handleSiteTemplatesUpdate } from '../../generated/site/msw.gen.ts'
import { siteTemplatesGet, siteTemplatesUpdate } from '../../generated/site/sdk.gen.ts'
import type { SiteEmailTemplateResource } from '../../generated/site/types.gen.ts'
import { zUpdateTemplateInput } from '../../generated/site/zod.gen.ts'
import { resourceEditorAdapter, withRevision } from '../../resources/resourceEditor.ts'
import { editorSessionRaces, resourceSessionRig } from '../../test/editorSessionRaces.ts'
import { TIMESTAMPS, testId } from '../../test/payloads.ts'
import { problem } from '../../test/problem.ts'
import { requestGate } from '../../test/requestGate.ts'
import { worker } from '../../test/worker.ts'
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

// The server keeps what it is sent when the revision is the stored one and moves it by one; a
// stale revision is a 409 revision_changed and changes nothing (ADR 0119). `elsewhere` and `unseen`
// are other writers' saves.
function serve({ refuse }: { refuse: boolean }) {
  const gate = requestGate()
  let server = RESOURCE
  const sent: number[] = []
  worker.use(
    handleSiteTemplatesGet(() => HttpResponse.json(server)),
    handleSiteTemplatesUpdate(async ({ request }) => {
      const { revision, name, subject, body } = zUpdateTemplateInput.parse(await request.json())
      sent.push(revision)
      await gate.hold()
      if (refuse) {
        return problem(422, 'Refused template')
      }
      if (revision !== server.revision) {
        return problem(409, { title: 'Changed', code: 'revision_changed' })
      }
      server = {
        ...server,
        name: (name ?? server.name).trim(),
        subject: subject ?? server.subject,
        body: body ?? server.body,
        revision: server.revision + 1,
      }
      return HttpResponse.json(server)
    }),
  )
  return {
    gate,
    sent,
    elsewhere: () => {
      server = { ...server, subject: 'Saved elsewhere', revision: server.revision + 1 }
      return server
    },
    // Another writer's save of nothing the form shows.
    unseen: () => {
      server = { ...server, revision: server.revision + 1, updatedAt: '2026-02-01T00:00:00Z' }
      return server
    },
  }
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

editorSessionRaces(
  ({ refuse }) =>
    races(serve({ refuse }).gate, {
      edit: (content) => ({ ...content, name: `${content.name} (edited)` }),
    }),
  { operations: false },
)
conflicts('subject', serve)

// A write that changed nothing the form shows (another form of the row, a column no form sends)
// moves the revision: the refresh that brings it moves the base with no notice, and the next Save
// names it (ADR 0119).
test('a refetch whose newer revision changes nothing the form shows moves the base silently', async () => {
  const server = serve({ refuse: false })
  server.gate.release()
  const form = startForm(RESOURCE)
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
  const form = startForm(RESOURCE)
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
  const form = startForm(RESOURCE)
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
