import { Button, EmptyState } from '@mantine/core'
import { IconAlertCircle } from '@tabler/icons-react'
import { QueryErrorResetBoundary, useQueryErrorResetBoundary } from '@tanstack/react-query'
import { Suspense, useState } from 'react'
import type { ReactElement, ReactNode } from 'react'
import { ErrorBoundary, useErrorBoundary } from 'react-error-boundary'
import { useTranslation } from 'react-i18next'

import { getProblemMessage } from '../utils/apiErrors.ts'
import { CenteredEmptyState } from './CenteredEmptyState.tsx'
import { Icon } from './Icon.tsx'
import { ProblemDebugPanel } from './ProblemDebugPanel.tsx'

interface FailedLoadProps {
  title: string
  // What a failed load shows instead of the alert, such as nothing for a section the caller may
  // not see. Undefined keeps the alert.
  renderError?: ((error: unknown) => ReactElement | null | undefined) | undefined
  // The control whose value the load failed for, such as a report's period: it stays above the
  // alert when it is part of the content, so another value can be picked.
  errorControl?: ReactNode
}

// FailedLoad is what the boundary shows in place of its content once a load failed: the alert
// with the API's detail, and a retry that fetches the failed queries again.
function FailedLoad({ title, renderError, errorControl }: FailedLoadProps) {
  const { t } = useTranslation()
  const { error, resetBoundary } = useErrorBoundary()
  const custom = renderError?.(error)
  if (custom !== undefined) {
    return custom
  }
  return (
    <>
      {errorControl}
      <CenteredEmptyState
        role="alert"
        title={title}
        description={getProblemMessage(error)}
        icon={<Icon icon={IconAlertCircle} />}
        color="red"
        variant="light"
        py="xl"
        maw="100%"
      >
        <ProblemDebugPanel error={error} />
        <EmptyState.Actions>
          <Button variant="default" onClick={resetBoundary}>
            {t(($) => $.actions.retry)}
          </Button>
        </EmptyState.Actions>
      </CenteredEmptyState>
    </>
  )
}

interface QueryBoundaryProps {
  // What shows while a suspense query below loads: a page, block or table skeleton.
  fallback: ReactNode
  // The title of the alert a failed load shows, with the API's detail under it.
  errorTitle: string
  renderError?: FailedLoadProps['renderError']
  errorControl?: FailedLoadProps['errorControl']
  // Values whose change clears a failed load, such as a block's period. Unlike a key, a change
  // keeps the boundary: a change made in a transition or through a deferred value then keeps the
  // content shown until the new is in, rather than falling back to the skeleton.
  resetKeys?: unknown[]
  children: ReactNode
}

// NO_RESET_KEYS is a boundary that no value clears.
const NO_RESET_KEYS: unknown[] = []

function Boundary({
  fallback,
  errorTitle,
  renderError,
  errorControl,
  resetKeys = NO_RESET_KEYS,
  children,
}: QueryBoundaryProps) {
  const { reset } = useQueryErrorResetBoundary()
  // A suspense query whose failure is still cached throws it again without fetching unless its
  // reset boundary was reset. A boundary that mounts (the page is opened again) starts reset, so
  // an earlier failure is fetched again rather than shown again, as a plain query would.
  useState(reset)
  return (
    <ErrorBoundary
      onReset={reset}
      resetKeys={resetKeys}
      fallback={
        <FailedLoad title={errorTitle} renderError={renderError} errorControl={errorControl} />
      }
    >
      <Suspense fallback={fallback}>{children}</Suspense>
    </ErrorBoundary>
  )
}

// QueryBoundary owns the load states of the suspense queries below it: the fallback while they
// load and the error alert when one fails, so the component that reads them renders data only.
export function QueryBoundary(props: QueryBoundaryProps) {
  return (
    <QueryErrorResetBoundary>
      <Boundary {...props} />
    </QueryErrorResetBoundary>
  )
}
