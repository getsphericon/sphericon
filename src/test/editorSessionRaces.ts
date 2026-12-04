import { HttpResponse } from 'msw'
import type { HttpResponseResolver, RequestHandler } from 'msw'
import { afterEach, expect, test } from 'vitest'
import { createActor, waitFor } from 'xstate'

import { defineEditorSession } from '../editing/editorSession.ts'
import type { EditorAdapter, EditorReceipt } from '../editing/editorSession.ts'
import type { ResourceEditorSubject, ResourceSubmission } from '../resources/resourceEditor.ts'
import { problem } from './problem.ts'
import { requestGate } from './requestGate.ts'
import { worker } from './worker.ts'

// What the race table drives: one editor session (src/editing/editorSession.ts) over a stored
// resource, with an in-memory editor standing for the form or canvas a person types into, and a
// page standing for what the session's effects leave behind.
export interface RaceRig {
  // Captures the current content and sends SAVE, as the editor's Save does.
  save: () => void
  canSave: () => boolean
  // Changes the current content, as a person typing does.
  edit: () => void
  settled: () => Promise<{ saved: string; result: string }>
  // The fingerprint of the current content and of the last submission.
  current: () => string
  submitted: () => string
  // What the effects left on the page: the resource in its cache, the toasts it showed
  // (`accepted SAVE`, `failed PUBLISH`, …), and the cached resource a refresh of the related
  // queries started over (null until one starts).
  page: { cached: unknown; toasts: string[]; refreshedOver: unknown }
  // The resource as the server holds it now.
  stored: () => Promise<unknown>
  // The first write waits at the gate until released.
  gate: { received: Promise<unknown>; release: () => void }
}

// The races every editor session must settle the same way over its own adapter: what a Save
// leaves in the editor and on the page depends on how the adapter folds and saves. An adapter's test
// calls this with a rig over its own resource; `start` installs the msw handlers it needs. The
// session's rules that no adapter changes are src/editing/editorSession.test.ts.
export function editorSessionRaces(start: (options: { refuse: boolean }) => RaceRig) {
  test('an edit during Save stays current and unsaved after the acknowledgement', async () => {
    const rig = start({ refuse: false })
    rig.save()
    const submitted = rig.submitted()
    await rig.gate.received
    rig.edit()
    const edited = rig.current()
    rig.gate.release()
    const settled = await rig.settled()
    const current = rig.current()
    const stored = await rig.stored()
    expect(settled.result).toBe('success')
    expect(settled.saved).toBe(submitted)
    expect(current).toBe(edited)
    expect(current).not.toBe(settled.saved)
    expect(rig.page.cached).toEqual(stored)
    expect(rig.page.toasts).toEqual(['accepted SAVE'])
    // The acknowledgement is the write's success: the refresh starts over its cached resource.
    expect(rig.page.refreshedOver).toEqual(stored)
  })

  test('a refused Save keeps the acknowledged content and allows another attempt', async () => {
    const rig = start({ refuse: true })
    const { saved: before } = await rig.settled()
    rig.save()
    await rig.gate.received
    rig.gate.release()
    const settled = await rig.settled()
    const another = rig.canSave()
    const current = rig.current()
    expect(settled.result).toBe('error')
    expect(settled.saved).toBe(before)
    expect(current).toBe(before)
    expect(rig.page).toEqual({ cached: null, toasts: ['failed SAVE'], refreshedOver: null })
    expect(another).toBe(true)
    rig.save()
    await rig.settled()
    expect(rig.page.toasts).toEqual(['failed SAVE', 'failed SAVE'])
  })
}

// The server of one resource under revisions (ADR 0119), installed by the function it returns: it
// keeps what a write sends (`merge`) when the write names the stored revision and moves the revision
// by one; a stale revision is a 409 revision_changed and changes nothing; with `refuse` every write
// is a 422. Writes wait at `gate`, and `sent` is the revision each named. `write` is another
// writer's save of `changes`, and `elsewhere` its save of `elsewhere`, the field a conflict test
// reads.
export function revisionedServer<
  TResource extends { revision: number },
  TInput extends { revision: number },
