// What a pull request body must say beyond its code: how an AI tool was used (the "AI assistance"
// section of the pull request template), and only repositories of ours that its reader can open. The
// body is the contributor's own text, so CI runs this when the body is edited, not only when code is
// pushed (.github/workflows/pull-request.yml). It runs on node alone, in the job that checks the
// title, so the check costs no Go toolchain.

const disclosureHeading = '## AI assistance'
const checkedBox = /^\s*[-*]\s*\[[xX]\]\s*\S/

// The text under a `## ` heading, up to the next `## ` heading; undefined when the heading is not
// there.
function sectionOf(body: string, heading: string): string | undefined {
  const lines = body.split(/\r?\n/)
  const start = lines.findIndex((line) => line.trim() === heading)
  if (start === -1) {
    return undefined
  }
  const rest = lines.slice(start + 1)
  const end = rest.findIndex((line) => line.trim().startsWith('## '))
  return (end === -1 ? rest : rest.slice(0, end)).join('\n')
}

// Undefined when the body has an "AI assistance" section with exactly one checked option, the
// reason otherwise: the person who opens the pull request says how an AI tool was used, in one
// place a reviewer reads first.
export function checkDisclosure(body: string): string | undefined {
  const section = sectionOf(body, disclosureHeading)
  if (section === undefined) {
    return (
      `the pull request body has no "${disclosureHeading}" section: keep the section of the pull ` +
      'request template and check the one option that says how an AI tool was used'
    )
  }
  const checked = section.split('\n').filter((line) => checkedBox.test(line)).length
  if (checked !== 1) {
    return (
      `check exactly one option under "${disclosureHeading}" (found ${checked} checked): the one ` +
      'that says how an AI tool was used'
    )
  }
  return undefined
}

// The organisation's public repositories, in lower case as GitHub compares them. A new one is added here.
const publicRepositories = new Set([
  'ent',
  'getsphericon.github.io',
  'go-cache-action',
  'integrations',
  'sphericon',
  'sphericon-sdk-dotnet',
  'sphericon-sdk-go',
  'sphericon-sdk-java',
  'sphericon-sdk-node',
  'sphericon-sdk-php',
  'sphericon-sdk-python',
  'sphericon-sdk-ruby',
])
// `getsphericon/<name>` in a reference, a link or an API path; an image of ghcr.io and an npm package
// have the same form and name no repository.
const repositoryReference = /(?<!ghcr\.io\/|[@\w-])getsphericon\/([\w-]+(?:\.[\w-]+)*)/gi

// Undefined when every repository of the organisation that the body names is a public one, the line of
// the first other one otherwise.
export function checkRepositories(body: string): string | undefined {
  for (const [index, line] of body.split(/\r?\n/).entries()) {
    for (const [, name = ''] of line.matchAll(repositoryReference)) {
      const repository = name.toLowerCase().replace(/\.git$/, '')
      if (!publicRepositories.has(repository)) {
        return (
          `line ${index + 1} of the pull request body names a getsphericon repository that is not in the ` +
          'list of public ones (mise/scripts/check-pr-body.ts): say what the change needs in the body itself'
        )
      }
    }
  }
  return undefined
}

if (import.meta.main) {
  const body = process.env.SPHERICON_PR_BODY
  if (body === undefined) {
    process.stderr.write('error: set SPHERICON_PR_BODY to the pull request body\n')
    process.exit(1)
  }
  const problems = [checkDisclosure(body), checkRepositories(body)].filter(
    (problem) => problem !== undefined,
  )
  if (problems.length > 0) {
    process.stderr.write(problems.map((problem) => `error: ${problem}\n`).join(''))
    process.exit(1)
  }
}
