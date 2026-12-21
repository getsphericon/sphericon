import { Button, Card, Group, Stack, Text, Title } from '@mantine/core'
import { useDebouncedValue } from '@mantine/hooks'
import { useSelector } from '@tanstack/react-form'
import { useQuery, useSuspenseQuery } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ApiErrorAlert } from '../components/ApiErrorAlert.tsx'
import { LeaveDialog } from '../components/LeaveDialog.tsx'
import { refusedBy } from '../forms/refusals.ts'
import type { Refused } from '../forms/refusals.ts'
import { SaveForm } from '../forms/SaveForm.tsx'
import { submitForm } from '../forms/submitForm.ts'
import { useAppForm } from '../forms/useAppForm.ts'
import { StaffActivityDestinationInput as zStaffActivityDestinationInput } from '../generated/staff-orval/forms.ts'
import type {
  StaffActivityDestinationInput,
  StaffActivityWorkspace,
} from '../generated/staff-orval/models.ts'
import {
  getStaffInstanceListActivityWorkspacesQueryOptions,
  getStaffInstanceGetActivityDestinationSuspenseQueryOptions,
  useStaffInstanceSetActivityDestination,
  useStaffInstanceClearActivityDestination,
} from '../generated/staff-orval/staffmember-instance/staffmember-instance.ts'
import { useMutationFeedback } from '../hooks/useMutationFeedback.ts'
import { useStaffTOTPRetry } from './useStaffTOTPRetry.tsx'

function useActivityWorkspaceSearch(search: string, opened: boolean) {
  const [term] = useDebouncedValue(search, 250)
  const ready = Boolean(search) && search === term
  const query = useQuery({
    ...getStaffInstanceListActivityWorkspacesQueryOptions({ search: term }),
    enabled: opened && ready,
  })

  return {
    query,
    items: ready ? (query.data?.items ?? []) : [],
    loading: !ready || query.isFetching,
  }
}

export function ActivityDestinationCard() {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const { workspace: current } = useSuspenseQuery(
    getStaffInstanceGetActivityDestinationSuspenseQueryOptions(),
  ).data
  const [selected, setSelected] = useState<StaffActivityWorkspace | undefined>(current)
  const [search, setSearch] = useState('')
  const [opened, setOpened] = useState(false)
  const label = (item: StaffActivityWorkspace) =>
    t(($) => $.console.instance.activity.workspace, { name: item.name, id: item.id })
  const selectedLabel = selected ? label(selected) : ''
  const searchText = search === selectedLabel ? '' : search.trim()
  const { query: workspaces, items, loading } = useActivityWorkspaceSearch(searchText, opened)
  const form = useAppForm({
    defaultValues: { workspaceId: current?.id ?? '' },
    validators: {
      onDynamic: zStaffActivityDestinationInput,
      onSubmitAsync: async ({ value, formApi }): Promise<Refused> =>
        refusedBy(formApi, submit(value)),
    },
  })
  const workspaceId = useSelector(form.store, (state) => state.values.workspaceId)
  const dirty = useSelector(form.store, (state) => state.isDirty)
  const totp = useStaffTOTPRetry()
  const save = useStaffInstanceSetActivityDestination({
    mutation: {
      onSuccess: (_, { data }) => {
        actionFeedback.success(t(($) => $.console.instance.activity.saved))
        form.reset(data)
      },
      onError: (error) => {
        if (!totp.handleError(error, () => void submitForm(form))) {
          actionFeedback.error(
            error,
            t(($) => $.console.instance.activity.error),
            form,
          )
        }
      },
    },
  })
  const clear = useStaffInstanceClearActivityDestination({
    mutation: {
      onSuccess: () => {
        actionFeedback.success(t(($) => $.console.instance.activity.cleared))

        form.reset({ workspaceId: '' })
        setSelected(undefined)
        setSearch('')
      },
      onError: (error, variables) => {
        if (!totp.handleError(error, () => clear.mutate(variables))) {
          actionFeedback.error(
            error,
            t(($) => $.console.instance.activity.error),
          )
        }
      },
    },
  })

  async function submit(body: StaffActivityDestinationInput) {
    await save.mutateAsync({ data: body })
  }

  // Seed the field with the current selection while closed. Select retains its label
  // when the option is absent from the server's results.
  const options = opened ? items : [selected].filter((item) => item !== undefined)
  const data = options.map((item) => ({ value: item.id, label: label(item) }))
  const searchMessage = loading
    ? t(($) => $.console.instance.activity.loading)
    : t(($) => $.table.noSearchResults)
  const pending = save.isPending || clear.isPending
  const changed = workspaceId !== (current?.id ?? '')
  const currentLabel = current
    ? t(($) => $.console.instance.activity.current, { workspace: label(current) })
    : t(($) => $.console.instance.activity.disabled)

  return (
    <Card withBorder>
      <LeaveDialog dirty={dirty && changed && !pending} message={t(($) => $.leave.message)} />
      <SaveForm form={form} pending={pending}>
        <Stack gap="sm">
          <Title order={4}>{t(($) => $.console.instance.activity.title)}</Title>
          <Text size="sm" c="dimmed">
            {t(($) => $.console.instance.activity.description)}
          </Text>
          <Text size="sm">{currentLabel}</Text>
          <form.AppField name="workspaceId">
            {(field) => (
              <field.SelectOfField<string>
                label={t(($) => $.console.instance.activity.destination)}
                placeholder={t(($) => $.console.instance.activity.search)}
                searchable
                data={data}
                // The server matches Workspace names and exact numeric IDs.
                filter={({ options: suggestions }) => suggestions}
                toOption={(id) => id || null}
                fromOption={(id) => {
                  setSelected(options.find((item) => item.id === id))
                  return id ?? ''
                }}
                searchValue={search}
                onSearchChange={setSearch}
                onDropdownOpen={() => setOpened(true)}
                onDropdownClose={() => setOpened(false)}
                nothingFoundMessage={searchText && searchMessage}
              />
            )}
          </form.AppField>
          {workspaces.isError ? (
            <Stack gap="xs" align="flex-start">
              <ApiErrorAlert
                error={workspaces.error}
                title={t(($) => $.console.instance.activity.loadError)}
              />
              <Button variant="default" onClick={() => void workspaces.refetch()}>
                {t(($) => $.actions.retry)}
              </Button>
            </Stack>
          ) : null}
          <Group>
            <Button type="submit" loading={save.isPending} disabled={!workspaceId || !changed}>
              {t(($) => $.console.instance.activity.save)}
            </Button>
            {current ? (
              <Button variant="default" loading={clear.isPending} onClick={() => clear.mutate()}>
                {t(($) => $.console.instance.activity.clear)}
              </Button>
            ) : null}
          </Group>
        </Stack>
      </SaveForm>
      {totp.dialog}
    </Card>
  )
}
