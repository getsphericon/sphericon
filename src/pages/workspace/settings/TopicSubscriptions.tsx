import { Alert, Button, Group, Modal, Stack, Text, Title } from '@mantine/core'
import { useDisclosure } from '@mantine/hooks'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { refusedBy } from '../../../forms/refusals.ts'
import type { Refused } from '../../../forms/refusals.ts'
import { SaveForm } from '../../../forms/SaveForm.tsx'
import { schemaDefaults, useSchemaParts } from '../../../forms/schemaForm.ts'
import { useAppForm } from '../../../forms/useAppForm.ts'
import { SiteTopicSubscriptionChange as zSiteTopicSubscriptionChange } from '../../../generated/site-orval/forms.ts'
import type {
  ConnectionCheckIssue,
  SiteTopicSubscription,
  SiteTopicSubscriptionChange,
} from '../../../generated/site-orval/models.ts'
import {
  getSiteConnectionsListTopicSubscriptionsSuspenseQueryOptions,
  useSiteConnectionsPutTopicSubscription,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useConfirmation } from '../../../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

interface ConnectionPath {
  workspaceId: string
  connectionId: string
}

export function TopicSubscriptions({ workspaceId, connectionId }: ConnectionPath) {
  const { t } = useTranslation()
  const { data: topics } = useSuspenseQuery(
    getSiteConnectionsListTopicSubscriptionsSuspenseQueryOptions(workspaceId, connectionId),
  )
  if (topics.length === 0) {
    return null
  }
  return (
    <Stack>
      <Title order={2}>{t(($) => $.settings.topicSubscriptions.title)}</Title>
      {topics.map((topic) => (
        <SubscriptionForm
          key={topic.id}
          workspaceId={workspaceId}
          connectionId={connectionId}
          topic={topic}
        />
      ))}
    </Stack>
  )
}

function SubscriptionForm({
  workspaceId,
  connectionId,
  topic,
}: ConnectionPath & { topic: SiteTopicSubscription }) {
  const { t } = useTranslation()
  const [opened, { open, close }] = useDisclosure()
  const feedback = useMutationFeedback()
  const confirm = useConfirmation()
  const setup = useSchemaParts()
  const initial = {
    active: true,
    parameters: { ...schemaDefaults(topic.parametersSchema), ...topic.parameters },
  }
  const form = useAppForm({
    defaultValues: initial,
    validators: {
      onDynamic: zSiteTopicSubscriptionChange,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, change(value)),
    },
  })

  const save = useSiteConnectionsPutTopicSubscription({
    mutation: {
      onSuccess: (result) => {
        close()
        if (result.state === 'active' || result.state === 'inactive') {
          feedback.success(t(($) => $.settings.topicSubscriptions.saved))
        }
      },
      onError: (error) =>
        feedback.error(
          error,
          t(($) => $.settings.topicSubscriptions.saveError),
          form,
        ),
    },
  })
  async function change(data: SiteTopicSubscriptionChange) {
    return save.mutateAsync({
      workspaceId,
      connectionId,
      topicId: topic.id,
      data,
    })
  }

  const statuses = {
    inactive: t(($) => $.settings.topicSubscriptions.inactive),
    active: t(($) => $.settings.topicSubscriptions.active),
    pending: t(($) => $.settings.topicSubscriptions.pending),
    failed: t(($) => $.settings.topicSubscriptions.failed),
  }
  const issues: Record<ConnectionCheckIssue, string> = {
    invalidCredentials: t(($) => $.settings.connectionCheck.invalidCredentials),
    permissionDenied: t(($) => $.settings.connectionCheck.permissionDenied),
    setupRequired: t(($) => $.settings.connectionCheck.setupRequired),
    temporarilyUnavailable: t(($) => $.settings.connections.checkError),
    unsupported: t(($) => $.settings.connectionCheck.unsupported),
  }
  const incomplete = topic.state === 'failed' || topic.state === 'pending'
  let submitLabel: string = topic.active
    ? t(($) => $.actions.edit)
    : t(($) => $.settings.topicSubscriptions.subscribe)
  if (incomplete && topic.desiredActive) {
    submitLabel = t(($) => $.settings.topicSubscriptions.retry)
  }
  const removeLabel = t(($) => $.settings.topicSubscriptions.remove)
  return (
    <Stack gap="sm">
      <Title order={3}>{topic.displayName}</Title>
      <Text aria-live="polite">{statuses[save.isPending ? 'pending' : topic.state]}</Text>
      {incomplete && topic.active && <Text>{statuses.active}</Text>}
      {topic.issue && <Alert color="yellow">{issues[topic.issue]}</Alert>}
      {!topic.offered && (
        <Alert color="yellow">{t(($) => $.settings.topicSubscriptions.notOffered)}</Alert>
      )}
      {topic.offered && !topic.canActivate && (
        <Text c="dimmed">{t(($) => $.settings.topicSubscriptions.unavailable)}</Text>
      )}
      {topic.canActivate && (
        <Group>
          <Button
            loading={save.isPending}
            onClick={() => {
              if (topic.parametersSchema) {
                form.reset(initial)
                open()
              } else {
                save.mutate({ workspaceId, connectionId, topicId: topic.id, data: initial })
              }
            }}
          >
            {submitLabel}
          </Button>
          <Modal opened={opened} onClose={close} title={topic.displayName}>
            <SaveForm form={form} pending={save.isPending}>
              <Stack>
                <form.AppField name="parameters" validators={setup.validators}>
                  {(field) => (
                    <field.SchemaField schema={topic.parametersSchema} parts={setup.parts} />
                  )}
                </form.AppField>
                <Group justify="end">
                  <Button type="button" variant="default" onClick={close}>
                    {t(($) => $.actions.cancel)}
                  </Button>
                  <Button type="submit" loading={save.isPending}>
                    {t(($) => $.actions.save)}
                  </Button>
                </Group>
              </Stack>
            </SaveForm>
          </Modal>
        </Group>
      )}
      {topic.canRemove && (
        <Group>
          <Button
            variant="default"
            disabled={save.isPending}
            onClick={() =>
              confirm({
                title: removeLabel,
                description: topic.offered
                  ? t(($) => $.settings.topicSubscriptions.removeDescription, {
                      topic: topic.displayName,
                    })
                  : t(($) => $.settings.topicSubscriptions.removeNotOfferedDescription, {
                      topic: topic.displayName,
                    }),
                confirmLabel: removeLabel,
                onConfirm: () =>
                  save.mutate({
                    workspaceId,
                    connectionId,
                    topicId: topic.id,
                    data: { active: false, parameters: {} },
                  }),
              })
            }
          >
            {removeLabel}
          </Button>
        </Group>
      )}
    </Stack>
  )
}
