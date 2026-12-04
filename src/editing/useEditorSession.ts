import { useMachine } from '@xstate/react'
import { useLatest } from 'ahooks'
import { useCallback, useEffect } from 'react'
import { waitFor } from 'xstate'

import type {
  defineEditorSession,
  EditorAdapter,
  EditorEffects,
  EditorHandle,
  EditorReceipt,
  EditorSubmission,
} from './editorSession.ts'

// How a write the page started ended: `busy` when it could not start.
export type EditorOutcome = 'success' | 'error' | 'busy'

type EditorSessionMachine<
  TSubject extends { resource: TResource },
  TResource,
  TContent,
  TSubmission extends EditorSubmission,
  TReceipt extends EditorReceipt<TResource>,
  TOperation extends string,
> = ReturnType<
  typeof defineEditorSession<TSubject, TResource, TContent, TSubmission, TReceipt, TOperation>
>

// Runs an editor session for a mounted editor: the page reads the current content through its
// handle and never fingerprints or captures it itself. The handles and effects are read on each
// call from the latest render, so the session never acts through a stale form, toast or query
// client. A new `resource` from the query updates the session's metadata only.
export function useEditorSession<
  TSubject extends { resource: TResource },
  TResource,
  TContent,
  TSubmission extends EditorSubmission,
  TReceipt extends EditorReceipt<TResource>,
  TOperation extends string,
>(
  adapter: EditorAdapter<TSubject, TResource, TContent, TSubmission, TReceipt, TOperation>,
  machine: EditorSessionMachine<TSubject, TResource, TContent, TSubmission, TReceipt, TOperation>,
  {
    subject,
    ...handles
  }: {
    subject: TSubject
    editor: EditorHandle<TContent>
    effects: EditorEffects<TResource, TOperation>
  },
) {
  const latest = useLatest(handles)
  const [snapshot, send, actor] = useMachine(machine, {
    input: {
      ...subject,
      editor: {
        read: () => latest.current.editor.read(),
        write: (content) => latest.current.editor.write(content),
      },
      effects: {
        store: (resource) => latest.current.effects.store(resource),
        accepted: (operation) => latest.current.effects.accepted(operation),
        failed: (operation, error) => latest.current.effects.failed(operation, error),
        invalidate: () => latest.current.effects.invalidate(),
        reread: () => latest.current.effects.reread(),
      },
    },
  })

  // The outcome of the pending write, or `error` when the session stopped before it, which then
  // changes nothing.
  const settle = useCallback(async () => {
    try {
      const settled = await waitFor(actor, (state) => state.matches('idle'))
      return settled.context.result
    } catch {
      return 'error' as const
    }
  }, [actor])

  const { resource } = subject
  useEffect(() => {
    send({ type: 'REFRESH', resource })
  }, [send, resource])

  // Whether content the page holds (a value it re-renders on) differs from the acknowledged one.
  const { saved, submitted } = snapshot.context
  const dirty = (content: TContent) => adapter.fingerprint(content) !== saved
  // Whether leaving now would lose that content: it differs from the acknowledged content and from
  // the submission a pending Save carries.
  const wouldLose = (content: TContent) => {
    const fingerprint = adapter.fingerprint(content)
    return fingerprint !== saved && fingerprint !== submitted
  }

  // An operation's event carries the current content's fingerprint for its guard.
  const operationEvent = useCallback(
    (type: TOperation, input?: unknown) => ({
      type,
      current: adapter.fingerprint(latest.current.editor.read()),
      ...(input !== undefined && { input }),
    }),
    [adapter, latest],
  )
  // Whether an operation may start on content the page holds (a value it re-renders on), as `dirty`
  // takes it: read through the editor handle instead, the answer would be computed from a ref
  // during render, and React Compiler would keep it while that content changes.
  const can = (type: TOperation, content: TContent) =>
    snapshot.can({ type, current: adapter.fingerprint(content) })
  // Starts the operation and resolves with its outcome: `busy` when it may not start now (another
  // one is pending, or its guard refuses), else as `save` does.
  const run = useCallback(
    async (type: TOperation, input?: unknown): Promise<EditorOutcome> => {
      const event = operationEvent(type, input)
      if (!actor.getSnapshot().can(event)) {
        return 'busy'
      }
      actor.send(event)
      return settle()
    },
    [actor, operationEvent, settle],
  )

  // Captures the current content and sends it, resolving with the outcome: `busy` when another
  // operation is pending (nothing is captured), `error` when the adapter or `review` refuses the
  // submission, or when the session stopped before the acknowledgement.
  // `review` shows the page's own refusals (validation, a warning) and may hold the Save back.
  const save = useCallback(
    async (review: (submission: TSubmission | null) => boolean): Promise<EditorOutcome> => {
      const state = actor.getSnapshot()
      if (!state.matches('idle')) {
        return 'busy'
      }
      const submission = adapter.submit(latest.current.editor.read(), state.context.resource)
      const accepted = review(submission)
      if (!submission || !accepted) {
        return 'error'
      }
      actor.send({ type: 'SAVE', submission })
      return settle()
    },
    [actor, adapter, latest, settle],
  )

  // Loads the saved version, read again by the page, over the content (ADR 0119): the page asks
  // first when the content is unsaved.
  const reload = useCallback(
    (stored: TResource) => {
      actor.send({ type: 'RELOAD', resource: stored })
    },
    [actor],
  )

  // Saves the current content over a change the editor had not seen, on the revision of the
  // resource read again by the page, resolving as `save` does.
  const overwrite = useCallback(
    async (stored: TResource): Promise<EditorOutcome> => {
      if (!actor.getSnapshot().matches('idle')) {
        return 'busy'
      }
      const submission = adapter.submit(latest.current.editor.read(), stored)
      if (!submission) {
        return 'error'
      }
      actor.send({ type: 'OVERWRITE', submission, resource: stored })
      return settle()
    },
    [actor, adapter, latest, settle],
  )

  return { snapshot, dirty, wouldLose, can, run, save, reload, overwrite }
}
