import { isFormDocument } from './formDocument.ts'
import { renderForm } from './formPopup.ts'
import type { FormPreview } from './formPreviewLink.ts'
import {
  formConfigReadPath,
  formContentReadPath,
  formPreviewReadPath,
} from './generated/forms/paths.gen.ts'
import type {
  FormConfig,
  FormPreviewContent,
  PublishedFormContent,
} from './generated/forms/types.gen.ts'

const previewRequest = {
  cache: 'no-store',
  credentials: 'omit',
  referrerPolicy: 'no-referrer',
} as const

async function readDraft(
  origin: string,
  key: string,
  token: string,
): Promise<FormPreviewContent | undefined> {
  // The reference belongs in the request body so it stays out of request URLs and access logs.
  const response = await fetch(new URL(formPreviewReadPath, origin), {
    ...previewRequest,
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ key, token }),
  })
  return response.ok ? response.json() : undefined
}

async function readLive(
  origin: string,
  key: string,
  id: string,
): Promise<FormPreviewContent | undefined> {
  const configURL = new URL(formConfigReadPath, origin)
  configURL.searchParams.set('key', key)
  const response = await fetch(configURL, previewRequest)
  if (!response.ok) {
    return undefined
  }
  const config: FormConfig = await response.json()
  const form = config.forms.find((candidate) => candidate.id === id)
  if (!form) {
    return undefined
  }
  const contentURL = new URL(formContentReadPath, origin)
  contentURL.search = new URLSearchParams({ key, id, version: form.version }).toString()
  const published = await fetch(contentURL, previewRequest)
  if (!published.ok) {
    return undefined
  }
  const body: PublishedFormContent = await published.json()
  return body.id === id && body.version === form.version
    ? { content: body.content, format: form.format }
    : undefined
}

export async function showFormPreview(
  origin: string,
  key: string,
  preview: FormPreview,
): Promise<void> {
  const previewContent =
    'token' in preview
      ? await readDraft(origin, key, preview.token)
      : await readLive(origin, key, preview.liveID)
  if (!previewContent || !isFormDocument(previewContent.content)) {
    return
  }
  if (document.readyState === 'loading') {
    await new Promise<void>((resolve) => {
      document.addEventListener('DOMContentLoaded', () => resolve(), { once: true })
    })
  }
  renderForm(
    previewContent.content,
    {
      format: previewContent.format === 'embedded' ? 'popup' : previewContent.format,
      mount: document.body,
    },
    { preview: true },
  )
}
