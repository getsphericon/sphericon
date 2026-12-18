// Publication can run from the detail page while a save from the editor is still in flight.
export function formDraftSaveKey(workspaceId: string, formId: string) {
  return ['onsiteFormDraftSave', workspaceId, formId]
}
