import {
  Badge,
  Button,
  Collapse,
  Divider,
  Group,
  Paper,
  SimpleGrid,
  Stack,
  Text,
} from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { IconChevronDown, IconChevronUp } from '@tabler/icons-react'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { ChannelIcon } from '../../components/ChannelIcon.tsx'
import { CountryFlag } from '../../components/CountryFlag.tsx'
import { Icon } from '../../components/Icon.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { BlockSkeleton } from '../../components/Skeletons.tsx'
import { StatusIndicator } from '../../components/StatusIndicator.tsx'
import type { ChannelStateChannel, SiteContactResource } from '../../generated/site-orval/models.ts'
import { getSiteContactConsentsGetSuspenseQueryOptions } from '../../generated/site-orval/site-consent/site-consent.ts'
import { getSiteCustomFieldsListQueryOptions } from '../../generated/site-orval/site-custom-fields/site-custom-fields.ts'
import { useFormat } from '../../hooks/useFormat.ts'
import { Route as channelsRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/channels.tsx'
import { countryName } from '../../utils/countries.ts'
import { displayValue } from '../../utils/displayValue.ts'
import { formatPhone } from '../../utils/phone.ts'
import { AttributeList } from './AttributeList.tsx'
import type { Attribute } from './AttributeList.tsx'
import { channelStateTypes } from './channelConsent.ts'
import { ContactMemberships } from './ContactMemberships.tsx'
import { ContactSources } from './ContactSources.tsx'

interface Props {
  workspaceId: string
  contact: SiteContactResource
}

// The Details tab of a Contact, what it is opened for first: whether the person can be written to,
// the Tags, then everything known about the Contact and what it is a part of.
export function ContactDetails({ workspaceId, contact }: Props) {
  const { t } = useTranslation()
  return (
    <Stack gap="lg">
      <QueryBoundary fallback={<BlockSkeleton />} errorTitle={t(($) => $.alerts.loadErrorTitle)}>
        <ChannelTiles workspaceId={workspaceId} contactId={contact.id} />
      </QueryBoundary>
      {contact.tags.length > 0 ? (
        <Group gap="xs">
          <Text size="sm" c="dimmed">
            {t(($) => $.contacts.tagsTitle)}
          </Text>
          {contact.tags.map((tag) => (
            <Badge key={tag} variant="light">
              {tag}
            </Badge>
          ))}
        </Group>
      ) : null}
      <SimpleGrid cols={{ base: 1, md: 2 }} spacing="xl">
        <CoreFields contact={contact} />
        <CustomFields workspaceId={workspaceId} contact={contact} />
      </SimpleGrid>
      <ContactSources workspaceId={workspaceId} contact={contact} />
      <ContactMemberships workspaceId={workspaceId} contactId={contact.id} />
    </Stack>
  )
}

// A Destination as a person reads it.
const destinationTexts: Record<ChannelStateChannel, (destination: string) => string> = {
  email: String,
  sms: formatPhone,
  whatsapp: formatPhone,
  telegram: String,
}

// The state of each Channel the Contact has a Destination on (ADR 0213), leading to the Channels
// tab, which says why and holds the actions.
function ChannelTiles({ workspaceId, contactId }: { workspaceId: string; contactId: string }) {
  const { t } = useTranslation()
  const { data: consent } = useSuspenseQuery(
    getSiteContactConsentsGetSuspenseQueryOptions(workspaceId, contactId),
  )
  const reached = consent.channels.flatMap(({ channel, destination, state }) =>
    destination === null ? [] : [{ channel, destination, state }],
  )
  if (reached.length === 0) {
    return null
  }
  return (
    <SimpleGrid cols={{ base: 1, sm: 2, lg: 4 }}>
      {reached.map(({ channel, destination, state }) => (
        <Paper key={channel} withBorder p="sm">
          <Group gap="xs" wrap="nowrap">
            <ChannelIcon channel={channel} />
            <Stack gap={0} miw={0}>
              <AnchorLink
                to={channelsRoute.to}
                params={{ workspaceId, contactId }}
                size="sm"
                truncate
              >
                {destinationTexts[channel](destination)}
              </AnchorLink>
              <StatusIndicator type={channelStateTypes[state]}>
                {t(($) => $.channelStates[state])}
              </StatusIndicator>
            </Stack>
          </Group>
        </Paper>
      ))}
    </SimpleGrid>
  )
}

// The core attributes with when the Contact was created and last changed. The ones it has none of
// are folded behind their count, so the filled ones are read at a glance.
function CoreFields({ contact }: { contact: SiteContactResource }) {
  const { t } = useTranslation()
  const { formatDateTime, formatLongDate } = useFormat()
  const [opened, { toggle }] = useDisclosure(false)
  const rows: Attribute[] = [
    { label: t(($) => $.table.email), value: contact.email },
    { label: t(($) => $.table.subjectId), value: contact.subjectId ?? '' },
    { label: t(($) => $.table.phone), value: contact.phone ? formatPhone(contact.phone) : '' },
    { label: t(($) => $.table.firstName), value: contact.firstName },
    { label: t(($) => $.table.lastName), value: contact.lastName },
    {
      label: t(($) => $.table.birthday),
      value: contact.birthday ? formatLongDate(contact.birthday) : '',
    },
    {
      label: t(($) => $.table.country),
      value: contact.country ? countryName(contact.country) : '',
      icon: contact.country ? <CountryFlag code={contact.country} /> : null,
    },
    { label: t(($) => $.table.city), value: contact.city },
    { label: t(($) => $.table.timeZone), value: contact.timeZone ?? '' },
    { label: t(($) => $.table.locale), value: contact.locale },
    { label: t(($) => $.activity.createdAt), value: formatDateTime(contact.createdAt) },
    { label: t(($) => $.contacts.updatedAt), value: formatDateTime(contact.updatedAt) },
  ]
  const empty = rows.filter(({ value }) => value === '')
  return (
    <Stack gap="xs">
      <AttributeList rows={rows.filter(({ value }) => value !== '')} />
      {empty.length > 0 ? (
        <>
          <Group>
            <Button
              variant="subtle"
              size="compact-sm"
              aria-expanded={opened}
              rightSection={<Icon icon={opened ? IconChevronUp : IconChevronDown} />}
              onClick={toggle}
            >
              {t(($) => $.contacts.emptyFields, { count: empty.length })}
            </Button>
          </Group>
          <Collapse expanded={opened}>
            <AttributeList rows={empty} />
          </Collapse>
        </>
      ) : null}
    </Stack>
  )
}

// The Custom fields the Contact has a value of, by name, under a divider that names them. The names
// are a help: a field reads by its key while the catalogue is not in, or could not be read.
function CustomFields({ workspaceId, contact }: Props) {
  const { t } = useTranslation()
  const { data: catalogue } = useQuery(getSiteCustomFieldsListQueryOptions(workspaceId))
  const names = new Map(catalogue?.items.map(({ key, name }) => [key, name]))
  const flags = {
    true: t(($) => $.rules.setField.literalTrue),
    false: t(($) => $.rules.setField.literalFalse),
  }
  const rows = Object.entries(contact.customFields ?? {})
    .map(([key, value]) => ({
      label: names.get(key) ?? key,
      // A flag reads as the edit form's choice; another scalar shows as it is, anything richer as
      // compact JSON.
      value: typeof value === 'boolean' ? flags[`${value}`] : (displayValue(value) ?? ''),
    }))
    .toSorted((a, b) => a.label.localeCompare(b.label))
  if (rows.length === 0) {
    return null
  }
  return (
    <Stack gap="xs">
      <Divider label={t(($) => $.nav.customFields)} labelPosition="left" />
      <AttributeList rows={rows} />
    </Stack>
  )
}