>({
  initial,
  get,
  update,
  parse,
  merge,
  elsewhere,
}: {
  initial: TResource
  get: (resolver: HttpResponseResolver) => RequestHandler
  update: (resolver: HttpResponseResolver) => RequestHandler
  parse: (body: unknown) => TInput
  merge: (server: TResource, input: TInput) => TResource
  elsewhere: Partial<TResource>
}) {
  return ({ refuse }: { refuse: boolean }) => {
    const gate = requestGate()
    let server = initial
    const sent: number[] = []
    const write = (changes: Partial<TResource>) => {
      server = { ...server, ...changes, revision: server.revision + 1 }
      return server
    }
    worker.use(
      get(() => HttpResponse.json(server)),
      update(async ({ request }) => {
        const input = parse(await request.json())
        sent.push(input.revision)
        await gate.hold()
        if (refuse) {
          return problem(422, 'Refused')
        }
        if (input.revision !== server.revision) {
          return problem(409, { title: 'Changed', code: 'revision_changed' })
        }
        server = { ...merge(server, input), revision: server.revision + 1 }
        return HttpResponse.json(server)
      }),
    )
    return { gate, sent, write, elsewhere: () => write(elsewhere) }
  }
}

type ResourceAdapter<TResource, TValues, TPayload, TOperation extends string> = EditorAdapter<
  ResourceEditorSubject<TResource>,
  TResource,
  TValues,
  ResourceSubmission<TPayload>,
  EditorReceipt<TResource>,
  TOperation
>

