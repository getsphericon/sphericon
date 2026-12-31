// The contract decorators (docs/agents/codegen.md, "Contract decorators"). Declarations live
// in `main.tsp` and the types of each owning surface. Each one checks its arguments at `tsp compile` (and in the editor),
// then writes the `x-*` extension the Go readers of the OpenAPI documents read (tools/scopegen,
// internal/mcpserver), exactly as a raw `@extension` wrote it. `$onValidate` checks what spans
// the contract: what each operation of a surface must declare, that no raw `@extension` writes
// one of these keys past its decorator, and that no description names the code behind it.
import {
  $doc,
  createTypeSpecLibrary,
  getDoc,
  getDocData,
  getExamples,
  getEffectiveModelType,
  getErrorsDocData,
  getLocationContext,
  getMaxItems,
  getMaxLength,
  getMaxValue,
  getMaxValueExclusive,
  getMinItems,
  getMinLength,
  getMinValue,
  getMinValueExclusive,
  getOpExamples,
  getPagingOperation,
  getPattern,
  getReturnsDocData,
  getSourceLocation,
  getSummary,
  isArrayModelType,
  isDeprecated,
  isList,
  isNullType,
  isNumericType,
  navigateProgram,
  paramMessage,
  serializeValueAsJson,
} from '@typespec/compiler'
import type {
  DecoratorApplication,
  DecoratorContext,
  Enum,
  EnumMember,
  EnumValue,
  Model,
  ModelProperty,
  Namespace,
  Operation,
  Program,
  Type,
  Value,
} from '@typespec/compiler'
import { $ } from '@typespec/compiler/typekit'
import { getAllHttpServices, getAuthenticationForOperation } from '@typespec/http'
import type { HttpOperation, HttpService } from '@typespec/http'
import { $extension, getExtensions, setExtension } from '@typespec/openapi'

export const $lib = createTypeSpecLibrary({
  name: 'sphericon',
  diagnostics: {
    'system-event-action': {
      severity: 'error',
      messages: { default: 'The System event policy must belong to the declared action' },
    },
    'empty-system-event-selection': {
      severity: 'error',
      messages: {
        default: paramMessage`No System event declaration permits the use "${'use'}"`,
      },
    },
    'revenue-per-recipient': {
      severity: 'error',
      messages: {
        default: paramMessage`The per-recipient figure ${'name'} must be a RevenuePerRecipient, optionally with null (ADR 0191)`,
      },
    },
    'open-figure': {
      severity: 'error',
      messages: {
        default: paramMessage`The open figure ${'name'} must use OpenCount or OpenRate, optionally with null`,
      },
    },
    'raw-extension': {
      severity: 'error',
      messages: {
        default: paramMessage`\`${'key'}\` is written by @${'decorator'}: declare it with the decorator, not a raw @extension`,
      },
    },
    'raw-additional-properties': {
      severity: 'error',
      messages: {
        default:
          'A raw @extension("additionalProperties") decides on its own whether a model takes unknown properties: a surface closes its request bodies with @closedRequestBodies, a map whose keys are data is declared @openMap, and every other model stays open (ADR 0148)',
      },
    },
    'sunset-not-deprecated': {
      severity: 'error',
      messages: {
        default:
          '@sunset dates an operation that is not deprecated: mark it `#deprecated` too, or drop @sunset',
      },
    },
    'deprecated-without-sunset': {
      severity: 'error',
      messages: {
        default:
          'A deprecated operation names the day it was deprecated and the day it goes with @sunset (ADR 0222)',
      },
    },
    'sunset-date': {
      severity: 'error',
      messages: {
        default: paramMessage`@sunset's ${'name'} "${'value'}" is not a day written YYYY-MM-DD`,
      },
    },
    'sunset-order': {
      severity: 'error',
      messages: {
        default: "@sunset's sunset must come after the day the operation was deprecated",
      },
    },
    'declared-twice': {
      severity: 'error',
      messages: {
        default: paramMessage`@${'decorator'} is declared twice on the same target: declare it once`,
      },
    },
    'mcp-empty': {
      severity: 'error',
      messages: { default: '@mcp declares nothing: give it `hidden` or `name`' },
    },
    'mcp-false': {
      severity: 'error',
      messages: {
        default: '@mcp declares `hidden: false`: leave the key out instead',
      },
    },
    'mcp-hidden-tool': {
      severity: 'error',
      messages: {
        default: '@mcp hides the operation and gives it `name`: a hidden operation is no tool',
      },
    },
    'mcp-name': {
      severity: 'error',
      messages: {
        default: paramMessage`@mcp name \`${'name'}\` is not snake_case (lower-case letters, digits and \`_\`)`,
      },
    },
    'granted-outside-grantable': {
      severity: 'error',
      messages: {
        default: '@grantedWith is only for a member of a @grantable enum',
      },
    },
    'status-outside-catalog': {
      severity: 'error',
      messages: {
        default: '@status is only for a member of a @problemStatuses enum',
      },
    },
    'frontend-read': {
      severity: 'error',
      messages: { default: 'Only a POST may declare a frontend read' },
    },
    pagination: {
      severity: 'error',
      messages: {
        default:
          'Mark a paged operation @list and use either @pageIndex page with @pageSize pageSize or @pageSize limit with @continuationToken on both cursor and nextCursor',
      },
    },
    'effect-send-scope': {
      severity: 'error',
      messages: {
        default: 'An operation must declare the send effect exactly when it requires a SendScope',
      },
    },
    'effect-get': {
      severity: 'error',
      messages: { default: 'A GET operation may only declare @effect(Effect.read)' },
    },
    'effect-missing': {
      severity: 'error',
      messages: { default: 'A non-GET operation must declare its @effect' },
    },
    'scopes-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation declares no scopes: give it @requiresScopes (or @requiresServiceScopes), `#[]` for none',
      },
    },
    'permissions-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation addresses a Workspace and declares no Permissions: give it @requiresPermissions, `#[]` for any member, or @ofDeletedWorkspace when it names a Workspace in its deletion window',
      },
    },
    'organization-role-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation of an Organization declares no role: give it @requiresOrganizationRole (ADR 0411)',
      },
    },
    'outside-organization': {
      severity: 'error',
      messages: {
        default:
          '@requiresOrganizationRole is only for an operation of an Organization, and this one has no `organizationId` in its path',
      },
    },
    'permissions-and-deleted-workspace': {
      severity: 'error',
      messages: {
        default:
          '@ofDeletedWorkspace names a Workspace with no Membership to hold Permissions: drop @requiresPermissions and @allowedWhileWithheld',
      },
    },
    'staff-permissions-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation of a signed-in Staff member declares no Staff permissions: give it @requiresStaffPermissions, `#[]` for any signed-in Staff member (ADR 0230)',
      },
    },
    'staff-permissions-on-public': {
      severity: 'error',
      messages: {
        default:
          'The operation takes no sign-in (@useAuth(NoAuth)) and declares Staff permissions: there is no Staff member to hold them',
      },
    },
    'site-error-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation must declare SiteErrorResponse as its only error response (ADR 0332)',
      },
    },
    'problem-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation does not answer its errors with the Problem as its default response: return its success type `| Problem` (ADR 0103)',
      },
    },
    'rate-limit-headers-missing': {
      severity: 'error',
      messages: {
        default:
          'A success response of the operation does not declare both the `RateLimit` and `RateLimit-Policy` headers: spread ApiResponseHeaders (or RateLimitHeaders) into it, or wrap its body in RateLimited (ADR 0222)',
      },
    },
    'operation-undescribed': {
      severity: 'error',
      messages: {
        default:
          'An operation of the surface carries no description: say what the call does, in a doc comment (ADR 0222)',
      },
    },
    'parameter-undescribed': {
      severity: 'error',
      messages: {
        default: paramMessage`The parameter ${'name'} carries no description: say what it takes, in a doc comment (ADR 0222)`,
      },
    },
    'body-unexemplified': {
      severity: 'error',
      messages: {
        default: paramMessage`The body model ${'name'} carries no example: put an @example on it, or an @opExample on the operation, with the values of a working call (ADR 0222)`,
      },
    },
    'implementation-in-description': {
      severity: 'error',
      messages: {
        default: paramMessage`The description names the code behind the contract (\`${'word'}\`): say what happens to the value, in the words of the glossary, not which code does it`,
      },
    },
    'open-in-request-body': {
      severity: 'error',
      messages: {
        default:
          'A map in a request body takes any key: declare it @openMap if its keys are data, or give it properties (ADR 0148)',
      },
    },
    'anonymous-in-request-body': {
      severity: 'error',
      messages: {
        default:
          'An anonymous model in a request body cannot be closed: declare it as a named model (ADR 0148)',
      },
    },
    'extends-in-request-body': {
      severity: 'error',
      messages: {
        default:
          'A model of a request body extends or is extended, which a closed object cannot express: spread the base model instead (ADR 0148)',
      },
    },
    'closed-in-response': {
      severity: 'error',
      messages: {
        default:
          'A model of a request body is also in a response, where it must stay open: give the request a model of its own, such as an `Input` instance of a shared template (ADR 0148)',
      },
    },
    'bound-on-nullable': {
      severity: 'error',
      messages: {
        default: paramMessage`The property ${'name'} may be null and carries a bound, which the generated server drops: declare the bound on a named scalar or model and type the property \`Bounded | null\` (ADR 0222)`,
      },
    },
    'optional-null-in-response': {
      severity: 'error',
      messages: {
        default:
          'A property of a response is optional and nullable, two ways to say it has no value: a response carries every property it has, so declare it `name: T | null` (ADR 0197)',
      },
    },
    'organization-scopes-missing': {
      severity: 'error',
      messages: {
        default:
          'The operation of an Organization declares no Organization token scopes: give it @requiresOrganizationScopes (ADR 0412), never @requiresScopes',
      },
    },
    'outside-organization-scopes': {
      severity: 'error',
      messages: {
        default:
          '@requiresOrganizationScopes is only for an operation of an Organization, and this one has no `organizationId` in its path',
      },
    },
    'outside-workspace': {
      severity: 'error',
      messages: {
        default: paramMessage`@${'decorator'} is only for an operation of a Workspace: \`workspaceId\` in its path and no \`organizationId\``,
      },
    },
  },
})

