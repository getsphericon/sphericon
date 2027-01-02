import type { TrackerConfig } from './index.ts'
import {
  getTrackerConsent,
  initTracking,
  onTrackerConsentChange,
  setTrackerConsent,
  withVisitor,
} from './index.ts'

// Config from the script tag itself, e.g.
//   <script async src="https://host/t.js" data-collect-key="..." data-collect-url="https://host"></script>
// When loaded via the async stub instead, document.currentScript is the injected tag and
// configuration arrives through the _spq `init` command, resolved inside initTracking().
function configFromScript(script: HTMLScriptElement | null): TrackerConfig | undefined {
  const collectKey = script?.dataset.collectKey

  if (!collectKey) {
    return undefined
  }

  return { collectKey, baseUrl: script.dataset.collectUrl ?? '' }
}

declare global {
  interface Window {
    sphericon?: {
      getTrackerConsent: typeof getTrackerConsent
      onTrackerConsentChange: typeof onTrackerConsentChange
      setTrackerConsent: typeof setTrackerConsent
      withVisitor: typeof withVisitor
    }
  }
}

window.sphericon = { getTrackerConsent, onTrackerConsentChange, setTrackerConsent, withVisitor }

const script = document.currentScript instanceof HTMLScriptElement ? document.currentScript : null
const scriptOrigin = script?.src ? new URL(script.src).origin : undefined
initTracking(configFromScript(script), scriptOrigin)
