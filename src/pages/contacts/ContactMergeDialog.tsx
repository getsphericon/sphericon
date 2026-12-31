import { Alert, Button, Modal, Radio, Select, Stack, Text } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useMutation, useQuery } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useState } from 'react'
import { Trans, useTranslation } from 'react-i18next'

import { TypedConfirmation } from '../../components/TypedConfirmation.tsx'
import { ContactImportKey } from '../../generated/site-orval/forms.ts'
import type { SiteContactListItem, SiteContactResource } from '../../generated/site-orval/models.ts'
import {
  getSiteContactsListQueryOptions,
  siteContactsGet,
  siteContactMergesPreview,
  getSiteContactMergesPreviewMutationOptions,
  useSiteContactMergesCreate,
} from '../../generated/site-orval/site-contacts/site-contacts.ts'
import { useMutationFeedback } from '../../hooks/useMutationFeedback.ts'
import { Route as contactRoute } from '../../routes/workspaces/$workspaceId/contacts_/$contactId/index.tsx'
import { contactIdentifier, contactName } from '../../utils/contactName.ts'
import { mergeChoice } from './mergeChoice.ts'

interface Props {
  workspaceId: string
  contact: SiteContactResource
  onClose: () => void
}

function label(c: SiteContactResource) {
  return contactIdentifier(c) ?? (contactName(c) || c.id)
}

export function ContactMergeDialog({ workspaceId, contact, onClose }: Props) {
  const { t } = useTranslation()
  const [search, setSearch] = useState('')
  const [term] = useDebouncedValue(search, 250)
  const [other, setOther] = useState<SiteContactListItem>()
  const candidates = useQuery(getSiteContactsListQueryOptions(workspaceId, { search: term }))
  const matches = (candidates.data?.items ?? []).filter((item) => item.id !== contact.id)
  const [pending, setPending] = useState(false)
  return (
    <Modal
      opened
      onClose={onClose}
      closeOnClickOutside={!pending}
      closeOnEscape={!pending}
      withCloseButton={!pending}
      title={t(($) => $.contactMerge.title)}
    >
      <Stack>
        {other === undefined ? (
          <>
            <Select
              label={t(($) => $.contactMerge.other)}
              searchable
              searchValue={search}
              onSearchChange={setSearch}
              filter={({ options }) => options}
              data={matches.map((c) => ({ value: c.id, label: label(c) }))}
              onChange={(id) => setOther(matches.find((c) => c.id === id))}
              loading={candidates.isFetching}
              nothingFoundMessage={t(($) => $.contactMerge.noMatches)}
            />
            {candidates.isError && (
              <Alert color="red">{t(($) => $.contactMerge.searchError)}</Alert>
            )}
          </>
        ) : (
          <Review
            workspaceId={workspaceId}
            contact={contact}
            other={other}
            onClose={onClose}
            setPending={setPending}
          />
        )}
      </Stack>
    </Modal>
  )
}

