import { useMutation } from '@tanstack/react-query'
import { expect, test } from 'vitest'

import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { useUploadMeta, useUploadRunning } from './useUploadRunning.ts'

// The buttons' labels: a test's own words, not the app's catalog.
const SAVE = 'Save'
const UPLOAD = 'Upload'

// The upload never answers: the test looks at the page while it runs.
const UNANSWERED = Promise.withResolvers<never>()

// An editor's page: its Save, and a button that starts an upload the way useUploadImage does, or
// one of the editor at `elsewhere`.
function Editor({ elsewhere }: { elsewhere?: string }) {
  const own = useUploadMeta()
  const upload = useMutation({
    mutationFn: async () => UNANSWERED.promise,
    meta: elsewhere === undefined ? own : { messagePicture: elsewhere },
  })
  const uploading = useUploadRunning()
  return (
    <>
      <button type="button" disabled={uploading}>
        {SAVE}
      </button>
      <button type="button" onClick={() => upload.mutate()}>
        {UPLOAD}
      </button>
    </>
  )
}

test("an upload of another editor leaves this editor's Save enabled", async () => {
  const { screen } = await renderWithRouter(<Editor elsewhere="/templates/2" />, {
    initialPath: '/workspaces/101',
  })

  await screen.getByRole('button', { name: UPLOAD }).click()

  await expect.element(screen.getByRole('button', { name: SAVE })).toBeEnabled()
})

test("an upload of this editor disables this editor's Save", async () => {
  const { screen } = await renderWithRouter(<Editor />, { initialPath: '/workspaces/101' })

  await screen.getByRole('button', { name: UPLOAD }).click()

  await expect.element(screen.getByRole('button', { name: SAVE })).toBeDisabled()
})
