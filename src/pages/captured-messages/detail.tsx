import { Anchor, DataList, Menu, Stack, Table, Tabs, Text } from '@mantine/core'
import { IconTrash } from '@tabler/icons-react'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '../../components/CodeBlock.tsx'
import { Icon } from '../../components/Icon.tsx'
import { MessageFrame } from '../../components/MessageFrame.tsx'
import { PageHeader } from '../../components/PageHeader.tsx'
import { QueryBoundary } from '../../components/QueryBoundary.tsx'
import { ResourceActionsMenu } from '../../components/ResourceActionsMenu.tsx'
import { AnchorLink } from '../../components/RouterLink.tsx'
import { PageSkeleton } from '../../components/Skeletons.tsx'
import {
  getSiteCapturedMessagesGetSuspenseQueryOptions,
  useSiteCapturedMessagesDelete,
} from '../../generated/site-orval/site-captured-messages/site-captured-messages.ts'
import { useConfirmation } from '../../hooks/useConfirmation.tsx'
import { useFormat } from '../../hooks/useFormat.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as capturedMessageRoute } from '../../routes/workspaces/$workspaceId/captured-messages/$messageId/index.tsx'
import { Route as capturedMessagesRoute } from '../../routes/workspaces/$workspaceId/captured-messages/index.tsx'

export function CapturedMessagePage() {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<PageSkeleton />}
      errorTitle={t(($) => $.capturedMessages.messageLoadError)}
    >
      <CapturedMessage />
    </QueryBoundary>
  )
}

function CapturedMessage() {
  const actionFeedback = useMutationFeedback()

  const { formatDateTime } = useFormat()
  const { t } = useTranslation()
  const { workspaceId, messageId } = capturedMessageRoute.useParams()
  const navigate = capturedMessageRoute.useNavigate()

  const message = useSuspenseQuery(
    getSiteCapturedMessagesGetSuspenseQueryOptions(workspaceId, messageId),
  ).data
  const confirm = useConfirmation()
  const deleteMessage = useSiteCapturedMessagesDelete({
    mutation: {
      onSuccess: async () => {
        actionFeedback.success(t(($) => $.capturedMessages.deleted))
        return navigate({ to: capturedMessagesRoute.to, params: { workspaceId } })
      },
      onError: (error) =>
        actionFeedback.error(
          error,
          t(($) => $.capturedMessages.deleteError),
        ),
    },
  })

  return (
    <Stack>
      <PageHeader
        title={message.subject}
        description="capturedMessages"
        trail={
          <AnchorLink to={capturedMessagesRoute.to} params={{ workspaceId }}>
            {t(($) => $.nav.capturedMessages)}
          </AnchorLink>
        }
      >
        {/* A destructive action never stands in view: it is in the menu, even alone. */}
        <ResourceActionsMenu label={t(($) => $.capturedMessages.actions)}>
          <Menu.Item
            leftSection={<Icon icon={IconTrash} />}
            disabled={deleteMessage.isPending}
            onClick={() =>
              confirm({
                title: t(($) => $.capturedMessages.deleteTitle),
                description: t(($) => $.capturedMessages.deleteDescription),
                onConfirm: () =>
                  deleteMessage.mutate({ workspaceId, capturedMessageId: message.id }),
              })
            }
          >
            {t(($) => $.actions.delete)}
          </Menu.Item>
        </ResourceActionsMenu>
      </PageHeader>
      <DataList>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.capturedMessages.from)}</DataList.ItemLabel>
          <DataList.ItemValue>
            {message.fromName ? `${message.fromName} <${message.from}>` : message.from}
          </DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.capturedMessages.recipient)}</DataList.ItemLabel>
          <DataList.ItemValue>{message.recipient}</DataList.ItemValue>
        </DataList.Item>
        <DataList.Item>
          <DataList.ItemLabel>{t(($) => $.capturedMessages.capturedAt)}</DataList.ItemLabel>
          <DataList.ItemValue>{formatDateTime(message.createdAt)}</DataList.ItemValue>
        </DataList.Item>
      </DataList>

      <Tabs defaultValue="rendered">
        <Tabs.List>
          <Tabs.Tab value="rendered">{t(($) => $.capturedMessages.tabs.rendered)}</Tabs.Tab>
          <Tabs.Tab value="html">{t(($) => $.capturedMessages.tabs.html)}</Tabs.Tab>
          <Tabs.Tab value="text">{t(($) => $.capturedMessages.tabs.text)}</Tabs.Tab>
          <Tabs.Tab value="headers">{t(($) => $.capturedMessages.tabs.headers)}</Tabs.Tab>
          <Tabs.Tab value="links">{t(($) => $.capturedMessages.tabs.links)}</Tabs.Tab>
        </Tabs.List>

        <Tabs.Panel value="rendered" pt="md">
          <MessageFrame
            key={message.id}
            html={message.html}
            title={t(($) => $.capturedMessages.renderedTitle)}
          />
        </Tabs.Panel>
        <Tabs.Panel value="html" pt="md">
          <CodeBlock>{message.html}</CodeBlock>
        </Tabs.Panel>
        <Tabs.Panel value="text" pt="md">
          <CodeBlock>{message.text}</CodeBlock>
        </Tabs.Panel>
        <Tabs.Panel value="headers" pt="md">
          <Table withTableBorder>
            <Table.Tbody>
              {message.headers.map((header, index) => (
                // oxlint-disable-next-line react/no-array-index-key -- a message may repeat a header (Received); its headers are only read, in its order
                <Table.Tr key={`${header.name}-${index}`}>
                  <Table.Td fw="bold">{header.name}</Table.Td>
                  <Table.Td>{header.value}</Table.Td>
                </Table.Tr>
              ))}
            </Table.Tbody>
          </Table>
        </Tabs.Panel>
        <Tabs.Panel value="links" pt="md">
          <Stack gap="xs">
            {message.links.length === 0 ? (
              <Text size="sm">{t(($) => $.capturedMessages.noLinks)}</Text>
            ) : null}
            {message.links.length > 0 ? (
              <Text size="sm">{t(($) => $.capturedMessages.trackedLinkHint)}</Text>
            ) : null}
            {message.links.map((link, index) => (
              <Anchor
                // oxlint-disable-next-line react/no-array-index-key -- a message may link one URL twice; its links are only read, in its order
                key={`${link}-${index}`}
                href={link}
                target="_blank"
                rel="noreferrer"
                size="sm"
              >
                {link}
              </Anchor>
            ))}
          </Stack>
        </Tabs.Panel>
      </Tabs>
    </Stack>
  )
}
