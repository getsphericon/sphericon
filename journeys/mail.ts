import { expect } from '@playwright/test'
import type { APIRequestContext } from '@playwright/test'
import * as z from 'zod'

const found = z.object({ messages: z.array(z.object({ ID: z.string() })) })
const message = z.object({ Text: z.string() })

// The link to `path` in the one mail sent to the address, once Mailpit has it.
export async function mailedLink(request: APIRequestContext, to: string, path: string) {
  const api = `http://127.0.0.1:${process.env.MAILPIT_PORT}/api/v1`
  let ids: string[] = []
  await expect
    .poll(
      async () => {
        const answer = await request.get(`${api}/search`, { params: { query: `to:"${to}"` } })
        ids = found.parse(await answer.json()).messages.map(({ ID }) => ID)
        return ids
      },
      { message: `one mail to ${to}`, timeout: 15_000 },
    )
    .toHaveLength(1)

  const answer = await request.get(`${api}/message/${ids[0]}`)
  const { Text } = message.parse(await answer.json())
  const link = Text.match(/https?:\/\/\S+/g)?.find((url) => new URL(url).pathname === path)
  if (!link) {
    throw new Error(`the mail to ${to} has no link to ${path}:\n${Text}`)
  }
  return link
}