/** The extensions the decorators write, by decorator. */
const extensions = {
  effect: 'x-effect',
  mcp: 'x-mcp',
  requiresPermissions: 'x-required-permissions',
  requiresOrganizationRole: 'x-required-organization-role',
  requiresStaffPermissions: 'x-required-permissions',
  requiresScopes: 'x-required-scopes',
  requiresOrganizationScopes: 'x-required-organization-scopes',
  requiresServiceScopes: 'x-required-scopes',
  untrusted: 'x-untrusted',
  contactAddress: 'x-contact-address',
  allowedWhileWithheld: 'x-allowed-while-withheld',
  ofDeletedWorkspace: 'x-of-deleted-workspace',
  grantable: 'x-grant-permissions',
  rateLimited: 'x-rate-limit',
  sunset: 'x-sunset',
  problemStatuses: 'x-statuses',
  systemEvent: 'x-system-event',
} as const

type DecoratorName = keyof typeof extensions

/**
 * Whether a model takes a property it does not declare: decided by `@closedRequestBodies` and
 * `@openMap` (ADR 0148), never by a raw `@extension`.
 */
const additionalProperties = 'additionalProperties'

/** The decorator that writes each extension, for the message on a raw `@extension`. */
const decoratorOf = new Map<string, string>(
  Object.entries(extensions).map(([decorator, key]) => [
    key,
    key === extensions.requiresScopes ? 'requiresScopes or @requiresServiceScopes' : decorator,
  ]),
)

/** The path parameter that addresses a Workspace on /ui. */
const workspaceParam = 'workspaceId'

/** The path parameter that addresses an Organization on /ui. */
const organizationParam = 'organizationId'

const snakeCase = /^[a-z][a-z0-9_]*$/

/** A declaration that can carry a decorator. */
type Decorated = Type & { decorators?: DecoratorApplication[] }

function report(program: Program, diagnostic: Parameters<typeof $lib.createDiagnostic>[0]) {
  program.reportDiagnostic($lib.createDiagnostic(diagnostic))
}

/**
 * A decorator argument as the extension's JSON, as `@extension` writes it: a TypeSpec value (an
 * enum member) becomes its JSON, an object or array is converted member by member, and an absent
 * key is left out.
 */
function toJson(program: Program, value: unknown): unknown {
  if (typeof value !== 'object' || value === null) {
    return value
  }
  if (Array.isArray(value)) {
    return value.map((item) => toJson(program, item))
  }
  if (isTypeSpecValue(value)) {
    return serializeValueAsJson(program, value, value.type)
  }
  return Object.fromEntries(
    Object.entries(value)
      .filter(([, item]) => item !== undefined)
      .map(([key, item]) => [key, toJson(program, item)]),
  )
}

/** Whether a decorator argument is a TypeSpec value left as is by marshalling (an enum member). */
function isTypeSpecValue(value: object): value is Value {
  return 'entityKind' in value && value.entityKind === 'Value'
}

/** An extension a decorator writes: which decorator, and the value it writes. */
interface Declaration {
  decorator: DecoratorName
  value: unknown
}

/** Writes the decorator's extension on the target, unless the target already carries it. */
function declare(context: DecoratorContext, target: Type, { decorator, value }: Declaration) {
  const key = extensions[decorator]
  if (getExtensions(context.program, target).has(key)) {
    report(context.program, {
      code: 'declared-twice',
      format: { decorator },
      target: context.decoratorTarget,
    })
    return
  }
  setExtension(context.program, target, key, value)
}

/** The keys of `@mcp`; the marshalled object carries an absent key as undefined. */
interface McpTool {
  hidden?: boolean | undefined
  name?: string | undefined
}

/** `@mcp`: how an /api operation is projected as an MCP tool (ADR 0016). */
function $mcp(context: DecoratorContext, target: Operation, tool: McpTool) {
  const { program } = context
  const at = context.getArgumentTarget(0) ?? target
  // The extension leaves an absent key out.
  const value: { hidden?: boolean; name?: string } = {}
  if (tool.hidden !== undefined) {
    value.hidden = tool.hidden
  }
  if (tool.name !== undefined) {
    value.name = tool.name
  }

  if (Object.keys(value).length === 0) {
    report(program, { code: 'mcp-empty', target: at })
    return
  }
  if (value.hidden === false) {
    report(program, { code: 'mcp-false', target: at })
    return
  }
  if (value.hidden && value.name !== undefined) {
    report(program, { code: 'mcp-hidden-tool', target: at })
    return
  }
  if (value.name !== undefined && !snakeCase.test(value.name)) {
    report(program, { code: 'mcp-name', format: { name: value.name }, target: at })
    return
  }
  declare(context, target, { decorator: 'mcp', value })
}

