import { HttpResponse } from 'msw'
import { expect } from 'vitest'
import { userEvent } from 'vitest/browser'

import { handleSiteImagesUpload } from '../generated/site/msw.gen.ts'
import { TIMESTAMPS, testId } from './payloads.ts'
import type { Screen } from './renderWithProviders.tsx'
import { worker } from './worker.ts'

// The public address the image library answers an upload with, under servePictureUploads.
export const UPLOADED_PICTURE = 'https://media.example.com/0123456789abcdef0123456789abcdef.png'

// servePictureUploads makes the image library take every file, at UPLOADED_PICTURE.
export function servePictureUploads() {
  worker.use(
    handleSiteImagesUpload(() =>
      HttpResponse.json({
        id: testId(30),
        url: UPLOADED_PICTURE,
        type: 'png',
        size: 4,
        createdAt: TIMESTAMPS.createdAt,
      }),
    ),
  )
}

// pickPicture chooses a picture in the upload button named button: Mantine's FileButton opens a
// hidden file input, the one input of its kind on the screen.
export async function pickPicture(screen: Screen, button: string) {
  await expect.element(screen.getByRole('button', { name: button })).toBeVisible()
  const input = screen.container.querySelector('input[type="file"]')
  expect(input).not.toBeNull()
  const file = new File([new Uint8Array([137, 80, 78, 71])], 'photo.png', { type: 'image/png' })
  await userEvent.upload(input ?? document.body, file)
}
