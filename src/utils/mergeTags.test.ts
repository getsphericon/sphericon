import { expect, test } from 'vitest'

import {
  CONTACT_TAGS,
  EVENT,
  automationTags,
  awaitedActionTag,
  awaitedEvent,
  channelTags,
  httpResponse,
  propertyPaths,
  propertyTag,
  usesFooterTag,
  withoutSchemeBeforeVariable,
} from './mergeTags.ts'

test('names a plain property of the triggering Event with a dot', () => {
  expect(propertyTag(EVENT, ' amount ')).toBe('event.properties.amount')
})

test('names a property whose name is no plain word in brackets', () => {
  expect(propertyTag(EVENT, 'card hint')).toBe('event.properties["card hint"]')
  expect(propertyTag(EVENT, 'plan-id')).toBe('event.properties["plan-id"]')
})

test('names no property for a blank name or one a tag cannot quote', () => {
  expect(propertyTag(EVENT, '  ')).toBeNull()
  expect(propertyTag(EVENT, 'say "hi"')).toBeNull()
  expect(propertyTag(EVENT, 'a}}b')).toBeNull()
})

test('names the action and a property of the Event a Wait for event arrived on by its name', () => {
  expect(awaitedActionTag('purchase')).toBe('awaited.purchase.action')
  expect(propertyTag(awaitedEvent('purchase'), 'product')).toBe(
    'awaited.purchase.properties.product',
  )
  expect(propertyTag(awaitedEvent('purchase'), 'line item')).toBe(
    'awaited.purchase.properties["line item"]',
  )
})

test("a key of an HTTP step's response is read from its body, and its status is a tag of its own", () => {
  expect(propertyTag(httpResponse('coupon'), 'code')).toBe('http.coupon.body.code')
  expect(propertyTag(httpResponse('coupon'), 'valid until')).toBe('http.coupon.body["valid until"]')
  expect(automationTags(['purchase'], ['coupon'])).toEqual({
    tags: ['event.action', 'awaited.purchase.action', 'http.coupon.status'],
    sources: ['event', 'awaited.purchase', 'http.coupon'],
  })
})

test("an Event's properties and an HTTP step's response are named under their source", () => {
  expect(propertyPaths(automationTags(['purchase'], ['coupon']).sources)).toEqual([
    'event.properties.',
    'awaited.purchase.properties.',
    'http.coupon.body.',
  ])
})

test('each Channel offers the tags its render binds around the bound ones', () => {
  const bound = automationTags([], [])
  const contact = CONTACT_TAGS

  expect(channelTags('email', bound)).toEqual([
    ...contact,
    'telegram_start_url',
    'event.action',
    'unsubscribe_url',
    'postal_address',
    'postal_address_line',
  ])
  expect(channelTags('sms', bound)).toEqual([...contact, 'event.action', 'unsubscribe_url'])
  expect(channelTags('telegram', bound)).toEqual([
    ...contact,
    'telegram_start_url',
    'event.action',
    'unsubscribe_url',
  ])
})

test('a link whose whole address is a variable loses the scheme the link toolbar put before it', () => {
  expect(withoutSchemeBeforeVariable('https://{{ unsubscribe_url }}')).toBe('{{ unsubscribe_url }}')
  expect(withoutSchemeBeforeVariable('http://{{unsubscribe_url}}')).toBe('{{unsubscribe_url}}')
  expect(withoutSchemeBeforeVariable('https://{{ unsubscribe_url }}/x')).toBe(
    'https://{{ unsubscribe_url }}/x',
  )
  expect(withoutSchemeBeforeVariable('https://{{ shop_host }}')).toBe('https://{{ shop_host }}')
  expect(withoutSchemeBeforeVariable('http://{{ first_name }}')).toBe('http://{{ first_name }}')
  expect(withoutSchemeBeforeVariable('https://acme.co')).toBe('https://acme.co')
})

const run = (text: string) => ({ type: 'text', text })
const variable = (name: string, fallback = '') => ({
  type: 'variable',
  props: { name, fallback },
})

test.each([
  { what: 'a variable', content: [variable('postal_address')], uses: true },
  { what: 'the one-line address', content: [variable('postal_address_line')], uses: true },
  { what: 'a link', content: [{ type: 'link', href: '{{ unsubscribe_url }}' }], uses: true },
  { what: 'a variable with a fallback', content: [variable('postal_address', 'x')], uses: true },
  { what: 'its name as text', content: [run('Write postal_address here')], uses: false },
  {
    what: "another object's property",
    content: [variable('event.properties.postal_address')],
    uses: false,
  },
])('a block with $what uses a footer tag: $uses', ({ content, uses }) => {
  expect(usesFooterTag({ type: 'paragraph', content })).toBe(uses)
})