/** A decorator that writes the list of enum members it is given (Permissions or scopes). */
function listOf(decorator: DecoratorName) {
  return (context: DecoratorContext, target: Operation, members: unknown[]) => {
    declare(context, target, { decorator, value: toJson(context.program, members) })
  }
}

/** A decorator that takes no argument and writes `true`. */
function flag(decorator: DecoratorName) {
  return (context: DecoratorContext, target: Type) => {
    declare(context, target, { decorator, value: true })
  }
}

/**
 * `@rateLimited`: the server limits the operation per client address under the policy: `login`, one
 * budget every step of a login shares, `forgot_password`, the reset requests', `signup`, Sign-up's own hourly budget, or `human`, a budget
 * of its own for each public form a person submits.
 */
function $rateLimited(
  context: DecoratorContext,
  target: Operation,
  policy: 'login' | 'forgot_password' | 'signup' | 'human',
) {
  declare(context, target, { decorator: 'rateLimited', value: policy })
}

/** The keys of `@sunset`: two days, each written YYYY-MM-DD. */
interface Sunset {
  deprecated: string
  sunset: string
}

const day = /^\d{4}-\d{2}-\d{2}$/

/**
 * Whether the text is a day of the calendar written YYYY-MM-DD: a day that does not exist is not
 * read at all (month 13) or read as another one (February 30), which writes another text back.
 */
function isDay(text: string) {
  if (!day.test(text)) {
    return false
  }
  const at = new Date(`${text}T00:00:00Z`)
  return !Number.isNaN(at.getTime()) && at.toISOString().slice(0, 10) === text
}

/**
 * `@sunset`: the day a deprecated operation was deprecated and the day it goes (ADR 0222), which
 * the server answers as its `Deprecation` (RFC 9745) and `Sunset` (RFC 8594) headers. Only an
 * operation marked `#deprecated` carries it, and every one does (`checkSunsets`).
 */
function $sunset(context: DecoratorContext, target: Operation, dates: Sunset) {
  const at = context.getArgumentTarget(0) ?? target
  for (const name of ['deprecated', 'sunset'] as const) {
    if (!isDay(dates[name])) {
      report(context.program, {
        code: 'sunset-date',
        format: { name, value: dates[name] },
        target: at,
      })
      return
    }
  }
  if (dates.sunset <= dates.deprecated) {
    report(context.program, { code: 'sunset-order', target: at })
    return
  }
  declare(context, target, {
    decorator: 'sunset',
    value: { deprecated: dates.deprecated, sunset: dates.sunset },
  })
}

/** Refuses a @sunset on an operation that is not deprecated, and a deprecated one without it. */
function checkSunsets(program: Program) {
  navigateProgram(program, {
    operation: (op) => {
      const dated = getExtensions(program, op).has(extensions.sunset)
      const deprecated = isDeprecated(program, op)
      if (dated && !deprecated) {
        report(program, { code: 'sunset-not-deprecated', target: op })
      }
      if (deprecated && !dated && !hasSunsetDecorator(op)) {
        report(program, { code: 'deprecated-without-sunset', target: op })
      }
    },
  })
}

/** Whether @sunset is applied to the operation, even one whose dates it refused. */
function hasSunsetDecorator(op: Operation) {
  return op.decorators.some((application) => application.decorator === $sunset)
}

/** The @grantable enums, and the Permission of each member that carries @grantedWith. */
const grantableKey = Symbol('sphericon.grantable')
const grantedWithKey = Symbol('sphericon.grantedWith')

/**
 * `@grantable`: a scope enum a User grants to an Agent connection (ADR 0061). Its `x-grant-permissions`
 * lists every member in order, with its Permission where it carries @grantedWith. The checker
 * finishes an enum's members, their decorators included, before the enum's own decorators, so
 * every @grantedWith has run here; writing it here rather than in `$onValidate` also covers the
 * copy that versioning makes of the enum when /api is emitted.
 */
function $grantable(context: DecoratorContext, target: Enum) {
  const { program } = context
  program.stateSet(grantableKey).add(target)
  const granted = program.stateMap(grantedWithKey)
  const rows = [...target.members.values()].map((member) => {
    const scope = toJson(program, member.value ?? member.name)
    const permission = granted.get(member)
    return permission === undefined ? { scope } : { scope, permission }
  })
  declare(context, target, { decorator: 'grantable', value: rows })
}

/** `@grantedWith`: the Permission a User must hold to grant this scope. */
function $grantedWith(context: DecoratorContext, target: EnumMember, permission: EnumValue) {
  const granted = context.program.stateMap(grantedWithKey)
  if (granted.has(target)) {
    report(context.program, {
      code: 'declared-twice',
      format: { decorator: 'grantedWith' },
      target: context.decoratorTarget,
    })
    return
  }
  granted.set(target, toJson(context.program, permission))
}

/** Refuses a @grantedWith outside a @grantable enum. */
function checkGrantedWith(program: Program) {
  const grantable = program.stateSet(grantableKey)
  for (const [member] of program.stateMap(grantedWithKey)) {
    // An enum that spreads a @grantable one (ApiTokenScope) copies its members and their marks.
    if (member.kind !== 'EnumMember' || grantable.has(member.enum) || isSpreadCopy(member)) {
      continue
    }
    report(program, { code: 'granted-outside-grantable', target: member })
  }
}

/**
 * Whether the member is a copy an enum spread from another (`...GrantableScope`): its node is
 * the original member's, declared in another enum.
 */
function isSpreadCopy(member: EnumMember) {
  return member.node?.parent !== member.enum.node
}

/** The @problemStatuses enums, the status of each member that carries @status, and the generic ones. */
const problemStatusesKey = Symbol('sphericon.problemStatuses')
const statusKey = Symbol('sphericon.status')
const genericKey = Symbol('sphericon.generic')

/**
 * `@problemStatuses`: the problem code enum. Its `x-statuses` lists each member that carries
 * `@status`, in order, with its status and `generic: true` where it is also marked `@generic`.
 * Written here, as `@grantable` does, so the copy versioning makes of the enum carries it too.
 */
function $problemStatuses(context: DecoratorContext, target: Enum) {
  const { program } = context
  program.stateSet(problemStatusesKey).add(target)
  const statuses = program.stateMap(statusKey)
  const generic = program.stateSet(genericKey)
  const rows = [...target.members.values()].flatMap((member) => {
    const status: number | undefined = statuses.get(member)
    if (status === undefined) {
      return []
    }
    const code = toJson(program, member.value ?? member.name)
    return [generic.has(member) ? { code, status, generic: true } : { code, status }]
  })
  declare(context, target, { decorator: 'problemStatuses', value: rows })
}

/** `@status`: the HTTP status a problem code answers with. */
function $status(context: DecoratorContext, target: EnumMember, status: number) {
  const statuses = context.program.stateMap(statusKey)
  if (statuses.has(target)) {
    report(context.program, {
      code: 'declared-twice',
      format: { decorator: 'status' },
      target: context.decoratorTarget,
    })
    return
  }
  statuses.set(target, status)
}

/** `@generic`: the code a problem answers its status with when a refusal names none. */
function $generic(context: DecoratorContext, target: EnumMember) {
  context.program.stateSet(genericKey).add(target)
}

