import type { FormConfig } from './generated/forms/models.ts'

// A browser reads the response stream on its own clock. Resolve the body in a
// microtask so advancing the fake clock to the next refresh cannot time out a read.
export function formTestConfig(config: FormConfig, age: string): Response {
  const body = JSON.stringify(config)
  return Object.assign(new Response(body, { headers: { Age: age } }), {
    text: async () => Promise.resolve(body),
  })
}