// The editor session of a resource edited through a schema form, as its edit page assembles it
// (defineResource), with the form's values held in memory and a page whose cache, toasts and
// refreshes the effects write to. Every session it starts is stopped after the test.
export function resourceSessionRig<TResource, TValues, TPayload, TOperation extends string>(
  adapter: ResourceAdapter<TResource, TValues, TPayload, TOperation>,
  {
    path,
    resource: initial,
    stored,
  }: {
    path: ResourceEditorSubject<TResource>['path']
    resource: TResource
    // The resource as the server holds it now.
    stored: () => Promise<TResource>
  },
) {
  const session = defineEditorSession(adapter)
  const sessions = new Set<{ stop: () => void }>()
  afterEach(() => {
    for (const actor of sessions) {
      actor.stop()
    }
    sessions.clear()
  })

  function startForm() {
    const page: RaceRig['page'] = {
      cached: null,
      toasts: [],
      refreshedOver: null,
    }
    let current = adapter.open({ path, resource: initial })
    const actor = createActor(session, {
      input: {
        path,
        resource: initial,
        editor: {
          read: () => current,
          write: (content) => {
            current = content
          },
        },
        effects: {
          store: (written) => {
            page.cached = written
          },
          accepted: (operation) => {
            page.toasts.push(`accepted ${operation}`)
          },
          failed: (operation) => {
            page.toasts.push(`failed ${operation}`)
          },
          invalidate: () => {
            page.refreshedOver = page.cached
          },
          reread: () => undefined,
        },
      },
    }).start()
    sessions.add(actor)
    return {
      actor,
      page,
      read: () => current,
      edit: (next: (content: TValues) => TValues) => {
        current = next(current)
      },
    }
  }

  // The submission Save sends for the form's values; the fixtures are valid ones.
  function capture(content: TValues) {
    const submission = adapter.submit(content, initial)
    if (!submission) {
      throw new Error('Fixture is not valid for the form')
    }
    return submission
  }

  const idle = async (form: ReturnType<typeof startForm>) =>
    waitFor(form.actor, (state) => state.matches('idle'))

  // The rig of the race table over a form whose writes wait at `gate`. `edit` is a person's
  // change.
  function races(
    gate: RaceRig['gate'],
    { edit }: { edit: (content: TValues) => TValues },
  ): RaceRig {
    const form = startForm()
    const { actor } = form
    const fingerprint = () => adapter.fingerprint(form.read())
    let submitted = ''
    return {
      save: () => {
        const submission = capture(form.read())
        submitted = submission.fingerprint
        actor.send({ type: 'SAVE', submission })
      },
      canSave: () => actor.getSnapshot().can({ type: 'SAVE', submission: capture(form.read()) }),
      edit: () => {
        form.edit(edit)
      },
      settled: async () => {
        const { context } = await idle(form)
        return { saved: context.saved, result: context.result }
      },
      current: fingerprint,
      submitted: () => submitted,
      page: form.page,
      stored,
      gate,
    }
  }

  // The conflicts of a Save with another writer's (ADR 0119), over the server `serve` installs:
  // `elsewhere` is another writer's save of `field` as 'Saved elsewhere', and `sent` the revision
  // each write named.
  function conflicts(
    field: keyof TValues & keyof TResource,
    serve: (options: { refuse: boolean }) => {
      gate: { release: () => void }
      sent: number[]
      elsewhere: () => TResource
    },
  ) {
    const start = () => {
      const server = serve({ refuse: false })
      server.gate.release()
      return { server, form: startForm() }
    }
    const set = (value: string) => (content: TValues) => ({ ...content, [field]: value })

    test('a refetch that brings a newer revision says so, and the Save over it is refused', async () => {
      const { server, form } = start()
      form.edit(set('Mine'))
      form.actor.send({ type: 'REFRESH', resource: server.elsewhere() })
      // `changed` is what the page's changed notice reads.
      const { changed } = form.actor.getSnapshot().context
      expect(changed).toBe(true)

      form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
      const { context } = await idle(form)

      expect(server.sent).toEqual([1])
      expect(context.result).toBe('error')
      expect(context.changed).toBe(true)
      expect(form.read()[field]).toBe('Mine')
      expect(adapter.fingerprint(form.read())).not.toBe(context.saved)
      expect(form.page.toasts).toEqual([])
      const kept = await stored()
      expect(kept[field]).toBe('Saved elsewhere')
    })

    test('saving mine over it sends the same content on the newer revision', async () => {
      const { server, form } = start()
      form.edit(set('Mine'))
      server.elsewhere()
      form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
      await idle(form)

      form.actor.send({
        type: 'OVERWRITE',
        submission: capture(form.read()),
        resource: await stored(),
      })
      const { context } = await idle(form)

      expect(server.sent).toEqual([1, 2])
      expect(context.result).toBe('success')
      expect(context.changed).toBe(false)
      const written = await stored()
      expect(written[field]).toBe('Mine')
    })

    test('loading the saved version replaces the content, which becomes the acknowledged one', async () => {
      const { server, form } = start()
      form.edit(set('Mine'))
      form.actor.send({ type: 'REFRESH', resource: server.elsewhere() })

      form.actor.send({ type: 'RELOAD', resource: await stored() })
      const { context } = form.actor.getSnapshot()

      expect(form.read()[field]).toBe('Saved elsewhere')
      expect(adapter.fingerprint(form.read())).toBe(context.saved)
      expect(context.changed).toBe(false)

      // The next Save is made on the version loaded.
      form.edit(set('Mine again'))
      form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
      const saved = await idle(form)

      expect(server.sent).toEqual([2])
      expect(saved.context.result).toBe('success')
      const written = await stored()
      expect(written[field]).toBe('Mine again')
    })

    test('two Saves in a row from one editor never conflict with each other', async () => {
      const { server, form } = start()
      form.edit(set('First'))
      form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
      await idle(form)
      // The refetch the first Save starts brings the revision it made: not a change of another's.
      form.actor.send({ type: 'REFRESH', resource: await stored() })
      form.edit(set('Second'))
      form.actor.send({ type: 'SAVE', submission: capture(form.read()) })
      const { context } = await idle(form)

      expect(server.sent).toEqual([1, 2])
      expect(context.result).toBe('success')
      expect(context.changed).toBe(false)
      const written = await stored()
      expect(written[field]).toBe('Second')
    })
  }

  return { startForm, capture, idle, races, conflicts }
}
