import { Group, Stack, Text } from '@mantine/core'

import type { SiteContactResource } from '../generated/site-orval/models.ts'
import { contactFullName, contactIdentifier, contactName } from '../utils/contactName.ts'
import { ContactProfileLink } from './ContactProfileLink.tsx'
import { RemoteAvatar } from './RemoteAvatar.tsx'

// ContactCell is who a Contact is in one cell of a list: its avatar and name, the link to its
// profile, with its first identifier under the name; a Contact without a name shows the
// identifier alone.
export function ContactCell({
  workspaceId,
  contact,
}: {
  workspaceId: string
  contact: SiteContactResource
}) {
  const fullName = contactFullName(contact)
  const identifier = contactIdentifier(contact)
  return (
    <Group gap="sm" wrap="nowrap">
      <RemoteAvatar size="sm" name={contactName(contact)} url={contact.avatar} />
      <Stack gap={0}>
        <Text size="sm" variant="strong">
          <ContactProfileLink workspaceId={workspaceId} contactId={contact.id}>
            {fullName || identifier || contact.id}
          </ContactProfileLink>
        </Text>
        {fullName && identifier ? (
          <Text size="xs" c="dimmed">
            {identifier}
          </Text>
        ) : null}
      </Stack>
    </Group>
  )
}
