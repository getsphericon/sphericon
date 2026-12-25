// `mise run check:copies`, the TypeSpec half of rule 6: fails when an enum repeats the members of
// another instead of spreading it (enumcopies.ts).
import { findContractEnumCopies } from './enumcopies.ts'

const findings = await findContractEnumCopies(process.cwd(), ['typespec', 'ee/typespec'])
for (const finding of findings) {
  process.stderr.write(`${finding}\n`)
}
process.exitCode = findings.length > 0 ? 1 : 0