/** Refuses a @status outside a @problemStatuses enum. */
function checkStatus(program: Program) {
  const catalogs = program.stateSet(problemStatusesKey)
  for (const [member] of program.stateMap(statusKey)) {
    if (member.kind !== 'EnumMember' || catalogs.has(member.enum) || isSpreadCopy(member)) {
      continue
    }
    report(program, { code: 'status-outside-catalog', target: member })
  }
}

/** A rule of `@everyOperationDeclares`: what every operation of a surface declares. */
type Rule =
  | 'frontendReads'
  | 'pagination'
  | 'effect'
  | 'scopes'
  | 'workspacePermissions'
  | 'organizationRole'
  | 'organizationScopes'
  | 'staffPermissions'
  | 'problem'
  | 'siteError'
  | 'described'
  | 'exemplified'
  | 'rateLimitHeaders'

/** The rules of each surface, by surface namespace. */
const rulesKey = Symbol('sphericon.everyOperationDeclares')

/**
 * `@everyOperationDeclares`: what each operation of the surface declares. `scopes`: its scopes
 * (/api, /service). `workspacePermissions` (/ui): an operation of a Workspace declares its
 * Permissions, and only it declares Permissions or `@allowedWhileWithheld`. `organizationRole` (/ui, ADR 0411): an operation of an
 * Organization declares its role, and only it. `organizationScopes` (/api, ADR 0412): an operation of
 * an Organization declares its Organization token scopes, and only it. `staffPermissions`
 * (/ui-staff, ADR 0230): an operation that takes a sign-in declares its Staff permissions. `problem`: it answers
 * its errors with the Problem as its `default` response (ADR 0103).
 */
function $everyOperationDeclares(context: DecoratorContext, target: Namespace, ...rules: Rule[]) {
  const surfaces = context.program.stateMap(rulesKey)
  const declared: Set<Rule> = surfaces.get(target) ?? new Set()
  surfaces.set(target, declared.union(new Set(rules)))
}

/** The surfaces whose request bodies are closed, and the maps declared open. */
const closedSurfacesKey = Symbol('sphericon.closedRequestBodies')
const openMapsKey = Symbol('sphericon.openMap')

/** `@closedRequestBodies`: every model of the surface's request bodies is closed (ADR 0148). */
function $closedRequestBodies(context: DecoratorContext, target: Namespace) {
  context.program.stateSet(closedSurfacesKey).add(target)
}

/** `@openMap`: a map whose keys are data, which a request body may carry any key in (ADR 0148). */
function $openMap(context: DecoratorContext, target: Model) {
  context.program.stateSet(openMapsKey).add(target)
}

/**
 * `@takesTheRead(Read)`: a /ui update takes the resource as read (ADR 0206). Every member of
 * `Read` the update does not declare is added to it, optional and of any value, so a body that is
 * the read with its edits is taken and those members are ignored. A member the read lacks is still
 * refused, as the surface closes its bodies (ADR 0148). The members are added the way TypeSpec's
 * own `@withOptionalProperties` changes the model it decorates, and their type is `unknown`: what
 * they hold is never read, and a response model they would name stays out of the closed body.
 */
function $takesTheRead(context: DecoratorContext, target: Model, read: Model) {
  const typekit = $(context.program)
  for (const member of read.properties.values()) {
    if (target.properties.has(member.name)) {
      continue
    }
    const ignored = typekit.modelProperty.create({
      name: member.name,
      type: typekit.intrinsic.any,
      optional: true,
    })
    ignored.model = target
    $doc(context, ignored, `The resource's \`${member.name}\` as read: taken and ignored`)
    target.properties.set(member.name, ignored)
  }
}

/**
 * Closes a model: its schema refuses a property it does not declare (`additionalProperties:
 * false`). Not declared in TypeSpec: `$onValidate` applies it to every model of a closed surface's
 * request bodies.
 */
function $closed(context: DecoratorContext, target: Model) {
  writeClosed(context.program, target)
}

/** Writes the closing on the model, for `$closed` and for `closeModel`. */
function writeClosed(program: Program, model: Model) {
  setExtension(program, model, additionalProperties, false)
}

const derivedErrorsKey = Symbol('sphericon.derivedErrors')

/**
 * `@derivedErrors`: the surface declares the errors a client handles apart from what each operation
 * already declares (ADR 0344): `429` (`Sphericon.TooManyRequests`) on every operation that declares
 * the rate-limit headers, `412` (`PreconditionFailed`) and `428` (`PreconditionRequired`) on every
 * operation that takes `If-Match`. `$onValidate` adds them to the operation's return type, so none
 * is written by hand.
 */
function $derivedErrors(context: DecoratorContext, target: Namespace) {
  context.program.stateSet(derivedErrorsKey).add(target)
}

/** Whether a success response declares the `RateLimit` header, which is what makes an operation limited. */
function declaresRateLimit(httpOperation: HttpOperation): boolean {
  return httpOperation.responses.some(
    (response) =>
      isSuccess(response.statusCodes) &&
      response.responses.some((content) => 'RateLimit' in (content.headers ?? {})),
  )
}

/** Whether the operation takes an `If-Match` header. */
function takesIfMatch(httpOperation: HttpOperation): boolean {
  return httpOperation.parameters.properties.some(
    (p) => p.kind === 'header' && p.options.name.toLowerCase() === 'if-match',
  )
}

/**
 * Adds the derived errors to the return type of each operation of a `@derivedErrors` surface. The
 * return type, not the resolved responses, is changed: the copy versioning makes of the operation
 * when /api is emitted carries it. An operation of a template is changed once per instance.
 */
function deriveErrors(program: Program, services: HttpService[]) {
  const surfaces = program.stateSet(derivedErrorsKey)
  const model = (name: string) => {
    const [type] = program.resolveTypeReference(`Sphericon.${name}`)
    return type?.kind === 'Model' ? type : undefined
  }
  const errors = {
    rateLimited: model('TooManyRequests'),
    revisionChanged: model('PreconditionFailed'),
    preconditionRequired: model('PreconditionRequired'),
  }
  for (const service of services) {
    if (!surfaces.has(service.namespace)) {
      continue
    }
    for (const httpOperation of service.operations) {
      const added = [
        ...(declaresRateLimit(httpOperation) ? [errors.rateLimited] : []),
        ...(takesIfMatch(httpOperation)
          ? [errors.revisionChanged, errors.preconditionRequired]
          : []),
      ].filter((type) => type !== undefined)
      if (added.length === 0) {
        continue
      }
      const { operation } = httpOperation
      const returned = operation.returnType
      operation.returnType = $(program).union.create([
        ...(returned.kind === 'Union' && returned.name === undefined
          ? [...returned.variants.values()].map((variant) => variant.type)
          : [returned]),
        ...added,
      ])
    }
  }
}

