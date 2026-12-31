import { formClient, readFormContent } from './formClient.ts'
import { isFormDocument } from './formDocument.ts'
import { renderForm } from './formPopup.ts'
import type { FormPreview } from './formPreviewLink.ts'
import type { FormPreviewContent } from './generated/forms/models.ts'

const previewRequest = { cache: 'no-store' } as const

async function readDraft(
  origin: string,
  key: string,
  token: string,
): Promise<FormPreviewContent | undefined> {
  // The reference belongs in the request body so it stays out of request URLs and access logs.
  const response = await formClient(origin).formPreviewRead({ key, token }, previewRequest)
  return response.status === 200 ? response.data : undefined
}

async function readLive(
  origin: string,
  key: string,
  id: string,
): Promise<FormPreviewContent | undefined> {
  const client = formClient(origin)
  const response = await client.formConfigRead({ key }, previewRequest)
  if (response.status !== 200) {
    return undefined
  }
  const form = response.data.forms.find((candidate) => candidate.id === id)
  if (!form) {
    return undefined
  }
  const { content } = await readFormContent(
    client,
    { key, id, version: form.version },
    previewRequest,
  )
  return content === undefined
    ? undefined
    : {
        content,
        format: form.format,
        requireVerifiedAddress: form.requireVerifiedAddress,
      }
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
      format: previewContent.format,
      mount: document.body,
    },
    { preview: true, requireVerifiedAddress: () => previewContent.requireVerifiedAddress },
  )
}
