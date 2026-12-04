import { expect, test } from 'vitest'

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