export const $decorators = {
  Sphericon: {
    derivedErrors: $derivedErrors,
    effect: (context: DecoratorContext, target: Operation, value: Value) =>
      declare(context, target, { decorator: 'effect', value: toJson(context.program, value) }),
    mcp: $mcp,
    // The Permissions an operation needs (ADR 0061).
    requiresPermissions: listOf('requiresPermissions'),
    // The Organization role an operation needs (ADR 0411).
    requiresOrganizationRole: (context: DecoratorContext, target: Operation, value: Value) =>
      declare(context, target, {
        decorator: 'requiresOrganizationRole',
        value: toJson(context.program, value),
      }),
    // The Staff permissions a /ui-staff operation needs (ADR 0230).
    requiresStaffPermissions: listOf('requiresStaffPermissions'),
    // The API token scopes an /api operation needs (ADR 0061).
    requiresScopes: listOf('requiresScopes'),
    // The Organization token scopes an /api operation of an Organization needs (ADR 0412).
    requiresOrganizationScopes: listOf('requiresOrganizationScopes'),
    // The scopes a /service operation needs (ADR 0026).
    requiresServiceScopes: listOf('requiresServiceScopes'),
    // The property carries text a caller wrote (ADR 0016).
    untrusted: flag('untrusted'),
    contactAddress: flag('contactAddress'),
    // A User withheld by the Two-factor requirement may call it (ADR 0020).
    allowedWhileWithheld: flag('allowedWhileWithheld'),
    // The operation names a Workspace in its deletion window, which has no Membership (ADR 0330).
    ofDeletedWorkspace: flag('ofDeletedWorkspace'),
    rateLimited: $rateLimited,
    sunset: $sunset,
    grantable: $grantable,
    grantedWith: $grantedWith,
    problemStatuses: $problemStatuses,
    systemEvent: $systemEvent,
    systemEventSelection: $systemEventSelection,
    status: $status,
    generic: $generic,
    everyOperationDeclares: $everyOperationDeclares,
    closedRequestBodies: $closedRequestBodies,
    openMap: $openMap,
    takesTheRead: $takesTheRead,
  },
}

/**
 * Calls `visit` on every declaration of the program that can carry a decorator, a template's
 * declaration included.
 */
function visitDeclarations(program: Program, visit: (type: Decorated) => void) {
  navigateProgram(
    program,
    {
      namespace: visit,
      model: visit,
      modelProperty: visit,
      operation: visit,
      interface: visit,
      enum: visit,
      enumMember: visit,
      union: visit,
      unionVariant: visit,
      scalar: visit,
    },
    { includeTemplateDeclaration: true },
  )
}

/**
 * Refuses a raw `@extension` that writes one of the decorators' keys or `additionalProperties`,
 * wherever it stands (a template's operation reports once, at the template).
 */
function checkRawExtensions(program: Program) {
  const seen = new Set<unknown>()
  const visit = (type: Decorated) => {
    for (const application of type.decorators ?? []) {
      if (application.decorator !== $extension) {
        continue
      }
      const key = application.args[0]?.jsValue
      if (typeof key !== 'string') {
        continue
      }
      const decorator = decoratorOf.get(key)
      if ((decorator === undefined && key !== additionalProperties) || seen.has(application.node)) {
        continue
      }
      seen.add(application.node)
      const target = application.node ?? type
      if (decorator === undefined) {
        report(program, { code: 'raw-additional-properties', target })
      } else {
        report(program, { code: 'raw-extension', format: { key, decorator }, target })
      }
    }
  }
  visitDeclarations(program, visit)
}

/**
 * The descriptions of a type, by what they describe: the type (a doc comment or `@doc`), its
 * summary, and an operation's return and errors (`@returns` or `@returnsDoc`, `@errors` or
 * `@errorsDoc`). Each reads the text the OpenAPI document carries, however it was written.
 */
const descriptions: Record<string, (program: Program, type: Type) => string | undefined> = {
  doc: (program, type) => getDocData(program, type)?.value,
  summary: (program, type) => getSummary(program, type),
  returns: (program, type) =>
    type.kind === 'Operation' ? getReturnsDocData(program, type)?.value : undefined,
  errors: (program, type) =>
    type.kind === 'Operation' ? getErrorsDocData(program, type)?.value : undefined,
}

/**
 * What names the code behind the contract rather than says what happens: a module, a package or a
 * use case; a Go identifier qualified by its package (`throttle.NormalizeEmail`, while
 * `window.Sphericon.track()` is a path of a script); a Go source path or file.
 */
const implementationWords = [
  /\b(?:modules?|packages?|use[ -]cases?)\b/i,
  /\b[a-z][a-z0-9]*\.[A-Z][A-Za-z0-9]*(?![\w.])/,
  /\b(?:internal|ee|cmd)\/[a-z]\w*/,
  /\b\w+\.go\b/,
]

/** The first words of a text that name the code behind the contract, or undefined. */
function implementationWord(text: string): string | undefined {
  for (const word of implementationWords) {
    const match = word.exec(text)
    if (match !== null) {
      return match[0]
    }
  }
  return undefined
}

/**
 * What a type was copied from: the operation or model it `is`, the property it spreads or a
 * template declares.
 */
function copiedFrom(type: Type): Type | undefined {
  if (type.kind === 'Operation') {
    return type.sourceOperation
  }
  if (type.kind === 'Model') {
    return type.sourceModel
  }
  if (type.kind === 'ModelProperty') {
    return type.sourceProperty
  }
  return undefined
}

/**
 * The type a description was written on. An operation or a model declared with `is`, and a
 * property spread or copied from a template, carry the description of their source: it is
 * reported once, at the source.
 */
function writtenOn(type: Type, read: (type: Type) => string | undefined): Type {
  const text = read(type)
  let at = type
  for (;;) {
    const source = copiedFrom(at)
    if (source === undefined || read(source) !== text) {
      return at
    }
    at = source
  }
}

/**
 * Refuses a description that names the code behind the contract: it goes stale when the code
 * moves, and a client cannot act on it. A description says what happens to the value, in the
 * glossary's words. Each is reported once, where it is written; a library's are not read.
 */
function checkDescriptions(program: Program) {
  const seen = new Map<string, Set<unknown>>()
  const kinds = Object.entries(descriptions)
  visitDeclarations(program, (type) => {
    for (const [kind, describe] of kinds) {
      const read = (t: Type) => describe(program, t)
      const text = read(type)
      const word = text === undefined ? undefined : implementationWord(text)
      if (word === undefined) {
        continue
      }
      const at = writtenOn(type, read)
      const key = ('node' in at ? at.node : undefined) ?? at
      const reported = seen.get(kind) ?? new Set()
      seen.set(kind, reported)
      const inLibrary = getLocationContext(program, at).type !== 'project'
      if (reported.has(key) || inLibrary) {
        continue
      }
      reported.add(key)
      report(program, { code: 'implementation-in-description', format: { word }, target: at })
    }
  })
}

/** A diagnostic of a rule of `@everyOperationDeclares`, reported at the operation or at `at`. */
type Finding =
  | {
      code:
        | 'frontend-read'
        | 'pagination'
        | 'effect-send-scope'
        | 'effect-get'
        | 'effect-missing'
        | 'scopes-missing'
        | 'permissions-missing'
        | 'organization-role-missing'
        | 'outside-organization'
        | 'organization-scopes-missing'
        | 'outside-organization-scopes'
        | 'permissions-and-deleted-workspace'
        | 'staff-permissions-missing'
        | 'staff-permissions-on-public'
        | 'problem-missing'
        | 'site-error-missing'
        | 'rate-limit-headers-missing'
        | 'operation-undescribed'
    }
  | { code: 'outside-workspace'; format: { decorator: string } }
  | { code: 'parameter-undescribed'; format: { name: string }; at: Type }
  | { code: 'body-unexemplified'; format: { name: string }; at: Type }

/** The check of a rule: what the operation fails it with. */
type Check = (httpOperation: HttpOperation) => Finding[]

