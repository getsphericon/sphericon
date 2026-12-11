import { useMutation } from '@tanstack/react-query'
import { expect, test } from 'vitest'

import { renderWithRouter } from '../test/renderWithRouter.tsx'
import { useUploadMeta, useUploadRunning } from './useUploadRunning.ts'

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
        {'Save'}
      </button>
      <button type="button" onClick={() => upload.mutate()}>
        {'Upload'}
      </button>
    </>
  )
}

test("an upload of another editor leaves this editor's Save enabled", async () => {
  const { screen } = await renderWithRouter(<Editor elsewhere="/templates/2" />, {
    initialPath: '/workspaces/101',
  })

  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeEnabled()
})

test("an upload of this editor disables this editor's Save", async () => {
  const { screen } = await renderWithRouter(<Editor />, { initialPath: '/workspaces/101' })

  await screen.getByRole('button', { name: 'Upload' }).click()

  await expect.element(screen.getByRole('button', { name: 'Save' })).toBeDisabled()
})
