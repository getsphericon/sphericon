import { Button, Group, Stack, Text } from '@mantine/core'
import { useSuspenseQuery, useQueryClient, useMutation } from '@tanstack/react-query'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'

import { QueryBoundary } from '../../../components/QueryBoundary.tsx'
import { BlockSkeleton } from '../../../components/Skeletons.tsx'
import {
  getSiteConnectionsGetOrderImportSuspenseQueryOptions,
  siteConnectionsRunOrderImport,
} from '../../../generated/site-orval/site-connections/site-connections.ts'
import { useMutationFeedback } from '../../../hooks/useMutationFeedback.ts'

interface OrderImportProps {
  workspaceId: string
  connectionId: string
  paused: boolean
}

export function OrderImport(props: OrderImportProps) {
  const { t } = useTranslation()
  return (
    <QueryBoundary
      fallback={<BlockSkeleton />}
      errorTitle={t(($) => $.settings.orderImport.retryStatus)}
    >
      <OrderImportProgress {...props} />
    </QueryBoundary>
  )
}

function OrderImportProgress({ workspaceId, connectionId, paused }: OrderImportProps) {
  const actionFeedback = useMutationFeedback()

  const { t } = useTranslation()
  const client = useQueryClient()

  const options = getSiteConnectionsGetOrderImportSuspenseQueryOptions(workspaceId, connectionId)
  const { data: status } = useSuspenseQuery(options)
  const request = useRef<AbortController>(null)

  useEffect(() => () => request.current?.abort(), [])

  const run = useMutation({
    mutationFn: async () => {
      const controller = new AbortController()
      request.current = controller
      try {
        let complete = false
        while (!complete && !controller.signal.aborted) {
          // oxlint-disable-next-line eslint/no-await-in-loop -- Each request advances the saved checkpoint.
          const data = await siteConnectionsRunOrderImport(workspaceId, connectionId, {
            signal: controller.signal,
          })
          // oxlint-disable-next-line eslint/no-await-in-loop -- Refresh the saved progress before reading the next page.
          await client.invalidateQueries({ queryKey: options.queryKey })
          complete = data.complete
        }
      } catch (error) {
        if (!controller.signal.aborted) {
          throw error
        }
      }
    },
    onError: (error) =>
      actionFeedback.error(
        error,
        t(($) => $.settings.orderImport.error),
      ),
  })

  return (
    <Stack>
      <Text size="sm">{t(($) => $.settings.orderImport.description)}</Text>
      {status.started && (
        <Text size="sm" component="output">
          {t(($) => $.settings.orderImport.processed, { count: status.processed })}
        </Text>
      )}
      {status.complete && <Text size="sm">{t(($) => $.settings.orderImport.complete)}</Text>}
      {!status.complete && run.isPending && (
        <Group>
          <Button variant="default" onClick={() => request.current?.abort()}>
            {t(($) => $.settings.orderImport.pause)}
          </Button>
        </Group>
      )}
      {!status.complete && !run.isPending && (
        <Button disabled={paused} onClick={() => run.mutate()}>
          {status.started
            ? t(($) => $.settings.orderImport.resume)
            : t(($) => $.settings.orderImport.start)}
        </Button>
      )}
    </Stack>
  )
}
