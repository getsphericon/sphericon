import { afterEach, expect, test } from 'vitest'
import { createActor, waitFor } from 'xstate'

import { defineEditorSession } from './editorSession.ts'
import type { EditorAdapter, EditorReceipt, EditorSubmission } from './editorSession.ts'

// The session's own rules, whatever the resource: an adapter over a note whose content is its text,
// whose writes the test answers when it chooses, and whose one other operation is Publish. The races
// that depend on an adapter run per adapter (src/test/editorSessionRaces.ts).

interface Note {
  text: string
}

type Submission = EditorSubmission & { text: string }

function noteAdapter(saved: Promise<unknown>) {
  const adapter: EditorAdapter<
    { resource: Note },
    Note,
    string,
    Submission,
    EditorReceipt<Note>,
    'PUBLISH'
  > = {
    id: 'note',
    open: ({ resource }) => resource.text,
    fingerprint: (content) => content,
    submit: (content) => ({ fingerprint: content, text: content }),
    save: async ({ submission }) => {
      await saved
      return { text: submission.text }
    },
    acknowledge: (submission, resource) => ({ resource, fingerprint: submission.fingerprint }),
    fold: (current) => ({ content: current, replaces: false }),
    operations: {
      PUBLISH: {
        request: async ({ subject }) => {
          await saved
          return subject.resource
        },
        available: () => true,
      },
    },
  }
  return adapter
}

const sessions = new Set<{ stop: () => void }>()
afterEach(() => {
  for (const session of sessions) {
    session.stop()
  }
  sessions.clear()
})

// A session over the note "draft" whose Save waits for `answer`, with the editor's content and
// what the effects did to the page kept in memory.
function start() {
  const answer = Promise.withResolvers<undefined>()
  const page = { cached: null as Note | null, toasts: [] as string[], invalidated: false }
  let content = 'draft'
  const actor = createActor(defineEditorSession(noteAdapter(answer.promise)), {
    input: {
      resource: { text: 'draft' },
      editor: {
        read: () => content,
        write: (next) => {
          content = next
        },
      },
      effects: {
        store: (resource) => {
          page.cached = resource
        },
        accepted: (operation) => {
          page.toasts.push(`accepted ${operation}`)
        },
        failed: (operation) => {
          page.toasts.push(`failed ${operation}`)
        },
        invalidate: () => {
          page.invalidated = true
        },
        reread: () => undefined,
      },
    },
  }).start()
  sessions.add(actor)
  const save = (text: string) => {
    content = text
    actor.send({ type: 'SAVE', submission: { fingerprint: text, text } })
  }
  return { actor, page, save, answer: () => answer.resolve(undefined), read: () => content }
}

const PUBLISH = { type: 'PUBLISH', current: 'draft' }

// A second Save sent while the first is pending is not made: the edit it would carry stays in the
// editor, unsaved.
test('a second Save and the other operations wait while Save is pending', async () => {
  const session = start()
  const allowedBefore = session.actor.getSnapshot().can(PUBLISH)
  session.save('edited')
  const allowedDuring = session.actor.getSnapshot().can(PUBLISH)
  session.actor.send(PUBLISH)
  session.save('edited again')
  session.answer()
  await waitFor(session.actor, (state) => state.matches('idle'))

  expect(allowedBefore).toBe(true)
  expect(allowedDuring).toBe(false)
  expect(session.page.toasts).toEqual(['accepted SAVE'])
  expect(session.page.cached).toEqual({ text: 'edited' })
  expect(session.read()).toBe('edited again')
})

// The write outlives the editor that started it: leaving does not cancel it, and its answer still
// reaches the cache. Nothing else on the page changes once the editor closed.
test('a Save answered after the session stopped reaches the cache and nothing else', async () => {
  const session = start()
  session.save('edited')
  session.actor.stop()
  session.answer()

  await expect.poll(() => session.page.invalidated).toBe(true)
  expect(session.page).toEqual({
    cached: { text: 'edited' },
    toasts: [],
    invalidated: true,
  })
  expect(session.read()).toBe('edited')
})
