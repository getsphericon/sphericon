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

// The content of one published version; nothing when the host refuses it or answers with another.
export async function readFormContent(
  client: ReturnType<typeof formClient>,
  form: { key: string; id: string; version: string },
  init?: RequestInit,
) {
  const response = await client.formContentRead(form, init)
  if (response.status !== 200) {
    return undefined
  }
  const { id, version, content } = response.data
  return id === form.id && version === form.version ? content : undefined
}
