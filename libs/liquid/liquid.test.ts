import { describe, expect, it } from 'vitest'

import { liquidEnd, readsVariable, splitLiquid } from './liquid.ts'
import reads from './testdata/reads.json' with { type: 'json' }
import scan from './testdata/scan.json' with { type: 'json' }

describe('splitLiquid', () => {
  it.each([
    [
      'has the text at even places and the tags at odd ones',
      'Hi {{ name }}, {% if a %}x{% endif %}',
      ['Hi ', '{{ name }}', ', ', '{% if a %}', 'x', '{% endif %}', ''],
    ],
    ['returns plain text whole', 'no tags', ['no tags']],
    ['returns empty text whole', '', ['']],
    [
      'keeps a comparison inside a tag',
      '{% if a > b %}<{% endif %}',
      ['', '{% if a > b %}', '<', '{% endif %}', ''],
    ],
    [
      'does not end a tag at a quoted closing brace',
      'a {{ x | default: "}}" }} b',
      ['a ', '{{ x | default: "}}" }}', ' b'],
    ],
    [
      'does not end a tag at a quoted closing percent',
      "{% if a == '%}' %}",
      ['', "{% if a == '%}' %}", ''],
    ],
    ['takes an unterminated tag as text', 'a {{ name', ['a {{ name']],
    [
      'takes an unterminated tag after a tag as text',
      '{{ a }} b {% if',
      ['', '{{ a }}', ' b {% if'],
    ],
    ['takes an unterminated quoted tag as text', '{{ "a }}', ['{{ "a }}']],
  ])('%s', (_name, text, parts) => {
    expect(splitLiquid(text)).toEqual(parts)
  })
})

describe('liquidEnd', () => {
  it.each([
    { name: 'is the index after the tag opening at the place', text: 'x{{ a }}y', at: 1, end: 8 },
    { name: 'is -1 where no tag opens', text: 'x{{ a }}y', at: 0, end: -1 },
    { name: 'is -1 where the tag never closes', text: '{{ a', at: 0, end: -1 },
    { name: 'finds the longest tag', text: `{{${' '.repeat(8188)}}}`, at: 0, end: 8192 },
    { name: 'is -1 for a longer one', text: `{{${' '.repeat(8189)}}}`, at: 0, end: -1 },
  ])('$name', ({ text, at, end }) => {
    expect(liquidEnd(text, at)).toBe(end)
  })
})

// The table libs/liquid reads too: where a tag ends is the same on both sides.
describe('the shared table of tags', () => {
  it.each(scan.cases)('$name', ({ text, tags }) => {
    expect(splitLiquid(text).filter((_, i) => i % 2 === 1)).toEqual(tags)
  })
})

// The table libs/liquid reads too: what a render reads is the same on both sides.
describe('the shared table of reads', () => {
  it.each(reads.cases)('$name', ({ text, reads: expected }) => {
    expect(readsVariable(text, 'url')).toBe(expected)
  })
})
