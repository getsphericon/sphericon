import { TelegramBroadcastContentInput as zTelegramBroadcastContentInput } from '../generated/site-orval/forms.ts'
import type {
  TelegramBroadcastContentInput,
  TelegramButton,
} from '../generated/site-orval/models.ts'
import { maxItemsOf, maxLengthOf } from './bounds.ts'

// The most characters Telegram takes in a text message, and in the caption of a photo.
// Telegram's own limits, which the editor counts live; the API refuses a longer text
const TELEGRAM_TEXT_LIMIT = 4096
// Telegram's own limit, counted live in the editor; the API refuses a longer caption
const TELEGRAM_CAPTION_LIMIT = 1024
// The longest label an unsubscribe button takes, and the most link buttons a message carries: the
// contract's bounds, so the editor stops before the API refuses.
export const TELEGRAM_UNSUBSCRIBE_LIMIT = maxLengthOf(
  zTelegramBroadcastContentInput.shape.unsubscribeButton.unwrap(),
)
export const TELEGRAM_MAX_BUTTONS = maxItemsOf(
  zTelegramBroadcastContentInput.shape.buttons.unwrap(),
)

// Telegram's message content (ADR 0078) as the editor holds it, every field of the contract's: an
// imageUrl of '' is a text message, an unsubscribeButton of '' carries no button. The Automation step
// and the Broadcast both edit this value.
export type TelegramContentValue = Required<Omit<TelegramBroadcastContentInput, 'channel'>>

// The limit that applies: a caption with an image, a text without one.
export function telegramLimit(imageUrl: string): number {
  return imageUrl.trim() === '' ? TELEGRAM_TEXT_LIMIT : TELEGRAM_CAPTION_LIMIT
}

// Telegram's escapes for text: only these three (it reads no named entity but &quot;), and &quot;
// for an attribute value.
export const ESCAPES: Record<string, string> = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
}

// The inline tags Telegram takes, each spelling under the one it is written as.
export const INLINE_TAGS: Record<string, string> = {
  b: 'b',
  strong: 'b',
  i: 'i',
  em: 'i',
  u: 'u',
  ins: 'u',
  s: 's',
  strike: 's',
  del: 's',
  code: 'code',
  'tg-spoiler': 'tg-spoiler',
}

// The buttons a draft may send: those with a label and an URL (a half-typed row is dropped).
export function completeButtons(buttons: TelegramButton[]): TelegramButton[] {
  return buttons.filter((b) => b.label.trim() !== '' && b.url.trim() !== '')
}
