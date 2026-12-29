import { Affix, Button } from '@mantine/core'
import { HeadContent, Outlet, useMatch, useMatches, useRouter } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Route as consoleRoute } from '../routes/console/route.tsx'
import { RegionalNumbers } from './RegionalNumbers.tsx'

// AppRoot is the root route's component: what every page shares and no layout owns. The Staff
// console keeps the Instance's language, since it has no User preference (ADR 0096).
export function AppRoot() {
  const inConsole = useMatch({ from: consoleRoute.id, shouldThrow: false }) !== undefined
  const layoutProvidesMain = useMatches({
    select: (matches) =>
      matches.some((match) => match.staticData.providesMain && match.status === 'success'),
  })
  const router = useRouter()
  const { t } = useTranslation()
  const [skipFocused, setSkipFocused] = useState(false)

  useEffect(
    () =>
      router.subscribe('onRendered', ({ fromLocation, toLocation, pathChanged }) => {
        if (!fromLocation || !pathChanged) {
          return
        }
        const main = document.querySelector<HTMLElement>('#main-content')
        if (!main) {
          return
        }
        const heading = [...main.querySelectorAll<HTMLElement>('h1, h2, h3, h4, h5, h6')].find(
          (element) => !element.closest('header, aside') && element.checkVisibility(),
        )
        // A closed dialog goes back to the row it was opened from, where the page still has it.
        const { returnFocusTo } = toLocation.state
        const opener =
          returnFocusTo === undefined
            ? null
            : main.querySelector<HTMLElement>(`a[href="${CSS.escape(returnFocusTo)}"]`)
        const target = opener ?? heading ?? main
        if (!opener) {
          target.tabIndex = -1
        }
        target.focus({ preventScroll: true })
      }),
    [router],
  )

  return (
    <>
      <HeadContent />
      <Affix withinPortal={false} position={{ top: skipFocused ? 'xs' : '-10rem', left: 'xs' }}>
        <Button
          component="a"
          href="#main-content"
          onFocus={() => setSkipFocused(true)}
          onBlur={() => setSkipFocused(false)}
        >
          {t(($) => $.accessibility.skipToMain)}
        </Button>
      </Affix>
      <RegionalNumbers instance={inConsole} />
      {layoutProvidesMain ? (
        <Outlet />
      ) : (
        <main id="main-content" tabIndex={-1}>
          <Outlet />
        </main>
      )}
    </>
  )
}