function Review({
  workspaceId,
  contact,
  other,
  onClose,
  setPending,
}: Props & { other: SiteContactResource; setPending: (value: boolean) => void }) {
  const { t } = useTranslation()
  const feedback = useMutationFeedback()
  const navigate = useNavigate()
  const [survivor, setSurvivor] = useState(contact.id)
  const [[first, second], setPair] = useState<[SiteContactResource, SiteContactResource]>([
    contact,
    other,
  ])
  const [a, b] = survivor === first.id ? [first, second] : [second, first]
  const [selected, setSelected] = useState({
    email: contact.id,
    phone: contact.id,
    subjectId: contact.id,
  })
  const choice = mergeChoice([first.id, second.id], survivor, selected)
  const refreshPair = async () =>
    Promise.all([siteContactsGet(workspaceId, first.id), siteContactsGet(workspaceId, second.id)])
  const channels: Record<string, string> = {
    email: t(($) => $.contacts.trackingChannelEmail),
    sms: t(($) => $.contacts.trackingChannelSms),
    whatsapp: t(($) => $.contacts.trackingChannelWhatsapp),
  }
  const scopes: Record<string, string> = {
    everything: t(($) => $.contacts.sendingSourceEverything),
    broadcasts: t(($) => $.contacts.sendingSourceBroadcasts),
    automation: t(($) => $.rules.recordOptOut.automationLabel),
    topic: t(($) => $.rules.recordOptOut.topicLabel),
    tracking: t(($) => $.contacts.trackingTitle),
  }
  // Apply the composite action last. Orval's mutation options transformer supplies
  // its own mutationFn even when a caller passes one to the generated hook.
  const preview = useMutation({
    ...getSiteContactMergesPreviewMutationOptions(),
    // Every profile write advances revision. Bracket the preview with identical
    // revisions so the values shown belong to the pair locked for its token.
    mutationFn: async ({ contactId, data }) => {
      const read = async (pair: SiteContactResource[]) => {
        const plan = await siteContactMergesPreview(workspaceId, contactId, data)
        const fresh = await refreshPair()
        setPair(fresh)
        const current = fresh.every((c, i) => c.revision === pair[i]?.revision)
        return { plan, fresh, current }
      }
      const initial = await read([first, second])
      if (initial.current) {
        return initial.plan
      }
      const retry = await read(initial.fresh)
      if (retry.current) {
        return retry.plan
      }
      throw new Error(t(($) => $.contactMerge.previewError))
    },
    onError: (error) =>
      feedback.error(
        error,
        t(($) => $.contactMerge.previewError),
      ),
  })
  const request = () => preview.mutate({ workspaceId, contactId: a.id, data: choice })
  const merge = useSiteContactMergesCreate({
    mutation: {
      onSuccess: () => feedback.success(t(($) => $.contactMerge.success)),
      onError: (error) => {
        feedback.error(
          error,
          t(($) => $.contactMerge.error),
        )
        if (error.status !== 409) {
          return
        }
        request()
      },
    },
  })
  const result = preview.data
  const keys = ContactImportKey.options
  const names = {
    email: t(($) => $.contactMerge.email),
    phone: t(($) => $.contactMerge.phone),
    subjectId: 'subject_id',
  }
  return result === undefined ? (
    <>
      <Radio.Group
        label={t(($) => $.contactMerge.keep)}
        value={survivor}
        onChange={(id) => {
          setSurvivor(id)
          setSelected({ email: id, phone: id, subjectId: id })
        }}
      >
        <Stack gap="xs">
          {[first, second].map((c) => (
            <Radio key={c.id} disabled={preview.isPending} value={c.id} label={label(c)} />
          ))}
        </Stack>
      </Radio.Group>
      {keys.map(
        (key) =>
          a[key] &&
          b[key] && (
            <Radio.Group
              key={key}
              label={names[key]}
              value={selected[key]}
              onChange={(id) => setSelected({ ...selected, [key]: id })}
            >
              <Stack gap="xs">
                {[a, b].map((c) => (
                  <Radio key={c.id} disabled={preview.isPending} value={c.id} label={c[key]} />
                ))}
              </Stack>
            </Radio.Group>
          ),
      )}
      <Button loading={preview.isPending} onClick={request}>
        {t(($) => $.contactMerge.preview)}
      </Button>
    </>
  ) : (
    <>
      <Text>
        {t(($) => $.contactMerge.history, {
          events: result.events,
          orders: result.orders,
          messages: result.messages,
          enrollments: result.enrollments,
        })}
      </Text>
      <Text>{t(($) => $.contactMerge.attributes)}</Text>
      {keys.map(
        (key) =>
          result.droppedKeys.includes(key === 'subjectId' ? 'subject_id' : key) && (
            <Text key={key}>
              {t(($) => $.contactMerge.drop, {
                value: (selected[key] === a.id ? b : a)[key] ?? '',
              })}
            </Text>
          ),
      )}
      {result.refusals.map((r) => (
        <Text key={[r.channel, r.scope, r.sourceId].join('-')}>
          {t(($) => $.contactMerge.refusal, {
            channel: channels[r.channel] ?? r.channel,
            scope: scopes[r.scope] ?? r.scope,
            id: r.sourceId,
          })}
        </Text>
      ))}
      {result.endingEnrollments.map((id) => (
        <Text key={id}>{t(($) => $.contactMerge.ending, { id })}</Text>
      ))}
      <TypedConfirmation
        name={label(b)}
        inputLabel={t(($) => $.confirmations.typeToConfirm, { name: label(b) })}
        warning={
          <Trans
            t={t}
            i18nKey={($) => $.contactMerge.warning}
            values={{ other: label(b), survivor: label(a) }}
            components={{ bold: <strong /> }}
          />
        }
        confirmLabel={t(($) => $.contactMerge.title)}
        loading={merge.isPending}
        onCancel={() => {
          if (!merge.isPending) {
            preview.reset()
          }
        }}
        onConfirm={() => {
          setPending(true)
          merge.mutate(
            { workspaceId, contactId: a.id, data: { choice, token: result.token } },
            {
              onSuccess: () => {
                onClose()
                void navigate({
                  to: contactRoute.to,
                  params: { workspaceId, contactId: a.id },
                  replace: true,
                })
              },
              onSettled: () => setPending(false),
            },
          )
        }}
      />
    </>
  )
}
