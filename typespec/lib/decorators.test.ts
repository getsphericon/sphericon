// The contract decorators against the fixtures in testdata/: each fixture marks the statement
// that must fail with `// expect-next-line: <code>` (the statement runs to the next blank line),
// and compiling it reports exactly those diagnostics. The well-formed declarations of the
// fixtures are checked for the extension they write. Run by `mise run test:typespec`.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { test } from 'node:test'

import { compile, getSourceLocation, NodeHost } from '@typespec/compiler'
import type { Program } from '@typespec/compiler'
import { getExtensions } from '@typespec/openapi'
import { getOpenAPI3 } from '@typespec/openapi3'

import { openFigureName, perRecipientName } from './decorators.ts'

const testdata = join(import.meta.dirname, 'testdata')

interface Expected {
  code: string
  first: number
  last: number
}

/** The `expect-next-line` marks of a fixture, each with the line range of its statement (1-based). */
function expectations(source: string): Expected[] {
  const lines = source.split('\n')
  const out: Expected[] = []
  for (const [i, line] of lines.entries()) {
    const mark = /\/\/ expect-next-line: (\S+)/.exec(line)
    if (mark?.[1] === undefined) {
      continue
    }
    let last = i + 1
    while (last < lines.length && lines[last]?.trim() !== '') {
      last++
    }
    out.push({ code: mark[1], first: i + 2, last })
  }
  return out
}

/** Compiles the fixture and asserts that it reports exactly the diagnostics its marks expect. */
async function assertDiagnostics(name: string): Promise<Program> {
  const path = join(testdata, name)
  const program = await compile(NodeHost, path, { noEmit: true })
  const expected = expectations(readFileSync(path, 'utf8'))
  const got = program.diagnostics.map((d) => {
    const location = getSourceLocation(d.target as Parameters<typeof getSourceLocation>[0])
    assert.ok(location, `a diagnostic with no location: ${d.code} ${d.message}`)
    const line = location.file.getLineAndCharacterOfPosition(location.pos).line + 1
    return { code: d.code, line, file: location.file.path, message: d.message }
  })
  for (const d of got) {
    assert.equal(d.file, path, `a diagnostic outside the fixture: ${d.code} ${d.message}`)
  }
  const unmatched = [...got]
  for (const e of expected) {
    const at = unmatched.findIndex(
      (d) => d.code === e.code && d.line >= e.first && d.line <= e.last,
    )
    assert.notEqual(at, -1, `${name}:${e.first}: expected ${e.code}`)
    unmatched.splice(at, 1)
  }
  assert.deepEqual(
    unmatched.map((d) => `${name}:${d.line}: ${d.code} ${d.message}`),
    [],
    'unexpected diagnostics',
  )
  return program
}

/** The value of an extension on a type of the fixture, by its TypeSpec reference. */
function extension(program: Program, reference: string, key: `x-${string}`): unknown {
  const [type] = program.resolveTypeReference(reference)
  assert.ok(type, `no type ${reference}`)
  return getExtensions(program, type).get(key)
}

await test('@mcp refuses a malformed projection and writes a well-formed one', async () => {
  const program = await assertDiagnostics('mcp.tsp')
  const tool = extension(program, 'Fixture.tool', 'x-mcp')
  assert.deepEqual(tool, { name: 'contacts_list' })
  const twice = extension(program, 'Fixture.twice', 'x-mcp')
  assert.deepEqual(twice, { hidden: true })
})

await test('a decorator typed by a contract enum takes only its members, once', async () => {
  await assertDiagnostics('arguments.tsp')
})

await test('on /ui an operation of a Workspace declares its Permissions, and only it', async () => {
  const program = await assertDiagnostics('site.tsp')
  assert.deepEqual(extension(program, 'Fixture.members', 'x-required-permissions'), [
    'members:manage',
  ])
  assert.deepEqual(extension(program, 'Fixture.contacts', 'x-required-permissions'), [])
  assert.equal(extension(program, 'Fixture.contacts', 'x-allowed-while-withheld'), true)
  assert.equal(extension(program, 'Fixture.login', 'x-rate-limit'), 'login')
  assert.equal(
    extension(program, 'Fixture.organization', 'x-required-organization-role'),
    'billing_member',
  )
})

await test('on /ui-staff an operation that takes a sign-in declares its Staff permissions', async () => {
  const program = await assertDiagnostics('staff.tsp')
  assert.deepEqual(extension(program, 'Fixture.jobs', 'x-required-permissions'), ['jobs.read'])
  assert.deepEqual(extension(program, 'Fixture.me', 'x-required-permissions'), [])
})

