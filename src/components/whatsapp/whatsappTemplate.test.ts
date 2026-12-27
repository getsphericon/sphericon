import { describe, expect, test } from 'vitest'

import type { WhatsAppTemplate, WhatsAppTemplateButton } from '../../generated/site-orval/models.ts'
import {
  contentOfTemplate,
  filledText,
  isLink,
  lacksOptOut,
  mayBeLink,
  takesValues,
  templateKey,
  usesUnsubscribeLink,
} from './whatsappTemplate.ts'

const button = (fields: Partial<WhatsAppTemplateButton>): WhatsAppTemplateButton => ({
  index: 0,
  kind: 'quick_reply',
  text: 'Yes',
  url: '',
  phoneNumber: '',
  variables: [],
  tracksSuffix: false,
  optOut: false,
  opensUnsubscribeLink: false,
  breaksUnsubscribeLink: false,
  ...fields,
})

const template = (fields: Partial<WhatsAppTemplate>): WhatsAppTemplate => ({
  name: 'sale',
  language: 'en_US',
  header: null,
  body: { text: '', variables: [] },
  footer: '',
  buttons: [],
  ...fields,
})

test('a template takes a blank value per variable, of the body, header and URL buttons', () => {
  const name = { placeholder: '1', parameterName: '' }
  const url = 'https://shop.example.com/{{1}}'

  const content = contentOfTemplate(
    template({
      header: { text: 'For {{1}}', variables: [name], mediaKind: 'image' },
      body: { text: 'Hi {{1}}', variables: [name] },
      buttons: [button({ index: 1, kind: 'url', url, variables: [name] }), button({ index: 2 })],
    }),
  )

  expect(content).toEqual({
    templateName: 'sale',
    templateLanguage: 'en_US',
    body: [{ ...name, value: '' }],
    headerText: { ...name, value: '' },
    headerMedia: { kind: 'image', url: '' },
    buttons: [{ index: 1, parameterName: '', url, suffix: '' }],
  })
})

test.each([
  { values: { body: ['Alice'], buttons: ['sale'] }, takes: true },
  { values: { body: [], buttons: ['sale'] }, takes: false },
  { values: { body: ['Alice'], buttons: [] }, takes: false },
])('a template of one body value and one suffix takes $values: $takes', ({ values, takes }) => {
  const variables = [{ placeholder: '1', parameterName: '' }]

  const got = takesValues(
    template({
      body: { text: 'Hi {{1}}', variables },
      buttons: [button({ index: 0 }), button({ index: 1, kind: 'url', variables })],
    }),
    values,
  )

  expect(got).toBe(takes)
})

test('a variable without a value keeps its braces', () => {
  const variables = [
    { placeholder: '1', parameterName: '' },
    { placeholder: '2', parameterName: '' },
  ]

  expect(filledText('{{1}} and {{2}}', variables, ['$&', ''])).toBe('$& and {{2}}')
})

test('one name in two languages has two keys', () => {
  expect(templateKey('sale', 'en_US')).not.toBe(templateKey('sale', 'es'))
})

describe('links', () => {
  test.each([
    ['https://example.com', true, true],
    [' http://example.com', true, true],
    ['{{ unsubscribe_url }}', false, true],
    ['{% if a %}x{% endif %}', false, true],
    ['spring', false, false],
  ])('%s is a link: %s, may be one: %s', (value, link, may) => {
    expect([isLink(value), mayBeLink(value)]).toEqual([link, may])
  })

  test.each([
    ['{{ unsubscribe_url }}', true],
    ['{{- unsubscribe_url | default: "" }}', true],
    ['{{ unsubscribe_urls }}', false],
    ['unsubscribe_url', false],
  ])('%s holds the unsubscribe link: %s', (source, uses) => {
    expect(usesUnsubscribeLink(source)).toBe(uses)
  })
})

test.each([
  ['no buttons', [], false],
  ['quick replies, none unsubscribing', [button({})], true],
  ['one unsubscribing', [button({}), button({ index: 1, optOut: true })], false],
  ['a link alone', [button({ kind: 'url' })], false],
])('%s lacks an opt-out: %s', (_, buttons, lacks) => {
  expect(lacksOptOut(template({ buttons }))).toBe(lacks)
})
