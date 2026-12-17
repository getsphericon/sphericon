let replacingLinkIdentityURL = false

// Removing the SDK's own parameter changes the address without starting a new page view.
export function replaceLinkIdentityURL(url: string): void {
  replacingLinkIdentityURL = true
  try {
    history.replaceState(history.state, '', url)
  } finally {
    replacingLinkIdentityURL = false
  }
}

// Navigation API reports history writes as well as traversals. Older browsers have no history
// event for pushState and replaceState, so observe successful writes there.
export function observeFormNavigation(onRoute: () => void): void {
  let url = location.href
  const check = () => {
    if (location.href !== url) {
      url = location.href
      if (!replacingLinkIdentityURL) {
        onRoute()
      }
    }
  }
  if (typeof window.navigation !== 'undefined') {
    window.navigation.addEventListener('currententrychange', check)
    return
  }
  for (const method of ['pushState', 'replaceState'] as const) {
    const original = history[method]
    history[method] = function (...args) {
      original.apply(this, args)
      check()
    }
  }
  window.addEventListener('popstate', check)
  window.addEventListener('hashchange', check)
}
