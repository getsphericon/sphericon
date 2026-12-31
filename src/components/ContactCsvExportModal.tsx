import {
  Button,
  Checkbox,
  Group,
  SimpleGrid,
  Stack,
  Text,
  useModalCloseGuard,
  Modal,
} from '@mantine/core'
import { useTranslation } from 'react-i18next'
import type * as z from 'zod'

import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { useAppForm } from '../forms/useAppForm.ts'
import { useBoundField } from '../forms/useBoundField.ts'
import { SiteContactCsvExportInput as zSiteContactCsvExportInput } from '../generated/site-orval/forms.ts'
import type {
  ContactCsvColumn,
  SiteContactCsvExportsCreateParams,
} from '../generated/site-orval/models.ts'
import { useSiteContactCsvExportsCreate } from '../generated/site-orval/site-contacts/site-contacts.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { csvExportGroups, everyCsvColumn } from '../utils/contactCsvExport.ts'

type ExportValues = z.input<typeof zSiteContactCsvExportInput>

// ContactCsvExportModal asks for the CSV export of a Segment's Contacts, of chosen ones, or of all of them narrowed
// by the Contacts list's filter, with the columns the Member chooses (ADR 0138). The answer is a
// one-time link the browser follows, so the file streams to disk as the server writes it, never
// through the page. The columns are a small form of their own (ADR 0203): its schema asks for one,
// and a refusal of them shows under them.
export function ContactCsvExportModal({
  opened,
  onClose,
  ...props
}: ContactCsvExportProps & { opened: boolean }) {
  const { t } = useTranslation()
  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.contactCsvExport.title)} size="lg">
      {/* Mounted with the modal, so every opening starts from every column. */}
      <ContactCsvExportForm {...props} onClose={onClose} />
    </Modal>
  )
}

interface ContactCsvExportProps {
  workspaceId: string
  // The Segment whose Contacts are exported; every Contact of the Workspace without one.
  segmentId?: string
  // The Contacts chosen in the list, which alone are exported.
  contactIds?: string[] | undefined
  // The Contacts list's filter, the list's own query: the file holds the Contacts the list shows.
  filter?: SiteContactCsvExportsCreateParams
  onClose: () => void
  // The export was asked for and its file is downloading.
  onExported?: () => void
}

function ContactCsvExportForm({
  workspaceId,
  segmentId,
  contactIds,
  filter,
  onClose,
  onExported,
}: ContactCsvExportProps) {
  const cancel = useModalCloseGuard()
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const filtered = Object.keys(filter ?? {}).length > 0
  // What the file holds: the chosen Contacts, a Segment's, the Contacts the list shows, or every one.
  let description: string = t(($) => $.contactCsvExport.allDescription)
  if (contactIds) {
    description = t(($) => $.contactCsvExport.chosenDescription, { count: contactIds.length })
  } else if (filtered) {
    description = t(($) => $.contactCsvExport.filteredDescription)
  } else if (segmentId) {
    description = t(($) => $.contactCsvExport.segmentDescription)
  }
  const start: ExportValues = { columns: everyCsvColumn }
  const form = useAppForm({
    defaultValues: start,
    validators: {
      onDynamic: zSiteContactCsvExportInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, exportFile(value)),
    },
  })

  const exportMutation = useSiteContactCsvExportsCreate({
    mutation: {
      meta: { invalidates: false },
      onSuccess: (link) => {
        onClose()
        onExported?.()
        // The browser follows the link: the file downloads as it is written.
        window.location.assign(link.url)
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.contactCsvExport.errorTitle),
          form,
        ),
    },
  })
  async function exportFile(value: ExportValues) {
    await exportMutation.mutateAsync({
      workspaceId,
      data: {
        ...value,
        ...(segmentId ? { segmentId } : {}),
        ...(contactIds ? { contactIds } : {}),
      },
      ...(filtered && filter && { params: filter }),
    })
  }

  return (
    <SaveForm form={form} pending={exportMutation.isPending}>
      <Stack>
        <Text size="sm" c="dimmed">
          {description}
        </Text>
        <form.AppField name="columns">{() => <ColumnsField />}</form.AppField>
        <Group justify="flex-end">
          <Button variant="default" onClick={cancel}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button type="submit" loading={exportMutation.isPending}>
            {t(($) => $.contactCsvExport.submit)}
          </Button>
        </Group>
      </Stack>
    </SaveForm>
  )
}

// The columns of the export, a box each by group, bound to the form's field: its error, a refusal
// of the server among them, shows under the boxes.
function ColumnsField() {
  const { t } = useTranslation()
  const { field, error } = useBoundField<ContactCsvColumn[]>()
  const groupTitles = {
    keys: t(($) => $.contactCsvExport.groups.keys),
    attributes: t(($) => $.contactCsvExport.groups.attributes),
    fields: t(($) => $.contactCsvExport.groups.fields),
    channels: t(($) => $.contactCsvExport.groups.channels),
    sources: t(($) => $.contactCsvExport.groups.sources),
  }
  return (
    <Checkbox.Group
      value={field.state.value}
      // The modal's order, whatever order the boxes were ticked in.
      onChange={(next) =>
        field.handleChange(everyCsvColumn.filter((column) => next.includes(column)))
      }
      error={error}
    >
      <Stack>
        {csvExportGroups.map((group) => (
          <Stack key={group.name} gap="xs">
            <Text variant="strong" size="sm">
              {groupTitles[group.name]}
            </Text>
            <SimpleGrid cols={{ base: 1, sm: 3 }} spacing="xs">
              {group.columns.map((column) => (
                <Checkbox
                  key={column}
                  value={column}
                  label={t(($) => $.contactCsvExport.columns[column])}
                />
              ))}
            </SimpleGrid>
          </Stack>
        ))}
      </Stack>
    </Checkbox.Group>
  )
}
