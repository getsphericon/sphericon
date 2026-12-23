import { Badge, Code, Group, List, Stack, Text } from '@mantine/core'
import { useId } from 'react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import type { Author, ReviewHost } from '../generated/site-orval/models.ts'

// ReviewBlock shows the review of what a person is about to arm (ADR 0132): every author of the
// changes since its last approval, who last changed the Segment it sends to, and every host its
// messages reach, a host the Workspace never used marked new and a link whose host a merge tag
// decides shown as written. It warns and never blocks: the confirmation around it keeps its
// confirm button enabled. An Agent connection's client name and host, the hosts and the URLs are
// untrusted text: each is its own text node, never interpolated into a sentence or made a link.
export function ReviewBlock({
  authors,
  segmentAuthor,
  hosts,
}: {
  authors: Author[]
  // The Segment's author with the latest write; absent when there is no Segment or none wrote it.
  segmentAuthor?: Author | undefined
  hosts: ReviewHost[]
}) {
  const { t } = useTranslation()
  return (
    <Stack gap="xs">
      <Text size="sm" c="dimmed">
        {t(($) => $.review.intro)}
      </Text>
      <Section
        title={t(($) => $.review.authors)}
        items={authors.map((author, index) => (
          // oxlint-disable-next-line react/no-array-index-key -- the ids of a deleted User or a revoked token are gone; the list is the server's order
          <List.Item key={`${author.kind}-${index}`}>
            <AuthorLine author={author} />
          </List.Item>
        ))}
      />
      {segmentAuthor !== undefined && (
        <Section
          title={t(($) => $.review.segmentAuthor)}
          items={[
            <List.Item key="segment">
              <AuthorLine author={segmentAuthor} />
            </List.Item>,
          ]}
        />
      )}
      <Section
        title={t(($) => $.review.hosts)}
        items={hosts.map((host, index) => (
          // oxlint-disable-next-line react/no-array-index-key -- a per-recipient URL may be listed twice; the list is the server's order
          <List.Item key={`${host.host ?? host.url}-${index}`}>
            <HostLine host={host} />
          </List.Item>
        ))}
      />
    </Stack>
  )
}

// A titled list of List.Item; an empty one shows a dash under its title.
function Section({ title, items }: { title: string; items: ReactNode[] }) {
  const id = useId()
  return (
    <Stack gap={4}>
      <Text id={id} size="sm" variant="strong">
        {title}
      </Text>
      {items.length === 0 ? (
        <Text size="sm">{'-'}</Text>
      ) : (
        <List aria-labelledby={id} size="sm" spacing={4}>
          {items}
        </List>
      )}
    </Stack>
  )
}

export function AuthorLine({ author }: { author: Author }) {
  const { t } = useTranslation()
  const user = author.user?.name ?? ''
  const token = author.token?.name ?? ''
  let line: ReactNode
  switch (author.kind) {
    case 'user':
      line = <Text size="sm">{t(($) => $.review.user, { name: user })}</Text>
      break
    case 'api_token':
      // A Personal token names its User; the Workspace's API token has none.
      line = (
        <Text size="sm">
          {author.user === undefined
            ? t(($) => $.review.apiToken, { token })
            : t(($) => $.review.personalToken, { token, user })}
        </Text>
      )
      break
    case 'agent_connection':
      line = (
        <Stack gap={2}>
          <Text size="sm">{t(($) => $.review.agentConnection, { user })}</Text>
          <Group gap="xs" wrap="wrap">
            <Text size="xs" c="dimmed">
              {t(($) => $.review.client)}
            </Text>
            <Code>{author.client?.name ?? ''}</Code>
            {author.client?.host ? (
              <Code>{author.client.host}</Code>
            ) : (
              <Text size="xs">{t(($) => $.review.noHost)}</Text>
            )}
          </Group>
        </Stack>
      )
      break
  }
  return line
}

function HostLine({ host }: { host: ReviewHost }) {
  const { t } = useTranslation()
  return (
    <Group gap="xs" wrap="wrap">
      {host.url === undefined ? (
        <Code>{host.host ?? ''}</Code>
      ) : (
        <>
          <Badge color="yellow" variant="light">
            {t(($) => $.review.perRecipient)}
          </Badge>
          <Code>{host.url}</Code>
        </>
      )}
      {host.uses.map((use) => (
        <Badge key={use} color="gray" variant="outline">
          {t(($) => $.review.uses[use])}
        </Badge>
      ))}
      {host.new && (
        <Badge color="yellow" variant="filled">
          {t(($) => $.review.new)}
        </Badge>
      )}
    </Group>
  )
}
