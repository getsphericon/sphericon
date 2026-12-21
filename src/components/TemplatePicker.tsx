import { Button, Menu } from '@mantine/core'
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import {
  getSiteTemplatesListQueryOptions,
  getSiteTemplatesGetQueryOptions,
} from '../generated/site-orval/site-templates/site-templates.ts'
import type { SiteEmailTemplateResource } from '../generated/site/types.gen.ts'
import { zSiteTemplatesListQuery } from '../generated/site/zod.gen.ts'
import { useConfirmation } from '../hooks/useConfirmation.tsx'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { Route as workspaceRoute } from '../routes/workspaces/$workspaceId/route.tsx'
import { maxPageSize } from '../utils/bounds.ts'

interface TemplatePickerProps {
  // Whether the message has content, which a copy replaces.
  written: boolean
  // Writes the Template's content into the message.
  onCopied: (template: SiteEmailTemplateResource) => void
}

// The menu a message on email starts from a Template with, for every place that writes one. A
// message copies only marketing Templates (ADR 0255): a transactional one is never offered. It
// reads the Workspace's marketing Templates when it mounts (in a dialog, once the dialog opens) and shows
// nothing while there are none. A pick reads the Template as it is stored now and hands it to
// `onCopied`: a copy, never a reference (ADR 0003), so editing the Template afterwards changes
// nothing in the message. It replaces what is written, so a message that has content asks first.
export function TemplatePicker({ written, onCopied }: TemplatePickerProps) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspaceId } = workspaceRoute.useParams()
  const queryClient = useQueryClient()
  const confirm = useConfirmation()

  const templates =
    useQuery(
      getSiteTemplatesListQueryOptions(workspaceId, {
        pageSize: maxPageSize(zSiteTemplatesListQuery),
        purpose: ['marketing'],
      }),
    ).data?.items ?? []

  const copy = useMutation({
    mutationFn: async (id: string) =>
      queryClient.query({
        ...getSiteTemplatesGetQueryOptions(workspaceId, id),
        staleTime: 0,
      }),
    meta: { invalidates: false },
    onSuccess: onCopied,
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.alerts.templateLoadErrorTitle),
      ),
  })

  const pick = (id: string, name: string) => {
    if (!written) {
      copy.mutate(id)
      return
    }
    confirm({
      title: t(($) => $.emailEditor.templateReplace.title),
      description: t(($) => $.emailEditor.templateReplace.description, { template: name }),
      confirmLabel: t(($) => $.emailEditor.templateReplace.confirm),
      onConfirm: () => copy.mutate(id),
    })
  }

  if (templates.length === 0) {
    return null
  }
  return (
    <Menu position="bottom-start">
      <Menu.Target>
        <Button size="compact-sm" variant="default" loading={copy.isPending}>
          {t(($) => $.emailEditor.useTemplate)}
        </Button>
      </Menu.Target>
      <Menu.Dropdown>
        {templates.map((tpl) => (
          <Menu.Item key={tpl.id} onClick={() => pick(tpl.id, tpl.name)}>
            {tpl.name}
          </Menu.Item>
        ))}
      </Menu.Dropdown>
    </Menu>
  )
}
