import { Stack, Text } from '@mantine/core'
import { useTranslation } from 'react-i18next'

import { ContactCell } from '../../components/ContactCell.tsx'
import type { SiteContactResource } from '../../generated/site-orval/models.ts'

// The first Contacts a Condition matches, which its preview answers: a glance at who they are.
export function ContactSample({
  workspaceId,
  contacts,
}: {
  workspaceId: string
  contacts: SiteContactResource[]
}) {
  const { t } = useTranslation()
  if (contacts.length === 0) {
    return (
      <Text size="sm" c="dimmed">
        {t(($) => $.segments.noMatchingContacts)}
      </Text>
    )
  }
  return (
    <Stack gap="sm">
      {contacts.map((contact) => (
        <ContactCell key={contact.id} workspaceId={workspaceId} contact={contact} />
      ))}
    </Stack>
  )
}
