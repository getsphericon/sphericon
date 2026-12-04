import { siteWorkspacesGetSendingRulesOptions } from '../../../generated/site/@tanstack/react-query.gen.ts'
import { siteWorkspacesReplaceSendingRules } from '../../../generated/site/sdk.gen.ts'
import { defineModalEditor } from '../../../resources/defineResource.tsx'
import { withRevision } from '../../../resources/resourceEditor.ts'
import { formPathOf, sendingRulesFormSchema } from './sendingRules.ts'
import { SendingRulesFields } from './SendingRulesFields.tsx'

// The Workspace's settings are addressed by the Workspace alone: the path's id is unused.
const ofWorkspace =
  <T>(call: (options: { path: { workspaceId: string } }) => T) =>
  ({ path }: { path: { workspaceId: string; id: string } }) =>
    call({ path: { workspaceId: path.workspaceId } })

// The Workspace's Frequency caps and Sending windows (ADR 0134, ADR 0137), in a modal over their
// lines: a refusal of a field shows under it, the form naming a window's day by its day.
export const sendingRulesEditor = defineModalEditor({
  editorId: 'workspaceSendingRulesEditor',
  schema: sendingRulesFormSchema,
  Form: SendingRulesFields,
  getOptions: ofWorkspace(siteWorkspacesGetSendingRulesOptions),
  update: withRevision(async ({ path, body, throwOnError }) =>
    siteWorkspacesReplaceSendingRules({
      path: { workspaceId: path.workspaceId },
      body,
      throwOnError,
    }),
  ),
  operations: {},
  refusalField: formPathOf,
  texts: (t) => ({
    editTitle: t(($) => $.settings.sendingRules.formTitle),
    updated: t(($) => $.settings.sendingRules.saved),
    loadErrorTitle: t(($) => $.settings.sendingRules.loadError),
    saveErrorTitle: t(($) => $.settings.sendingRules.saveError),
  }),
})
