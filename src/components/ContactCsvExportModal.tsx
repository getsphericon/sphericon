import { Button, Checkbox, Group, Modal, SimpleGrid, Stack, Text } from '@mantine/core'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { siteContactCsvExportsCreateMutation } from '../generated/site/@tanstack/react-query.gen.ts'
import type {
  ContactCsvColumn,
  SiteContactCsvExportsCreateData,
} from '../generated/site/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'
import { csvExportGroups, everyCsvColumn } from '../utils/contactCsvExport.ts'

// ContactCsvExportModal asks for the CSV export of a Segment's Contacts, or of all of them narrowed
// by the Contacts list's filter, with the columns the Member chooses (ADR 0138). The answer is a
// one-time link the browser follows, so the file streams to disk as the server writes it, never
// through the page.
export function ContactCsvExportModal({
  workspaceId,
  segmentId,
  filter,
  opened,
  onClose,
}: {
  workspaceId: string
  // The Segment whose Contacts are exported; every Contact of the Workspace without one.
  segmentId?: string
  // The Contacts list's filter, the list's own query: the file holds the Contacts the list shows.
  filter?: SiteContactCsvExportsCreateData['query']
  opened: boolean
  onClose: () => void
}) {
  const { t } = useTranslation()
  const filtered = Object.keys(filter ?? {}).length > 0
  // What the file holds: a Segment's Contacts, the Contacts the list shows, or every one.
  let description: string = t(($) => $.contactCsvExport.allDescription)
  if (filtered) {
    description = t(($) => $.contactCsvExport.filteredDescription)
  } else if (segmentId) {
    description = t(($) => $.contactCsvExport.segmentDescription)
  }
  const [columns, setColumns] = useState<ContactCsvColumn[]>(everyCsvColumn)
  const groupTitles = {
    keys: t(($) => $.contactCsvExport.groups.keys),
    attributes: t(($) => $.contactCsvExport.groups.attributes),
    fields: t(($) => $.contactCsvExport.groups.fields),
    channels: t(($) => $.contactCsvExport.groups.channels),
  }

  const exportMutation = useResourceMutation({
    mutation: siteContactCsvExportsCreateMutation(),
    invalidate: false,
    errorTitle: t(($) => $.contactCsvExport.errorTitle),
    onDone: (link) => {
      onClose()
      // The browser follows the link: the file downloads as it is written.
      window.location.assign(link.url)
    },
  })

  return (
    <Modal opened={opened} onClose={onClose} title={t(($) => $.contactCsvExport.title)} size="lg">
      <Stack>
        <Text size="sm" c="dimmed">
          {description}
        </Text>
        <Checkbox.Group
          value={columns}
          // The modal's order, whatever order the boxes were ticked in.
          onChange={(next) => setColumns(everyCsvColumn.filter((column) => next.includes(column)))}
          error={columns.length === 0 ? t(($) => $.contactCsvExport.noColumns) : undefined}
        >
          <Stack>
            {csvExportGroups.map((group) => (
              <Stack key={group.name} gap="xs">
                <Text fw={500} size="sm">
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
        <Group justify="flex-end">
          <Button variant="default" onClick={onClose}>
            {t(($) => $.actions.cancel)}
          </Button>
          <Button
            loading={exportMutation.isPending}
            disabled={columns.length === 0}
            onClick={() =>
              exportMutation.mutate({
                path: { workspaceId },
                ...(filtered && filter && { query: filter }),
                body: { columns, ...(segmentId ? { segmentId } : {}) },
              })
            }
          >
            {t(($) => $.contactCsvExport.submit)}
          </Button>
        </Group>
      </Stack>
    </Modal>
  )
}
