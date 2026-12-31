import { FormBlockUrlMaxLength } from './formBlockBounds.gen.ts'

// The ids of the Form steps: until the content is a graph of steps, every version holds exactly two.
export const FormStep = { capture: 'capture', success: 'success' } as const
export type FormStep = (typeof FormStep)[keyof typeof FormStep]

interface Leaf<Type extends string, Props> {
  type: Type
  props: Props & { id: string }
}

export type FormBlock =
  | Leaf<'Heading', { text: string }>
  | Leaf<'Text', { text: string }>
  | Leaf<'Email', { label: string }>
  | Leaf<'FirstName', { label: string }>
  | Leaf<'Permission', { label: string }>
  | Leaf<'Button', { label: string; action: 'submit' }>
  | Leaf<'Image', { url: string; alt: string }>
  | Leaf<'UrlButton', { label: string; url: string }>
  | Leaf<'CloseButton', { label: string }>
  // Shown only while the Workspace sends marketing email to a Verified address alone (ADR 0428).
  | Leaf<'CheckInbox', { text: string }>

export interface FormDocument {
  root: {
    props: {
      theme: { background: string; text: string; accent: string; accentText: string }
      capture: FormBlock[]
      success: FormBlock[]
    }
  }
  content: []
  zones?: Record<string, never>
}

// The public host sends validated Puck Data. Check the boundary before using a response so
// a stale or incomplete document fails closed in the SDK instead of mounting half a form.
export function isFormDocument(value: unknown): value is FormDocument {
  if (!isRecord(value) || !isRecord(value.root) || !isRecord(value.root.props)) {
    return false
  }
  const { theme, capture, success } = value.root.props
  return (
    isRecord(theme) &&
    ['background', 'text', 'accent', 'accentText'].every(
      (name) => typeof theme[name] === 'string',
    ) &&
    Array.isArray(capture) &&
    capture.every((block) => isFormBlock(block)) &&
    Array.isArray(success) &&
    success.every((block) => isFormBlock(block)) &&
    Array.isArray(value.content) &&
    value.content.length === 0 &&
    (value.zones === undefined || (isRecord(value.zones) && Object.keys(value.zones).length === 0))
  )
}

function isFormBlock(value: unknown): value is FormBlock {
  if (!isRecord(value) || !isRecord(value.props) || typeof value.props.id !== 'string') {
    return false
  }
  switch (value.type) {
    case 'Heading':
    case 'Text':
    case 'CheckInbox':
      return typeof value.props.text === 'string'
    case 'Image':
      return typeof value.props.url === 'string' && typeof value.props.alt === 'string'
    case 'UrlButton':
      return typeof value.props.url === 'string' && typeof value.props.label === 'string'
    case 'CloseButton':
    case 'Email':
    case 'FirstName':
    case 'Permission':
      return typeof value.props.label === 'string'
    case 'Button':
      return typeof value.props.label === 'string' && value.props.action === 'submit'
    default:
      return false
  }
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

// A saved draft may still contain an unsafe URL. Validate before assigning any DOM URL.
export function formBlockURL(value: string): URL | undefined {
  if (
    value.length > FormBlockUrlMaxLength ||
    !/^https?:\/\/[^/]/iu.test(value) ||
    /[\s\\<>{}]/u.test(value) ||
    /\p{Cc}/u.test(value) ||
    value.split(/[/?#]/u)[2]?.includes('@')
  ) {
    return undefined
  }
  try {
    return new URL(value)
  } catch {
    return undefined
  }
}
