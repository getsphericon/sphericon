import { Button, Card, Group, Select, Stack, Text, Title } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  staffInstanceClearActivityDestinationMutation,
  staffInstanceListActivityWorkspacesOptions,
  staffInstanceSetActivityDestinationMutation,
} from '../generated/staff/@tanstack/react-query.gen.ts'
import type { StaffActivityWorkspace } from '../generated/staff/types.gen.ts'
import { useResourceMutation } from '../hooks/useResourceMutation.ts'

export function ActivityDestinationCard({
  current,
}: {
  current: StaffActivityWorkspace | undefined
}) {
  const { t } = useTranslation()
  const [workspace, setWorkspace] = useState<StaffActivityWorkspace | null>(null)
  const [search, setSearch] = useState('')
  const [opened, setOpened] = useState(false)
  const [term] = useDebouncedValue(search.trim(), 250)
  const workspaces = useQuery({
    ...staffInstanceListActivityWorkspacesOptions({ query: { search: term } }),
    enabled: opened,
  })
  const save = useResourceMutation({
    mutation: staffInstanceSetActivityDestinationMutation(),
    successMessage: t(($) => $.console.instance.activity.saved),
    errorTitle: t(($) => $.console.instance.activity.error),
    onDone: () => {
      setWorkspace(null)
      setSearch('')
    },
  })
  const clear = useResourceMutation({
    mutation: staffInstanceClearActivityDestinationMutation(),
    successMessage: t(($) => $.console.instance.activity.cleared),
    errorTitle: t(($) => $.console.instance.activity.error),
  })

  const items = workspaces.data?.items ?? []
  const label = (item: StaffActivityWorkspace) =>
    t(($) => $.console.instance.activity.workspace, { name: item.name, id: item.id })
  const options =
    workspace && !items.some((item) => item.id === workspace.id) ? [workspace, ...items] : items
  const data = options.map((item) => ({ value: item.id, label: label(item) }))
  const pending = save.isPending || clear.isPending
  const currentLabel = current
    ? t(($) => $.console.instance.activity.current, { workspace: label(current) })
    : t(($) => $.console.instance.activity.disabled)

  let noOptions: string = t(($) => $.table.noSearchResults)
  if (workspaces.isError) {
    noOptions = t(($) => $.console.instance.activity.loadError)
  } else if (workspaces.isFetching) {
    noOptions = t(($) => $.console.instance.activity.loading)
  }

  return (
    <Card withBorder>
      <Stack gap="sm">
        <Title order={4}>{t(($) => $.console.instance.activity.title)}</Title>
        <Text size="sm" c="dimmed">
          {t(($) => $.console.instance.activity.description)}
        </Text>
        <Text size="sm">{currentLabel}</Text>
        <Select
          label={t(($) => $.console.instance.activity.destination)}
          placeholder={t(($) => $.console.instance.activity.search)}
          searchable
          disabled={pending}
          data={data}
          value={workspace?.id ?? null}
          searchValue={search}
          onSearchChange={setSearch}
          onDropdownOpen={() => setOpened(true)}
          onDropdownClose={() => setOpened(false)}
          onChange={(id) => setWorkspace(options.find((item) => item.id === id) ?? null)}
          nothingFoundMessage={noOptions}
        />
        <Group>
          <Button
            loading={save.isPending}
            disabled={!workspace || workspace.id === current?.id || clear.isPending}
            onClick={() => {
              if (workspace) {
                save.mutate({ body: { workspaceId: workspace.id } })
              }
            }}
          >
            {t(($) => $.console.instance.activity.save)}
          </Button>
          {current ? (
            <Button
              variant="default"
              loading={clear.isPending}
              disabled={save.isPending}
              onClick={() => clear.mutate({})}
            >
              {t(($) => $.console.instance.activity.clear)}
            </Button>
          ) : null}
        </Group>
      </Stack>
    </Card>
  )
}
