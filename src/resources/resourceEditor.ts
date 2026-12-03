import { hashKey } from '@tanstack/react-query'

import type { EditorAdapter, EditorOperation, EditorReceipt } from '../editing/editorSession.ts'
import type { ResourceEditSchema, ResourceValues } from './resourceFormSchema.ts'

interface ResourcePath {
  workspaceId: string
  id: string
}

export interface SaveWarnings<TResource> {
  data: TResource
  warnings: Record<string, string>
}

interface UpdateResult<TResource> {
  data: TResource
  warnings?: Record<string, string>
}

export interface ResourceEditorSubject<TResource> {
  path: ResourcePath
  resource: TResource
  onWarnings?: (warnings: SaveWarnings<TResource> | undefined) => void
}

// An operation of a resource's editor besides Save (Publish, Send now, …): it acts on the stored
// resource at `subject.path` and answers with it. One that `replaces` the form (Revert) gives the
// values the form then holds.
export type ResourceOperation<TResource, TValues> = EditorOperation<
  ResourceEditorSubject<TResource>,
  TResource,
  TValues
>

// The generated client call that saves an edit of a resource. A resource with a revision (ADR 0119)
// is handed the base revision as `revision`, and wraps its call with withRevision, which names it
// in the body.
export type ResourceUpdate<TPayload, TResource> = (options: {
  path: ResourcePath
  body: TPayload
  revision?: number
  throwOnError: true
}) => Promise<UpdateResult<TResource>>

// The update of a resource with a revision: its body names the revision the edit was made on.
export function withRevision<TPayload, TResource>(
  update: (options: {
    path: ResourcePath
    body: TPayload & { revision: number }
    throwOnError: true
  }) => Promise<UpdateResult<TResource>>,
): ResourceUpdate<TPayload, TResource> {
  return async ({ revision, body, ...options }) => {
    if (revision === undefined) {
      throw new Error('A resource with a revision is saved with the revision it was read with')
    }
    return update({ ...options, body: { ...body, revision } })
  }
}

// The revision of a resource that has one (ADR 0119).
function revisionOf(resource: object): number | undefined {
  return 'revision' in resource && typeof resource.revision === 'number'
    ? resource.revision
    : undefined
}

export interface ResourceSubmission<TPayload> {
  body: TPayload
  fingerprint: string
}

// The form's values as text, whatever their keys' order (TanStack Query's own hash of a query
// key); invalid values have one too.
function valuesFingerprint(values: object): string {
  return hashKey([values])
}

// The schema-form adapter of the editor session (src/editing/editorSession.ts): the content is the
// form's values, Save sends what the update schema makes of them. On the acknowledgement a form
// still holding the submission takes the response's normalized values and is clean; a form edited
// meanwhile keeps its values, and the submission becomes the acknowledged content. Its pieces are
// those of the resource's description (defineResource).
export function resourceEditorAdapter<
  TPayload,
  TValues extends object,
  TResource extends ResourceValues<TPayload>,
  TOperation extends string,
>({
  id,
  schema,
  updateSchema,
  editedValues,
  valuesOf,
  update,
  operations,
}: {
  id: string
  schema: ResourceEditSchema<TPayload, TValues>
  updateSchema?:
    | ((stored: TResource) => ResourceEditSchema<TPayload, TValues>['update'])
    | undefined
  // The edited values of a resource whose fields are not at its top level.
  editedValues?: ((resource: TResource) => ResourceValues<TPayload>) | undefined
  // The form's values of a resource whose form is not its payload's fields (an Integration's
  // credentials, read from its stored config); the schema's toValues otherwise.
  valuesOf?: ((resource: TResource) => TValues) | undefined
  // The generated client call that saves an edit.
  update: ResourceUpdate<TPayload, TResource>
  operations: Record<TOperation, ResourceOperation<TResource, TValues>>
}): EditorAdapter<
  ResourceEditorSubject<TResource>,
  TResource,
  TValues,
  ResourceSubmission<TPayload>,
  EditorReceipt<TResource>,
  TOperation
> {
  const values = (resource: TResource) =>
    valuesOf ? valuesOf(resource) : schema.toValues(editedValues?.(resource) ?? resource)
  return {
    id,
    open: ({ resource }) => values(resource),
    // Its content is the form's values, made from the resource alone.
    reopen: values,
    fingerprint: valuesFingerprint,
    submit: (current, stored) => {
      const parsed = (updateSchema?.(stored) ?? schema.update).safeParse(current)
      return parsed.success ? { body: parsed.data, fingerprint: valuesFingerprint(current) } : null
    },
    revision: revisionOf,
    save: async ({ subject, submission, revision }) => {
      const { data, warnings } = await update({
        path: subject.path,
        body: submission.body,
        throwOnError: true,
        ...(revision !== undefined && { revision }),
      })
      if (warnings) {
        subject.onWarnings?.(Object.keys(warnings).length > 0 ? { data, warnings } : undefined)
      }
      return data
    },
    acknowledge: (submission, resource) => ({ resource, fingerprint: submission.fingerprint }),
    fold: (current, receipt) =>
      valuesFingerprint(current) === receipt.fingerprint
        ? { content: values(receipt.resource), replaces: true }
        : { content: current, replaces: false },
    operations,
  }
}