await test('on /api every operation declares its scopes, a template its argument', async () => {
  const program = await assertDiagnostics('scopes.tsp')
  assert.deepEqual(extension(program, 'Fixture.contacts', 'x-required-scopes'), ['contacts:read'])
  assert.deepEqual(extension(program, 'Fixture.me', 'x-required-scopes'), [])
  assert.deepEqual(extension(program, 'Fixture.Events.list', 'x-required-scopes'), ['events:read'])
  assert.deepEqual(
    extension(program, 'Fixture.organizationWorkspaces', 'x-required-organization-scopes'),
    ['workspaces:read'],
  )
})

await test('every operation answers its errors with the Problem as its default response', async () => {
  await assertDiagnostics('problem.tsp')
})

await test('the site declares just its own default error response', async () => {
  await assertDiagnostics('site-error.tsp')
})

await test('every success response of /api declares the RateLimit and RateLimit-Policy headers', async () => {
  await assertDiagnostics('ratelimit-headers.tsp')
})

await test('@derivedErrors derives 429 from the rate-limit headers and 412 and 428 from If-Match', async () => {
  const program = await assertDiagnostics('derived-errors.tsp')
  const [record] = await getOpenAPI3(program, { 'openapi-versions': ['3.2.0'] })
  assert.ok(record && !record.versioned, 'no document emitted')
  const statuses = (path: string, verb: 'get' | 'patch' | 'post') => {
    const operation = record.document.paths[path]?.[verb]
    assert.ok(operation, `no operation ${verb} ${path}`)
    return Object.keys(operation.responses ?? {})
  }
  // Without If-Match: the 429 and the default, no 412 or 428.
  assert.deepEqual(statuses('/contacts', 'get'), ['200', '429', 'default'])
  // With If-Match: all three.
  assert.deepEqual(statuses('/contacts/{contactId}', 'patch'), [
    '200',
    '412',
    '428',
    '429',
    'default',
  ])
  // Not limited, no If-Match: nothing derived.
  assert.deepEqual(statuses('/ping', 'post'), ['204', 'default'])
  const limited = Object.entries(record.document.paths['/contacts']?.get?.responses ?? {}).find(
    ([status]) => status === '429',
  )?.[1]
  assert.ok(limited && !('$ref' in limited))
  assert.deepEqual(
    ['Retry-After', 'RateLimit', 'RateLimit-Policy'].filter(
      (h) => limited.headers?.[h] === undefined,
    ),
    [],
  )
})

await test('a raw @extension of a decorator key or additionalProperties is refused once per declaration, any other kept', async () => {
  const program = await assertDiagnostics('raw.tsp')
  assert.equal(extension(program, 'Fixture.Contact.email', 'x-something-else'), true)
})

await test('every operation and parameter is described, and every request body and resource has an example', async () => {
  await assertDiagnostics('documented.tsp')
})

await test('a description that names the code behind the contract is refused once, where it is written', async () => {
  await assertDiagnostics('descriptions.tsp')
})

await test('@grantable lists every member with its @grantedWith, only in a @grantable enum', async () => {
  const program = await assertDiagnostics('grants.tsp')
  assert.deepEqual(extension(program, 'Fixture.Grantable', 'x-grant-permissions'), [
    { scope: 'things:read' },
    { scope: 'things:write', permission: 'webhooks:manage' },
  ])
  assert.equal(extension(program, 'Fixture.Every', 'x-grant-permissions'), undefined)
})

await test('@problemStatuses lists the @status of each member, only in a @problemStatuses enum', async () => {
  const program = await assertDiagnostics('statuses.tsp')
  assert.deepEqual(extension(program, 'Fixture.Codes', 'x-statuses'), [
    { code: 'invalid', status: 400, generic: true },
    { code: 'taken', status: 409 },
  ])
  assert.equal(extension(program, 'Fixture.Every', 'x-statuses'), undefined)
})

await test('@sunset dates a deprecated operation, and every deprecated operation carries one', async () => {
  const program = await assertDiagnostics('sunset.tsp')
  assert.deepEqual(extension(program, 'Fixture.retiring', 'x-sunset'), {
    deprecated: '2027-01-15',
    sunset: '2027-07-01',
  })
  assert.equal(extension(program, 'Fixture.current', 'x-sunset'), undefined)
})

