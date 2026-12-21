import { HttpResponse } from 'msw'

import { zSiteErrorCode } from '../generated/site/zod.gen.ts'

// The error catalog's generic code of a status, as the backend answers when a refusal names none.
const STATUS_CODES: Record<number, string> = {
  400: 'invalid_request',
  401: 'unauthorized',
  402: 'license_required',
  403: 'forbidden',
  404: 'not_found',
  409: 'invalid_state',
  413: 'payload_too_large',
  428: 'input_required',
  429: 'rate_limited',
  503: 'unavailable',
}

// fieldProblems is a problem's `errors` list from the messages by the form's field name
// (`entries[1].name`), as the backend answers: a JSON Pointer to each field, a code and the detail.
function fieldProblems(byField: Record<string, string[]>) {
  return Object.entries(byField).flatMap(([name, details]) =>
    details.map((detail) => ({
      pointer: pointerOf(name),
      code: 'invalid_value',
      detail,
    })),
  )
}

export function siteFields(byField: Record<string, readonly string[]>) {
  return Object.fromEntries(
    Object.entries(byField).map(([name, details]) => [name, details.join('\n')]),
  )
}

export async function refusedWith(byField: Record<string, string[]>): Promise<never> {
  return await Promise.reject({ status: 400, fields: siteFields(byField) })
}

function pointerOf(name: string) {
  const segments = [...name.matchAll(/[^.[\]]+/g)].map(([segment]) =>
    segment.replaceAll('~', '~0').replaceAll('/', '~1'),
  )
  return segments.length === 0 ? '' : `/${segments.join('/')}`
}

// problem builds an RFC 9457 problem+json error response, the way the backend renders errors: every
// problem carries a `code`, the status's generic one unless the members name another. `fields` is
// the problem title, or the extra members of the problem document (detail, retryAfter, ...); an
// `errors` given as messages by field name is listed as the backend lists them. The status member
// is always set.
export function staffProblem(status: number, fields: string | Record<string, unknown> = 'Boom') {
  const members: Record<string, unknown> =
    typeof fields === 'string' ? { title: fields } : { ...fields }
  const errors = members.errors
  if (typeof errors === 'object' && errors !== null && !Array.isArray(errors)) {
    members.errors = fieldProblems(
      Object.fromEntries(Object.entries(errors).map(([name, details]) => [name, [details].flat()])),
    )
  }
  return HttpResponse.json(
    { code: STATUS_CODES[status] ?? 'invalid_request', ...members, status },
    { status, headers: { 'content-type': 'application/problem+json' } },
  )
}

// Site fixtures send only the validation result and use the HTTP response for status.
export function problem(status: number, content: string | Record<string, unknown> = 'Boom') {
  if (typeof content === 'string') {
    return HttpResponse.json({ fields: {}, form: content }, { status })
  }
  const { detail, title, errors, code, fields, form: summary, ...rest } = content
  const parsedCode = zSiteErrorCode.safeParse(code)
  const messages =
    typeof errors === 'object' && errors !== null
      ? siteFields(
          Object.fromEntries(
            Object.entries(errors).map(([name, message]) => [name, [message].flat()]),
          ),
        )
      : {}

  const fieldMessages = fields ?? messages
  const byField = typeof fieldMessages === 'object' ? Object.values(fieldMessages) : []
  // The Site response has no generic title or a summary that repeats a field message.
  const detailOrTitle = detail ?? (byField.length === 0 ? title : undefined)
  const form = summary ?? (byField.includes(detailOrTitle) ? undefined : detailOrTitle)

  return HttpResponse.json(
    {
      ...rest,
      fields: fieldMessages,
      ...(form === undefined ? {} : { form }),
      ...(parsedCode.success ? { code: parsedCode.data } : {}),
    },
    { status },
  )
}
