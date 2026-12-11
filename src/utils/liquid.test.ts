import { describe, expect, it } from 'vitest'

import scan from '../../internal/kernel/liquid/testdata/scan.json' with { type: 'json' }
import { liquidEnd, splitLiquid } from './liquid.ts'

describe('splitLiquid', () => {
  it('has the text at even places and the tags at odd ones', () => {
    expect(splitLiquid('Hi {{ name }}, {% if a %}x{% endif %}')).toEqual([
      'Hi ',
      '{{ name }}',
      ', ',
      '{% if a %}',
      'x',
      '{% endif %}',
      '',
    ])
  })

  it('returns plain text whole', () => {
    expect(splitLiquid('no tags')).toEqual(['no tags'])
    expect(splitLiquid('')).toEqual([''])
  })

  it('keeps a comparison inside a tag', () => {
    expect(splitLiquid('{% if a > b %}<{% endif %}')).toEqual([
      '',
      '{% if a > b %}',
      '<',
      '{% endif %}',
      '',
    ])
  })

  it('does not end a tag at a quoted closing brace', () => {
    expect(splitLiquid('a {{ x | default: "}}" }} b')).toEqual([
      'a ',
      '{{ x | default: "}}" }}',
      ' b',
    ])
    expect(splitLiquid("{% if a == '%}' %}")).toEqual(['', "{% if a == '%}' %}", ''])
  })

  it('takes an unterminated tag as text', () => {
    expect(splitLiquid('a {{ name')).toEqual(['a {{ name'])
    expect(splitLiquid('{{ a }} b {% if')).toEqual(['', '{{ a }}', ' b {% if'])
    expect(splitLiquid('{{ "a }}')).toEqual(['{{ "a }}'])
  })
})

describe('liquidEnd', () => {
  it('is the index after the tag opening at the place', () => {
    expect(liquidEnd('x{{ a }}y', 1)).toBe(8)
  })

  it('is -1 where no tag opens or it never closes', () => {
    expect(liquidEnd('x{{ a }}y', 0)).toBe(-1)
    expect(liquidEnd('{{ a', 0)).toBe(-1)
  })
})

// The table internal/kernel/liquid reads too: where a tag ends is the same on both sides.
describe('the shared table of tags', () => {
  it.each(scan.cases)('$name', ({ text, tags }) => {
    expect(splitLiquid(text).filter((_, i) => i % 2 === 1)).toEqual(tags)
  })
})
