import type { FormConfig } from './generated/forms/models.ts'

// A browser reads the response stream on its own clock. Resolve the body in a
// microtask so advancing the fake clock to the next refresh cannot time out a read.
export function formTestResponse(data: object, init?: ResponseInit): Response {
  const body = JSON.stringify(data)
  return Object.assign(new Response(body, init), { text: async () => Promise.resolve(body) })
}

export function formTestConfig(config: FormConfig, age: string): Response {
  return formTestResponse(config, { headers: { Age: age } })
}
