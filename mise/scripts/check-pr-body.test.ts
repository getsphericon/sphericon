import { describe, expect, it } from 'vitest'

import { checkDisclosure } from './check-pr-body.ts'

describe('checkDisclosure', () => {
  it.each(
    Object.entries({
      first:
        '## Summary\n\nx\n\n## AI assistance\n\n- [x] No AI tool was used.\n- [ ] An AI tool helped.\n- [ ] An AI tool wrote it.\n',
      last: '## AI assistance\n\n- [ ] No AI tool was used.\n- [ ] An AI tool helped.\n- [X] An AI tool wrote it.\n',
      'before others':
        '## AI assistance\n\n- [ ] No AI tool was used.\n- [x] An AI tool helped.\n\n## Checklist\n\n- [x] Docs\n',
      'star bullets': '## AI assistance\n\n* [x] No AI tool was used.\n* [ ] An AI tool helped.\n',
      'windows lines':
        '## AI assistance\r\n\r\n- [x] No AI tool was used.\r\n- [ ] An AI tool helped.\r\n',
    }),
  )('accepts one checked option: %s', (_name, body) => {
    expect(checkDisclosure(body)).toBeUndefined()
  })

  it.each([
    ['no section', '## Summary\n\nx\n', 'no "## AI assistance" section'],
    ['empty body', '', 'no "## AI assistance" section'],
    [
      'none checked',
      '## AI assistance\n\n- [ ] No AI tool was used.\n- [ ] An AI tool helped.\n',
      'found 0 checked',
    ],
    [
      'two checked',
      '## AI assistance\n\n- [x] No AI tool was used.\n- [x] An AI tool helped.\n',
      'found 2 checked',
    ],
    [
      'a checked box elsewhere',
      '## AI assistance\n\n- [ ] No AI tool was used.\n\n## Checklist\n\n- [x] Docs\n',
      'found 0 checked',
    ],
    [
      'section named by prose',
      'The AI assistance section is below.\n- [x] fine\n',
      'no "## AI assistance" section',
    ],
    [
      'heading of another level',
      '### AI assistance\n\n- [x] No AI tool was used.\n',
      'no "## AI assistance" section',
    ],
    [
      'box without a label',
      '## AI assistance\n\n- [x]\n- [ ] An AI tool helped.\n',
      'found 0 checked',
    ],
    [
      'heading with trailing text',
      '## AI assistance (required)\n\n- [x] No AI tool was used.\n',
      'no "## AI assistance" section',
    ],
  ])('refuses %s', (_name, body, want) => {
    expect(checkDisclosure(body)).toContain(want)
  })
})
