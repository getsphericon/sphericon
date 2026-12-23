import { getSphericonFormAPI } from './generated/forms/client.ts'

export function formClient(origin: string) {
  return getSphericonFormAPI(async (input, init) =>
    fetch(typeof input === 'string' ? new URL(input, origin) : input, {
      ...init,
      credentials: 'omit',
      referrerPolicy: 'no-referrer',
    }),
  )
}

// The content of one published version with the HTTP status; no content when the host refuses it or
// answers with another version.
export async function readFormContent(
  client: ReturnType<typeof formClient>,
  form: { key: string; id: string; version: string },
  init?: RequestInit,
) {
  const { status, data } = await client.formContentRead(form, init)
  const matches = status === 200 && data.id === form.id && data.version === form.version
  return { status, content: matches ? data.content : undefined }
}
