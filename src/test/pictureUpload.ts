import { http, HttpResponse } from 'msw'
import { expect } from 'vitest'
import { userEvent } from 'vitest/browser'

import type { SiteImage } from '../generated/site-orval/models.ts'
import { getSiteImagesCreateUrl } from '../generated/site-orval/site-images/site-images.ts'
import { TIMESTAMPS, testId } from './payloads.ts'
import type { Screen } from './renderWithProviders.tsx'
import { requestGate } from './requestGate.ts'
import { worker } from './worker.ts'

// The public address the image library answers an upload with, under servePictureUploads.
export const UPLOADED_PICTURE = 'https://media.example.com/0123456789abcdef0123456789abcdef.png'

// The image the library answers an upload with.
export const UPLOADED_IMAGE: SiteImage = {
  id: testId(30),
  url: UPLOADED_PICTURE,
  type: 'png',
  size: 4,
  createdAt: TIMESTAMPS.createdAt,
}

// servePictureUploads makes the image library take every file, at UPLOADED_PICTURE.
export function servePictureUploads() {
  worker.use(
    http.post<{ workspaceId: string }, Blob>(getSiteImagesCreateUrl(':workspaceId'), () =>
      HttpResponse.json(UPLOADED_IMAGE),
    ),
  )
}

// holdPictureUploads makes the image library hold every upload unanswered, until the returned
// function is called: then it answers them as servePictureUploads does.
export function holdPictureUploads() {
  const gate = requestGate()
  worker.use(
    http.post<{ workspaceId: string }, Blob>(getSiteImagesCreateUrl(':workspaceId'), async () => {
      await gate.hold()
      return HttpResponse.json(UPLOADED_IMAGE)
    }),
  )
  return gate.release
}

// pictureFile is a four-byte PNG, named `name`.
export function pictureFile(name = 'photo.png') {
  return new File([new Uint8Array([137, 80, 78, 71])], name, { type: 'image/png' })
}

// The name of the file pastePicture pastes: the editor's image block is named after it.
export const PASTED_PICTURE_NAME = 'hero.png'

// pastePicture pastes a picture file into `target`, as from another application.
export function pastePicture(target: Element) {
  const files = new DataTransfer()
  files.items.add(pictureFile(PASTED_PICTURE_NAME))
  target.dispatchEvent(
    new ClipboardEvent('paste', { clipboardData: files, bubbles: true, cancelable: true }),
  )
}

// pickPicture chooses a picture in the upload button named button: Mantine's FileButton opens a
// hidden file input, the one input of its kind on the screen.
export async function pickPicture(screen: Screen, button: string) {
  await expect.element(screen.getByRole('button', { name: button })).toBeVisible()
  const input = screen.container.querySelector('input[type="file"]')
  expect(input).not.toBeNull()
  await userEvent.upload(input ?? document.body, pictureFile())
}
