// What a pull request body must say beyond its code: how an AI tool was used (the "AI assistance"
// section of the pull request template). The body is the contributor's own text, so CI runs this
// when the body is edited, not only when code is pushed (.github/workflows/pull-request.yml). It
// runs on node alone, in the job that checks the title, so the check costs no Go toolchain.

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

if (import.meta.main) {
  const body = process.env.SPHERICON_PR_BODY
  if (body === undefined) {
    process.stderr.write('error: set SPHERICON_PR_BODY to the pull request body\n')
    process.exit(1)
  }
  const problem = checkDisclosure(body)
  if (problem !== undefined) {
    process.stderr.write(`error: ${problem}\n`)
    process.exit(1)
  }
}
