import { describe, expect, it } from 'vitest'

import { checkDisclosure, checkRepositories } from './check-pr-body.ts'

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

describe('checkRepositories', () => {
  it.each([
    ['no repository', 'Closes #12'],
    ['this repository', 'Follows getsphericon/sphericon#12.'],
    ['another public repository', 'Needs https://github.com/getsphericon/integrations/pull/3'],
    ['the site at the end of a sentence', 'Documented in getsphericon/getsphericon.github.io.'],
    ['a server SDK', 'Installed from github:getsphericon/sphericon-sdk-node.'],
    ['a clone address', 'git clone https://github.com/getsphericon/ent.git'],
    ['another case', 'See GetSphericon/Sphericon#12'],
    ['a container image', 'Pull ghcr.io/getsphericon/example-image:latest'],
    ['the site address', 'https://getsphericon.com/docs/configuration'],
    ['a placeholder', 'gh issue view -R getsphericon/<name> 12'],
  ])('accepts %s', (_name, body) => {
    expect(checkRepositories(body)).toBeUndefined()
  })

  it.each([
    ['an issue', 'Closes getsphericon/example#12', 'line 1 '],
    ['a link', 'x\r\n\r\nhttps://github.com/getsphericon/example/issues/12', 'line 3 '],
    ['an API path', 'gh api repos/getsphericon/example/issues', 'line 1 '],
    ['another case', 'GetSphericon/Example', 'line 1 '],
    ['a name that starts as a public one', 'getsphericon/sphericon-example', 'line 1 '],
    ['a comment', '<!-- getsphericon/example -->', 'line 1 '],
    ['one beside a public one', 'getsphericon/ent, getsphericon/example', 'line 1 '],
  ])('refuses %s', (_name, body, want) => {
    expect(checkRepositories(body)).toContain(want)
  })
})
