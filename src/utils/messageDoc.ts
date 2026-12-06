import * as z from 'zod'

import type { EditorDocument } from '../generated/site/types.gen.ts'
import { jsonText } from './jsonText.ts'

// The editor's JSON document, as the API carries it: an opaque object the server checks.
export type MessageDoc = EditorDocument

// The visual editor's JSON export meets its document value here.
export const docCodec: z.ZodType<MessageDoc, string> = jsonText.pipe(z.record(z.string(), z.json()))

// Whether a picture is still uploading anywhere in a value (a document, or a form's values that hold
// one): the editor shows it from a local `blob:` address until the upload answers with its public
// one, and the server refuses a `blob:` address, so a value that holds one is not saved yet.
export function uploading(value: unknown): boolean {
  if (typeof value !== 'object' || value === null) {
    return false
  }
  const { type, attrs } = value as { type?: unknown; attrs?: unknown }
  const src = typeof attrs === 'object' && attrs !== null ? (attrs as { src?: unknown }).src : null
  if (type === 'image' && typeof src === 'string' && src.startsWith('blob:')) {
    return true
  }
  return Object.values(value).some((child) => uploading(child))
}