/** Whether a response's status is a success: a code or a range within 2xx. */
function isSuccess(status: number | { start: number; end: number } | '*') {
  if (status === '*') {
    return false
  }
  const [first, last] = typeof status === 'number' ? [status, status] : [status.start, status.end]
  return first >= 200 && last < 300
}

/** The check of each rule. */
function checksOf(program: Program): Record<Rule, Check> {
  const [siteError] = program.resolveTypeReference('Sphericon.SiteErrorResponse')
  const [problem] = program.resolveTypeReference('Sphericon.Problem')
  const [sendScope] = program.resolveTypeReference('Sphericon.SendScope')
  const sendScopes = new Set(
    sendScope?.kind === 'Enum' ? [...sendScope.members.values()].map((m) => m.value ?? m.name) : [],
  )
  return {
    frontendReads: ({ verb, operation }) =>
      verb !== 'post' && getExtensions(program, operation).has(extensions.effect)
        ? [{ code: 'frontend-read' }]
        : [],
    // TypeSpec checks @list's page items and marker types. ADR 0342 also requires a
    // complete pair of controls, and a paged query must not silently lose @list.
    pagination: ({ operation, parameters }) => {
      const query = new Map(
        parameters.parameters.filter((p) => p.type === 'query').map((p) => [p.name, p.param]),
      )
      const numbered = query.has('page') || query.has('pageSize')
      const cursor = query.has('cursor')
      if (!isList(program, operation)) {
        return numbered || cursor ? [{ code: 'pagination' }] : []
      }
      const [paging] = getPagingOperation(program, operation)
      if (!paging) {
        return [] // TypeSpec reports missing-paging-items.
      }
      const { input, output } = paging
      const matches = (name: string, marker?: { property: ModelProperty }) =>
        marker !== undefined && marker.property === query.get(name)
      const byNumber =
        !cursor &&
        matches('page', input.pageIndex) &&
        matches('pageSize', input.pageSize) &&
        !input.continuationToken &&
        !output.continuationToken
      const byCursor =
        !numbered &&
        !input.pageIndex &&
        matches('limit', input.pageSize) &&
        matches('cursor', input.continuationToken) &&
        output.continuationToken?.property.name === 'nextCursor'
      return !input.offset && (byNumber || byCursor) ? [] : [{ code: 'pagination' }]
    },
    effect: ({ verb, operation }) => {
      const declared = getExtensions(program, operation)
      const effect = declared.get(extensions.effect)
      if (verb !== 'get' && effect === undefined) {
        return [{ code: 'effect-missing' }]
      }
      if (verb === 'get' && effect !== undefined && effect !== 'read') {
        return [{ code: 'effect-get' }]
      }
      const scopes = declared.get(extensions.requiresScopes)
      const requiresSend = Array.isArray(scopes) && scopes.some((scope) => sendScopes.has(scope))
      if ((effect === 'send') !== requiresSend) {
        return [{ code: 'effect-send-scope' }]
      }
      return []
    },
    // Every operation declares its scopes, `#[]` for none.
    scopes: ({ operation }) =>
      getExtensions(program, operation).has(extensions.requiresScopes) ||
      getExtensions(program, operation).has(extensions.requiresOrganizationScopes)
        ? []
        : [{ code: 'scopes-missing' }],
    // An operation with `workspaceId` in its path declares its Permissions, and no other operation
    // declares Permissions or `@allowedWhileWithheld`.
    workspacePermissions: ({ operation, parameters }) => {
      const declared = getExtensions(program, operation)
      // An Organization's operation that names one of its Workspaces is the Organization's: its
      // caller needs no Membership there.
      const hasPathParam = (name: string) =>
        parameters.parameters.some((p) => p.type === 'path' && p.name === name)
      const ofWorkspace = hasPathParam(workspaceParam) && !hasPathParam(organizationParam)
      const ofDeleted = declared.has(extensions.ofDeletedWorkspace)
      if (ofWorkspace) {
        // A Workspace in its deletion window has no Membership, so the operation declares no
        // Permissions: the module checks the caller owned it (ADR 0330).
        if (ofDeleted) {
          return declared.has(extensions.requiresPermissions) ||
            declared.has(extensions.allowedWhileWithheld)
            ? [{ code: 'permissions-and-deleted-workspace' }]
            : []
        }
        return declared.has(extensions.requiresPermissions) ? [] : [{ code: 'permissions-missing' }]
      }
      return (['requiresPermissions', 'allowedWhileWithheld', 'ofDeletedWorkspace'] as const)
        .filter((decorator) => declared.has(extensions[decorator]))
        .map((decorator) => ({ code: 'outside-workspace', format: { decorator } }))
    },
    // An operation with `organizationId` in its path declares its Organization role, and no other
    // does.
    organizationRole: ({ operation, parameters }) => {
      const declared = getExtensions(program, operation).has(extensions.requiresOrganizationRole)
      const ofOrganization = parameters.parameters.some(
        (p) => p.type === 'path' && p.name === organizationParam,
      )
      if (ofOrganization) {
        return declared ? [] : [{ code: 'organization-role-missing' }]
      }
      return declared ? [{ code: 'outside-organization' }] : []
    },
    // An operation with `organizationId` in its path declares Organization token scopes in place
    // of a Workspace's, and no other declares them.
    organizationScopes: ({ operation, parameters }) => {
      const declared = getExtensions(program, operation)
      const ofOrganization = parameters.parameters.some(
        (p) => p.type === 'path' && p.name === organizationParam,
      )
      if (ofOrganization) {
        return declared.has(extensions.requiresOrganizationScopes) &&
          !declared.has(extensions.requiresScopes)
          ? []
          : [{ code: 'organization-scopes-missing' }]
      }
      return declared.has(extensions.requiresOrganizationScopes)
        ? [{ code: 'outside-organization-scopes' }]
        : []
    },
    // An operation that takes the Staff cookie declares its Staff permissions, `#[]` for any
    // signed-in Staff member; one that takes no sign-in declares none (ADR 0230).
    staffPermissions: ({ operation }) => {
      const declared = getExtensions(program, operation).has(extensions.requiresStaffPermissions)
      const options = getAuthenticationForOperation(program, operation)?.options ?? []
      const signedIn = options.some((option) =>
        option.schemes.some((scheme) => scheme.type !== 'noAuth'),
      )
      if (signedIn) {
        return declared ? [] : [{ code: 'staff-permissions-missing' }]
      }
      return declared ? [{ code: 'staff-permissions-on-public' }] : []
    },
    described: ({ operation, parameters }) => [
      ...(getDoc(program, operation) === undefined
        ? [{ code: 'operation-undescribed' as const }]
        : []),
      ...parameters.properties
        .filter(
          (p) =>
            (p.kind === 'path' || p.kind === 'query' || p.kind === 'header') &&
            getDoc(program, p.property) === undefined,
        )
        .map((p) => ({
          code: 'parameter-undescribed' as const,
          format: { name: p.property.name },
          at: p.property,
        })),
    ],
    // The request body and every resource a success answers has an example, on its model or, for
    // this operation, as an `@opExample`. A body that is no model (a file, a stream) has none.
    exemplified: ({ operation, parameters, responses }) => {
      const operationExamples = getOpExamples(program, operation).length > 0
      const bodies = [
        parameters.body,
        ...responses
          .filter((r) => isSuccess(r.statusCodes))
          .flatMap((r) => r.responses.map((content) => content.body)),
      ]
      return operationExamples
        ? []
        : bodies.flatMap((body) =>
            body?.bodyKind === 'single' &&
            body.type.kind === 'Model' &&
            !isArrayModelType(body.type) &&
            getExamples(program, body.type).length === 0
              ? [
                  {
                    code: 'body-unexemplified' as const,
                    format: { name: body.type.name === '' ? 'anonymous' : body.type.name },
                    at: body.type,
                  },
                ]
              : [],
          )
    },
    // Every success response declares both headers the rate-limit middleware writes. The
    // middleware stays their one writer: they are optional, so no handler sets them.
    rateLimitHeaders: ({ responses }) =>
      responses.some((response) =>
        isSuccess(response.statusCodes)
          ? response.responses.some(
              (content) =>
                !(
                  'RateLimit' in (content.headers ?? {}) &&
                  'RateLimit-Policy' in (content.headers ?? {})
                ),
            )
          : false,
      )
        ? [{ code: 'rate-limit-headers-missing' }]
        : [],
    siteError: ({ responses }) => {
      const failures = responses.filter(
        ({ statusCodes }) =>
          statusCodes === '*' ||
          (typeof statusCodes === 'number' ? statusCodes : statusCodes.end) >= 400,
      )
      return failures.length === 1 &&
        failures[0]?.statusCodes === '*' &&
        failures[0].type === siteError
        ? []
        : [{ code: 'site-error-missing' }]
    },
    // Every operation answers its errors with its surface's Problem, an `@error` model
    // with no status code, which the emitter writes as the `default` response (ADR 0103). A model
    // that is the Problem and declares more headers (`ApiProblem`) is the Problem.
    problem: ({ responses }) =>
      responses.some(
        (response) =>
          response.statusCodes === '*' &&
          (response.type === problem ||
            (response.type.kind === 'Model' && response.type.sourceModel === problem)),
      )
        ? []
        : [{ code: 'problem-missing' }],
  }
}

