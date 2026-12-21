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
