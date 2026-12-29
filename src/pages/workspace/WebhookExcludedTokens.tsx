import { List } from '@mantine/core'
import { useSuspenseQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'

import { MultiSelectField } from '../../forms/fields.tsx'
import { useBoundField } from '../../forms/useBoundField.ts'
import type { SiteApiTokenResource } from '../../generated/site-orval/models.ts'
import { getSiteTokensListSuspenseQueryOptions } from '../../generated/site-orval/site-tokens/site-tokens.ts'

function useTokenLabel() {
  const { t } = useTranslation()
  return (token: SiteApiTokenResource) =>
    token.revokedAt
      ? t(($) => $.settings.webhooks.excludedTokenRevoked, { name: token.name })
      : token.name
}

// The API tokens whose changes the endpoint leaves out (ADR 0420). A revoked token stays while the
// list names it and is offered no more once it is taken out: the server refuses to add one.
export function ExcludedTokensField({ workspaceId }: { workspaceId: string }) {
  const { t } = useTranslation()
  const { field } = useBoundField<string[]>()
  const { data: tokens } = useSuspenseQuery(getSiteTokensListSuspenseQueryOptions(workspaceId))
  const labelOf = useTokenLabel()
  const offered = tokens.filter((token) => !token.revokedAt || field.state.value.includes(token.id))
  return (
    <MultiSelectField
      label={t(($) => $.settings.webhooks.excludedTokensLabel)}
      description={t(($) => $.settings.webhooks.excludedTokensHint)}
      searchable
      nothingFoundMessage={t(($) => $.settings.webhooks.excludedTokensNone)}
      data={offered.map((token) => ({ value: token.id, label: labelOf(token) }))}
    />
  )
}

// The names of the API tokens an endpoint leaves out, a revoked one marked.
export function ExcludedTokens({
  workspaceId,
  tokenIds,
}: {
  workspaceId: string
  tokenIds: readonly string[]
}) {
  const { data: tokens } = useSuspenseQuery(getSiteTokensListSuspenseQueryOptions(workspaceId))
  const labelOf = useTokenLabel()
  return (
    <List listStyleType="none">
      {tokens
        .filter((token) => tokenIds.includes(token.id))
        .map((token) => (
          <List.Item key={token.id}>{labelOf(token)}</List.Item>
        ))}
    </List>
  )
}