/**
 * Checks what every operation of a surface marked with `@everyOperationDeclares` declares. An
 * operation of a template reports once, at the template, however many surface operations it
 * becomes.
 */
function checkSurfaces(program: Program, services: HttpService[]) {
  const surfaces = program.stateMap(rulesKey)
  const checks = checksOf(program)
  const findings = services.flatMap((service) => {
    const rules: Set<Rule> = surfaces.get(service.namespace) ?? new Set()
    return service.operations.flatMap((httpOperation) =>
      [...rules].flatMap((rule) =>
        checks[rule](httpOperation).map((finding) => ({
          finding,
          operation: httpOperation.operation,
          at: 'at' in finding ? finding.at : httpOperation.operation,
        })),
      ),
    )
  })
  const seen = new Set<string>()
  for (const { finding, at } of findings) {
    const location = getSourceLocation(at)
    const key = `${JSON.stringify({ ...finding, at: undefined })}:${location.file.path}:${location.pos}`
    if (seen.has(key)) {
      continue
    }
    seen.add(key)
    const { at: _at, ...diagnostic } = finding as Finding & { at?: Type }
    report(program, { ...diagnostic, target: at })
  }
}

/**
 * A walk over the types reachable from the types it is called on: union variants, tuple values, the
 * named model an anonymous model of spread properties is emitted as, and the indexer value and
 * properties of each model `enter` admits. `at` is what the type was reached through, the target
 * of a report: the root's own, then the property.
 */
function walkTypes(program: Program, enter: (model: Model, at: Type) => boolean) {
  const seen = new Set<Type>()
  const walk = (type: Type, at: Type) => {
    if (seen.has(type)) {
      return
    }
    seen.add(type)
    if (type.kind === 'Union') {
      for (const variant of type.variants.values()) {
        walk(variant.type, at)
      }
    } else if (type.kind === 'Tuple') {
      for (const value of type.values) {
        walk(value, at)
      }
    } else if (type.kind === 'Model') {
      // A model of properties spread from one named model (`op create(...Input)`) is emitted as it.
      const effective = type.name === '' ? getEffectiveModelType(program, type) : type
      if (effective !== type) {
        walk(effective, at)
        return
      }
      if (!enter(type, at)) {
        return
      }
      if (type.indexer !== undefined) {
        walk(type.indexer.value, at)
      }
      for (const property of type.properties.values()) {
        walk(property.type, property)
      }
    }
  }
  return walk
}

/**
 * Closes every model reachable from a request body of a `@closedRequestBodies` surface, through
 * properties, arrays and unions (ADR 0148). A map declared `@openMap` stays open and is not entered;
 * any other map, an anonymous model and a model in an `extends` chain are refused, as none can be
 * closed. The closing runs as a decorator application appended to the model, so that the copy
 * versioning makes of every type when /api is emitted, which re-runs a type's decorators, is closed
 * too: an extension written here directly would reach only the original.
 */
function closeRequestBodies(program: Program, services: HttpService[]) {
  const surfaces = program.stateSet(closedSurfacesKey)
  const open = program.stateSet(openMapsKey)
  const walk = walkTypes(program, (model, at) => {
    if (isArrayModelType(model)) {
      return true
    }
    if (open.has(model)) {
      return false
    }
    if (model.indexer !== undefined) {
      report(program, { code: 'open-in-request-body', target: at })
    } else if (model.name === '') {
      report(program, { code: 'anonymous-in-request-body', target: at })
    } else if (model.baseModel !== undefined || model.derivedModels.length > 0) {
      report(program, { code: 'extends-in-request-body', target: model })
    } else {
      closeModel(program, model)
    }
    return true
  })
  const operations = services
    .filter((service) => surfaces.has(service.namespace))
    .flatMap((service) => service.operations)
  for (const httpOperation of operations) {
    const body = httpOperation.parameters.body
    if (body?.bodyKind === 'single') {
      walk(body.type, body.property ?? httpOperation.operation)
    }
  }
  refuseClosedInResponses(program, operations)
}

/**
 * Refuses a closed model a response also reaches: one schema serves both, and a response stays
 * open to its readers, so a client ignores a property a later release adds (ADR 0148).
 */
function refuseClosedInResponses(program: Program, operations: HttpOperation[]) {
  const walk = walkTypes(program, (model) => {
    if (isClosed(model)) {
      report(program, { code: 'closed-in-response', target: model })
    }
    return true
  })
  for (const httpOperation of operations) {
    for (const response of httpOperation.responses) {
      for (const content of response.responses) {
        if (content.body?.bodyKind === 'single') {
          walk(content.body.type, content.body.type)
        }
      }
    }
  }
}

/**
 * Refuses an optional nullable property anywhere a response reaches: a response carries every
 * property it has, `null` when it has no value, never an absent one (ADR 0197). A request keeps
 * both, absent to keep and `null` to clear (ADR 0119). A property of a template or of a model that
 * versioning copies reports once, where it is written.
 */
function refuseOptionalNullInResponses(program: Program, services: HttpService[]) {
  const seen = new Set<string>()
  const walk = walkTypes(program, (model) => {
    for (const property of model.properties.values()) {
      if (!property.optional || !isNullable(property.type)) {
        continue
      }
      const at = getSourceLocation(property)
      const key = `${at.file.path}:${at.pos}`
      if (!seen.has(key)) {
        seen.add(key)
        report(program, { code: 'optional-null-in-response', target: property })
      }
    }
    return true
  })
  for (const httpOperation of services.flatMap((service) => service.operations)) {
    for (const response of httpOperation.responses) {
      for (const content of response.responses) {
        if (content.body?.bodyKind === 'single') {
          walk(content.body.type, content.body.type)
        }
      }
    }
  }
}