await test('@sunset takes two days of the calendar, the sunset after the deprecation', async () => {
  await assertDiagnostics('sunset-dates.tsp')
})

/** A component schema of the fixture's emitted OpenAPI document, of its one version. */
async function emittedSchema(program: Program) {
  const [record] = await getOpenAPI3(program, { 'openapi-versions': ['3.2.0'] })
  assert.ok(record, 'no service emitted')
  const document = record.versioned ? record.versions[0]?.document : record.document
  assert.ok(document, 'no document emitted')
  const schemas = new Map(Object.entries(document.components?.schemas ?? {}))
  return (name: string) => {
    const schema = schemas.get(name)
    assert.ok(schema !== undefined && !('$ref' in schema), `no schema ${name}`)
    return schema
  }
}

await test('a response carries every property it has: optional and nullable is refused once, where it is written', async () => {
  await assertDiagnostics('responses.tsp')
})

await test('every model of a request body is closed at every depth, an @openMap left open', async () => {
  const program = await assertDiagnostics('bodies.tsp')
  const schema = await emittedSchema(program)
  for (const name of ['Input', 'Content', 'Leaf', 'Group', 'Spread']) {
    assert.equal(schema(name).additionalProperties, false, `${name} is not closed`)
  }
  assert.deepEqual(schema('Properties').additionalProperties, {})
  assert.equal(schema('Output').additionalProperties, undefined, 'a response model is closed')
})

await test('@takesTheRead takes the read members an update does not declare, of any value, and stays closed', async () => {
  const program = await assertDiagnostics('bodies.tsp')
  const schema = await emittedSchema(program)
  const update = schema('UpdateThing')
  assert.equal(update.additionalProperties, false)
  assert.deepEqual(update.required, ['name'])
  assert.deepEqual(Object.keys(update.properties ?? {}), ['name', 'id', 'detail'])
  assert.deepEqual(
    Object.keys(update.properties?.['detail'] ?? {}),
    [],
    'a read member takes any value',
  )
  assert.equal(schema('Detail').additionalProperties, undefined, 'a response model is closed')
})

await test('an operation declares its effect consistently with its method and scopes', async () => {
  const program = await assertDiagnostics('effects.tsp')
  const preview = extension(program, 'Fixture.preview', 'x-effect')
  assert.equal(preview, 'read')
  const publish = extension(program, 'Fixture.publish', 'x-effect')
  assert.equal(publish, 'send')
})

await test('a per-recipient figure is the RevenuePerRecipient model, or the model or null', async () => {
  await assertDiagnostics('revenue-per-recipient.tsp')
})

await test('the frontend and the contract read the same per-recipient names', () => {
  const rule = readFileSync(
    new URL('../../ast-grep/rules/revenue-per-recipient-value.yml', import.meta.url),
    'utf8',
  )
  assert.equal(/per-recipient-name:\s*regex: '([^']+)'/.exec(rule)?.[1], perRecipientName.source)
})

await test('numeric open figures must carry confidence', async () => {
  await assertDiagnostics('open-figures.tsp')
})

await test('the frontend and contract use the same open figure names', () => {
  const rule = readFileSync(
    new URL('../../ast-grep/rules/open-figure-value.yml', import.meta.url),
    'utf8',
  )
  assert.equal(/open-name:\s*regex: '([^']+)'/.exec(rule)?.[1], openFigureName.source)
})

await test('a bound on a property that may be null is refused: it goes on a named type', async () => {
  await assertDiagnostics('nullable-bounds.tsp')
})

await test('a surface can publish a subset of System events without borrowing another action’s policy', async () => {
  const program = await assertDiagnostics('system-events.tsp')
  const policy = extension(program, 'Fixture.Delivery', 'x-system-event')
  assert.ok(policy && typeof policy === 'object' && 'channelUses' in policy)
  assert.partialDeepStrictEqual(policy.channelUses, [
    { channel: 'email', uses: { start: false } },
    { channel: 'sms', uses: { start: true } },
  ])
})

await test('a paged query declares a numbered list or a matching continuation token pair', async () => {
  await assertDiagnostics('pagination.tsp')
})

await test('the frontend can declare a POST read without adopting the MCP scope rules', async () => {
  const program = await assertDiagnostics('frontend-reads.tsp')
  assert.equal(extension(program, 'Fixture.preview', 'x-effect'), 'read')
  assert.equal(extension(program, 'Fixture.send', 'x-effect'), undefined)
})