/** The bounds a property can carry, which OpenAPI writes on the property's own schema. */
const bounds = [
  getMinLength,
  getMaxLength,
  getPattern,
  getMinValue,
  getMaxValue,
  getMinValueExclusive,
  getMaxValueExclusive,
  getMinItems,
  getMaxItems,
]

/**
 * Refuses a bound on a property that may be null. OpenAPI 3.2 writes such a property as an anyOf
 * of its type and null with the bound beside it, and ogen keeps only the anyOf's arm, so the server
 * would accept any value (ADR 0222). On a named scalar or model the bound sits inside the arm.
 */
function checkNullableBounds(program: Program) {
  visitDeclarations(program, (type) => {
    if (
      type.kind === 'ModelProperty' &&
      isNullable(type.type) &&
      bounds.some((bound) => bound(program, type) !== undefined)
    ) {
      report(program, { code: 'bound-on-nullable', target: type, format: { name: type.name } })
    }
  })
}

/** Whether the type is a union with a `null` variant. */
function isNullable(type: Type) {
  return (
    type.kind === 'Union' &&
    [...type.variants.values()].some(
      (variant) => variant.type.kind === 'Intrinsic' && variant.type.name === 'null',
    )
  )
}

/** Whether the closing has been applied to the model. */
function isClosed(model: Model) {
  return model.decorators.some((application) => application.decorator === $closed)
}

/** Closes the model and appends the closing to its decorators, which a copy of it re-runs. */
function closeModel(program: Program, model: Model) {
  if (isClosed(model)) {
    return
  }
  model.decorators.push({ decorator: $closed, args: [] })
  writeClosed(program, model)
}

/**
 * A property name holding the given lower-case camel-case words in order, among others:
 * `camelWords('per', 'recipient')` matches `revenuePerRecipient` and `perRecipient`, not
 * `hyperRecipient` or `perRecipients`.
 */
function camelWords(first: string, ...rest: string[]): RegExp {
  const following = rest.map((word) => capital(word)).join('')
  return new RegExp(`(?:^${first}|${capital(first)})${following}(?:$|[A-Z])`)
}

/** The word as it stands inside a camel-case name: `recipient` is `Recipient`. */
function capital(word: string): string {
  return word.charAt(0).toUpperCase() + word.slice(1)
}

/**
 * Calls `check` on every model property whose name matches `name`, with the variants of its type,
 * null left out: the walker of the contract's figures that are named by their words.
 */
function visitNamedProperties(
  program: Program,
  name: RegExp,
  check: (property: ModelProperty, types: Type[]) => void,
) {
  visitDeclarations(program, (type) => {
    if (type.kind !== 'ModelProperty' || !name.test(type.name)) {
      return
    }
    const variants =
      type.type.kind === 'Union'
        ? [...type.type.variants.values()].map((variant) => variant.type)
        : [type.type]
    check(
      type,
      variants.filter((variant) => !isNullType(variant)),
    )
  })
}

// The words of a per-recipient figure, as in the frontend's revenue-per-recipient-value rule.
export const perRecipientName = camelWords('per', 'recipient')

/**
 * Refuses a per-recipient figure that is not the RevenuePerRecipient model (ADR 0191): it carries
 * its revenue and its tracked messages beside its value, so no surface ships a bare number.
 */
function checkRevenuePerRecipient(program: Program) {
  const [model] = program.resolveTypeReference('Sphericon.RevenuePerRecipient')
  visitNamedProperties(program, perRecipientName, (property, types) => {
    if (model !== undefined && types.length === 1 && types[0] === model) {
      return
    }
    report(program, {
      code: 'revenue-per-recipient',
      target: property,
      format: { name: property.name },
    })
  })
}

/** A name any of the given ones matches. */
function anyName(...names: RegExp[]): RegExp {
  return new RegExp(names.map((name) => name.source).join('|'))
}

// The words of an open figure, as in the frontend's open-figure-value rule.
export const openFigureName = anyName(
  camelWords('opened'),
  camelWords('opens'),
  camelWords('open', 'rate'),
)

/** Refuses a bare number for an open figure: it carries its confidence (ADR 0189). */
function checkOpenFigures(program: Program) {
  visitNamedProperties(program, openFigureName, (property, types) => {
    if (types.length > 0 && types.every((type) => isNumericType(program, type))) {
      report(program, { code: 'open-figure', target: property, format: { name: property.name } })
    }
  })
}

type SelectionUse = 'count' | 'rule' | 'start' | 'exit' | 'goal' | 'wait' | 'result'
type SelectionUses = Record<SelectionUse, boolean>
interface EventSelectionPolicy {
  uses?: SelectionUses
  channelUses?: { uses: SelectionUses }[]
}

const eventSelectionUsesKey = Symbol('eventSelectionUses')
const eventSelectionEnumsKey = Symbol('eventSelectionEnums')

function $systemEvent(
  context: DecoratorContext,
  target: Model,
  { action, ...policy }: EventSelectionPolicy & { action: string },
) {
  const member = target.properties.get('action')?.type
  if (member?.kind !== 'EnumMember' || member.value !== action) {
    report(context.program, { code: 'system-event-action', target })
    return
  }
  declare(context, target, { decorator: 'systemEvent', value: toJson(context.program, policy) })
  context.program.stateMap(eventSelectionUsesKey).set(member, policy)
}

function $systemEventSelection(context: DecoratorContext, target: Enum, use: SelectionUse) {
  context.program.stateMap(eventSelectionEnumsKey).set(target, use)
}

/** Narrow each spread enum after the declaration decorators have supplied the consumer matrix. */
function projectSystemEventSelections(program: Program) {
  const policies = program.stateMap(eventSelectionUsesKey)
  for (const [selection, value] of program.stateMap(eventSelectionEnumsKey)) {
    if (selection.kind !== 'Enum') {
      continue
    }
    const use: SelectionUse = value
    for (const [name, member] of selection.members) {
      const policy: EventSelectionPolicy | undefined = policies.get(member.sourceMember ?? member)
      if (!policy?.uses?.[use] && !policy?.channelUses?.some(({ uses }) => uses[use])) {
        selection.members.delete(name)
      }
    }
    if (selection.members.size === 0) {
      report(program, { code: 'empty-system-event-selection', target: selection, format: { use } })
    }
  }
}

export function $onValidate(program: Program) {
  projectSystemEventSelections(program)
  checkGrantedWith(program)
  checkStatus(program)
  checkSunsets(program)
  checkRawExtensions(program)
  checkDescriptions(program)
  checkRevenuePerRecipient(program)
  checkOpenFigures(program)
  checkNullableBounds(program)
  // The rest reads the HTTP operations, which only a surface that declares a rule needs resolved.
  if (
    program.stateMap(rulesKey).size === 0 &&
    program.stateSet(closedSurfacesKey).size === 0 &&
    program.stateSet(derivedErrorsKey).size === 0
  ) {
    return
  }
  const [services] = getAllHttpServices(program)
  deriveErrors(program, services)
  checkSurfaces(program, services)
  closeRequestBodies(program, services)
  refuseOptionalNullInResponses(program, services)
}
