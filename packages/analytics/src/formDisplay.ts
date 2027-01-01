import { v4 as uuid } from 'uuid'

import { ResponseEntryReferrerMaxLength, ResponsePageMaxLength } from './bounds.gen.ts'
import { LIBRARY } from './collectClient.ts'
import { createFormAudience } from './formAudience.ts'
import { formClient } from './formClient.ts'
import { loadFormContent } from './formContent.ts'
import type { FormStep } from './formDocument.ts'
import { createFormHistory } from './formHistory.ts'
import type { Visit } from './formHistory.ts'
import { renderForm } from './formPopup.ts'
import { forcedLiveFormID } from './formPreviewLink.ts'
import type { OnsiteFormObservationInput } from './generated/collect/models.ts'
import type {
  FormEntryCampaign,
  FormResponseContext,
  PublishedForm,
  SiteOnsiteFormURLRule,
} from './generated/forms/models.ts'
import { bareAddress } from './pageAddress.ts'

export { showFormPreview } from './formPreview.ts'

export type PublicForm = PublishedForm

/** What a form saw. The tracker adds the Visitor and the time it is sent. */
export type FormObservation = Omit<OnsiteFormObservationInput, 'visitorId' | 'sentAt'>

/** Whose a submit is. */
export interface FormSubmitter {
  visitorId: string
  /** Aborted when consent is withdrawn after the submit, also if it is granted again. */
  withdrawn: AbortSignal
}

export interface FormDisplayContext {
  /** Whether a live configuration grants Tracker consent. */
  granted: () => boolean
  getVisitorId: () => string | undefined
  /** Who submits a form now, also while the configuration is refreshed; absent without a grant. */
  submitterOfNow: () => FormSubmitter | undefined
  /** Takes an observation to send, and answers false when Tracker consent does not allow it. */
  observe: (observation: FormObservation) => boolean
  /** Writes the path of an address of the site as the site masks it. */
  maskAddress: (address: string) => string
  /** Runs `proceed` once a refreshed configuration confirms the grant, and drops it if none does. */
  whenConfirmed: (proceed: () => void) => void
}

export interface FormPage {
  startedAt: number
  events: Set<string>
  visit?: Visit
}

function matchesURL(rule: SiteOnsiteFormURLRule, url = location.href): boolean {
  switch (rule.operator) {
    case 'equals':
      return url === rule.value
    case 'startsWith':
      return url.startsWith(rule.value)
    case 'contains':
      return url.includes(rule.value)
    case 'wildcard':
      return matchesWildcard(url, rule.value)
    default:
      return false
  }
}

function matchesWildcard(url: string, pattern: string): boolean {
  const segments = pattern.split('*')
  const prefix = segments.shift() ?? ''
  const suffix = segments.pop()
  if (suffix === undefined) {
    return url === prefix
  }
  if (!url.startsWith(prefix) || !url.endsWith(suffix)) {
    return false
  }
  let position = prefix.length
  const end = url.length - suffix.length
  for (const segment of segments) {
    const found = url.indexOf(segment, position)
    if (found === -1) {
      return false
    }
    position = found + segment.length
  }
  return position <= end
}

function matchesClick(target: Element, selector: string): boolean {
  try {
    return target.closest(selector) !== null
  } catch {
    // Invalid selector rules cannot qualify.
    return false
  }
}

function scrollPercent(): number {
  const root = document.scrollingElement
  const distance = root ? root.scrollHeight - root.clientHeight : 0
  return root && distance > 0 ? (root.scrollTop / distance) * 100 : 0
}

function matchesPageRules(rules: PublicForm['rules'], desktop: boolean): boolean {
  return (
    (!rules.urlInclude || matchesURL(rules.urlInclude)) &&
    (!rules.urlExclude || !matchesURL(rules.urlExclude)) &&
    (!rules.device || rules.device === (desktop ? 'desktop' : 'mobile'))
  )
}

function matchesVisit(rules: PublicForm['rules'], visit?: Visit): boolean {
  const { minPages, visitor, entryReferrer, entryCampaign } = rules
  if (!minPages && !visitor && !entryReferrer && !entryCampaign) {
    return true
  }
  if (!visit || (minPages && visit[2] < minPages)) {
    return false
  }
  if (visitor && visitor !== (visit[3] ? 'returning' : 'new')) {
    return false
  }
  if (entryReferrer && (!visit[5] || !matchesURL(entryReferrer, visit[5]))) {
    return false
  }
  const campaign = new URLSearchParams(visit[4])
  return Object.entries(entryCampaign ?? {}).every(
    ([name, value]) => campaign.get(`utm_${name}`) === value,
  )
}

function responseContext(page: string, visit: Visit | undefined): FormResponseContext {
  const entry = new URLSearchParams(visit?.[4])
  const campaign: FormEntryCampaign = {}
  for (const name of ['source', 'medium', 'campaign', 'term', 'content'] as const) {
    const value = entry.get(`utm_${name}`)
    if (value) {
      campaign[name] = value
    }
  }
  return {
    page,
    ...(visit?.[5] && { entryReferrer: visit[5].slice(0, ResponseEntryReferrerMaxLength) }),
    ...(Object.keys(campaign).length > 0 && { entryCampaign: campaign }),
  }
}

function formEnded(form: PublicForm, now: number): boolean {
  return form.endsAt !== undefined && now >= Date.parse(form.endsAt)
}

const priority = { high: 2, normal: 1, low: 0 }

function compareForms(a: PublicForm, b: PublicForm): number {
  return (
    priority[b.rules.priority ?? 'normal'] - priority[a.rules.priority ?? 'normal'] ||
    Date.parse(b.publishedAt) - Date.parse(a.publishedAt)
  )
}

type FormSlot = 'overlay' | 'bar' | HTMLElement

function displaySlot(form: PublicForm): FormSlot | null {
  switch (form.format) {
    case 'popup':
    case 'slide-in':
      return 'overlay'
    case 'bar':
      return 'bar'
    case 'embedded':
      return form.rules.placement
        ? document.querySelector<HTMLElement>(
            `[data-sphericon-placement="${CSS.escape(form.rules.placement)}"]`,
          )
        : null
    default:
      return null
  }
}

// Display forms independently of Tracking domain requests and browser identity.
export function createFormDisplay(origin: string, key: string, context: FormDisplayContext) {
  const client = formClient(origin)
  const history = createFormHistory(key, context)
  let forms: PublicForm[] = []
  // The Workspace's verified address switch as last known. Every form carries the same value, and an
  // open form outlives the configuration that lists its version. One that lists no form does not tell it.
  let switchOn = false
  let page: FormPage
  let expiresAt = 0
  const shown = new Set<FormSlot>()
  const open = new Map<FormSlot, HTMLDialogElement>()
  let generation = 0
  let timer: number | undefined
  // The click on a Teaser that waits for a live configuration. One overlay is on the page at a time, so
  // no two wait.
  let teased:
    | { form: PublicForm; dialog: HTMLDialogElement; answer: (opens: boolean) => void }
    | undefined
  const loading = new Set<FormSlot>()
  // The versions whose content did not load: until the next configuration, or for as long as the
  // document lives when asking again would get the same answer.
  const failed = new Set<string>()
  const refused = new Set<string>()
  let exited = false
  let scrolled = scrollPercent()
  const clicks = new Set<string>()
  const requests = new Set<string>()
  const desktop = matchMedia('(hover: hover) and (pointer: fine)')
  const { getVisitorId } = context
  const audience = createFormAudience(
    { origin, key },
    { granted: context.granted, getVisitorId },
    evaluate,
  )

  const visitStartedAt = () => page.visit?.[0] ?? 0

  // Reads the visit of this moment later: a page opened while no grant was live is counted after it.
  function visitOfNow(): () => Visit | undefined {
    const current = page
    return () => current.visit ?? page.visit
  }

  // The conditions of the Display rules: all of them hold.
  function qualifies(form: PublicForm): boolean {
    const { rules } = form
    return (
      audience.allows(form) &&
      !history.suppressed(form, visitStartedAt()) &&
      matchesPageRules(rules, desktop.matches) &&
      (!context.granted() || matchesVisit(rules, page.visit))
    )
  }

  // Whether the visitor or the site's code asks for the form at a moment: a click, a call or an exit.
  function asked({ rules, version, id }: PublicForm): boolean {
    return rules.manual || rules.clickSelector
      ? requests.has(id) || clicks.has(version)
      : rules.exitIntent === true && desktop.matches && exited
  }

  // When the first trigger of the Display rules fires: 0 when one has, or the form has none.
  function triggeredAt(form: PublicForm): number {
    const { format, rules } = form
    if (format === 'embedded') {
      return 0
    }
    if (rules.manual || rules.clickSelector) {
      return asked(form) ? 0 : Infinity
    }
    const { delaySeconds, scrollPercent: depth, exitIntent, event } = rules
    if (
      (!delaySeconds && !depth && !exitIntent && !event) ||
      (depth && scrolled >= depth) ||
      asked(form) ||
      (event && context.granted() && page.events.has(event))
    ) {
      return 0
    }
    return delaySeconds ? page.startedAt + delaySeconds * 1000 : Infinity
  }

  function readyAt(form: PublicForm): number {
    return Math.max(triggeredAt(form), form.startsAt ? Date.parse(form.startsAt) : 0)
  }

  // Whether a form whose content failed still waits for the next configuration.
  function waits(form: PublicForm): boolean {
    return failed.has(form.version) && !asked(form)
  }

  function isTaken(slot: FormSlot): boolean {
    return shown.has(slot) || loading.has(slot)
  }

  function answerTeaser(): void {
    if (!teased) {
      return
    }
    const { form, dialog, answer } = teased
    const live = forms.some(({ version }) => version === form.version)
    if (live && audience.pending(form)) {
      return
    }
    teased = undefined
    // The site may have taken the Teaser off the page while the click waited.
    if (dialog.isConnected) {
      answer(live && stillEligible(form, 'overlay', false))
    }
  }

  function evaluate(): void {
    window.clearTimeout(timer)
    if (Date.now() >= expiresAt || document.hidden) {
      return
    }
    answerTeaser()
    let next = expiresAt
    const now = Date.now()
    const ready = new Map<FormSlot, PublicForm>()
    const previewID = forcedLiveFormID()
    for (const form of forms) {
      if (previewID && form.id !== previewID) {
        continue
      }
      const preview = form.id === previewID
      const slot = preview ? 'overlay' : displaySlot(form)
      if (slot === null || isTaken(slot) || refused.has(form.version)) {
        continue
      }
      if (!preview && (formEnded(form, now) || !qualifies(form))) {
        continue
      }
      const at = preview ? now : readyAt(form)
      if (at > now) {
        next = Math.min(next, at)
        continue
      }
      const candidate = ready.get(slot)
      if (!candidate || compareForms(form, candidate) < 0) {
        ready.set(slot, form)
      }
    }
    for (const [slot, selected] of ready) {
      // A form whose content failed keeps its slot from the forms below it while it waits.
      if (!waits(selected)) {
        void show(selected, slot, selected.id === previewID)
      }
    }
    if (next < expiresAt) {
      timer = window.setTimeout(evaluate, next - Date.now())
    }
  }

  // A click, a call or an exit is over once the content failed to load: the next one asks again, and
  // no form opens long after the moment it was asked for.
  function postpone({ id, version, rules }: PublicForm): void {
    failed.add(version)
    clicks.delete(version)
    requests.delete(id)
    if (rules.exitIntent) {
      exited = false
    }
  }

  async function show(selected: PublicForm, slot: FormSlot, preview: boolean): Promise<void> {
    const current = generation
    const wanted = () =>
      current === generation &&
      Date.now() < expiresAt &&
      !document.hidden &&
      stillEligible(selected, slot, preview)
    loading.add(slot)
    try {
      const content = await loadFormContent(
        client,
        { key, id: selected.id, version: selected.version },
        wanted,
      )
      if (current !== generation) {
        return
      }
      if (typeof content === 'string') {
        if (content === 'refused') {
          refused.add(selected.version)
        } else {
          postpone(selected)
        }
        loading.delete(slot)
        evaluate()
        return
      }
      if (!wanted()) {
        return
      }
      let submitted = false
      const contextOfNow = () => {
        const url = bareAddress(context.maskAddress(location.href)).slice(0, ResponsePageMaxLength)
        const visit = visitOfNow()
        return () => responseContext(url, visit())
      }
      const device = desktop.matches ? 'desktop' : 'mobile'
      const observe = (kind: OnsiteFormObservationInput['kind'], step: FormStep = 'capture') => {
        if (preview) {
          return false
        }
        return context.observe({
          formId: selected.id,
          versionId: selected.version,
          kind,
          step,
          device,
          clientEventId: uuid(),
          context: contextOfNow()(),
          occurredAt: new Date().toISOString(),
          library: LIBRARY,
        })
      }
      const requireVerifiedAddress = () => switchOn
      // A funnel holds no more results than starts: the success step is reported after a reported start.
      let reportedStart = false
      const dialog = renderForm(
        content,
        {
          format: selected.format,
          mount: slot instanceof HTMLElement ? slot : document.body,
          onTeaserClick:
            !preview &&
            selected.format === 'popup' &&
            !desktop.matches &&
            !selected.rules.showPopupDirectly
              ? (answer) => {
                  teased = { form: selected, dialog, answer }
                  evaluate()
                }
              : undefined,
          onOpen: () => {
            observe('shown')
            reportedStart = observe('reached')
          },
        },
        preview
          ? { preview: true, requireVerifiedAddress }
          : {
              requireVerifiedAddress,
              origin,
              key,
              id: selected.id,
              version: selected.version,
              device,
              consent: context,
              contextOfNow,
              onClick: (step) => {
                observe('clicked', step)
              },
              onComplete: () => {
                submitted = true
                // A form closed while it was sending never shows the success step.
                if (reportedStart && dialog.isConnected) {
                  observe('reached', 'success')
                }
                history.record(selected.id, true, visitOfNow())
                audience.invalidate()
                if (Date.now() < expiresAt) {
                  audience.update(forms)
                }
              },
            },
      )
      open.set(slot, dialog)
      dialog.addEventListener(
        'close',
        () => {
          open.delete(slot)
          if (!preview && !submitted && dialog.dataset.presented) {
            history.record(selected.id, false, visitOfNow())
            observe('closed')
          }
          evaluate()
        },
        { once: true },
      )
      shown.add(slot)
    } catch {
      // Leave the page intact: content that cannot be rendered would fail again.
      refused.add(selected.version)
    } finally {
      if (current === generation) {
        loading.delete(slot)
      }
    }
  }

  function stillEligible(form: PublicForm, slot: FormSlot, preview: boolean): boolean {
    if (preview) {
      return forcedLiveFormID() === form.id
    }
    return !formEnded(form, Date.now()) && displaySlot(form) === slot && qualifies(form)
  }

  window.addEventListener('sphericon:show-form', (event) => {
    if (event instanceof CustomEvent && typeof event.detail === 'string') {
      requests.add(event.detail)
      evaluate()
    }
  })

  document.addEventListener('visibilitychange', evaluate)
  desktop.addEventListener('change', evaluate)
  window.addEventListener(
    'scroll',
    () => {
      scrolled = Math.max(scrolled, scrollPercent())
      evaluate()
    },
    { passive: true },
  )
  document.addEventListener('mouseout', (event) => {
    if (desktop.matches && event.relatedTarget === null && event.clientY <= 0) {
      exited = true
      evaluate()
    }
  })
  document.addEventListener(
    'click',
    ({ target }) => {
      if (!(target instanceof Element)) {
        return
      }
      for (const form of forms) {
        const selector = form.rules.clickSelector
        if (selector && matchesClick(target, selector)) {
          clicks.add(form.version)
        }
      }
      evaluate()
    },
    { capture: true },
  )

  const placements = new MutationObserver(evaluate)

  return (
    { forms: published, expiresAt: validUntil }: { forms: PublicForm[]; expiresAt: number },
    currentPage: FormPage,
    refreshAudience?: boolean,
  ) => {
    if (refreshAudience) {
      audience.invalidate()
    }
    if (currentPage !== page) {
      page = currentPage
      shown.clear()
      for (const [slot, dialog] of open) {
        if (dialog.isConnected) {
          shown.add(slot)
        } else {
          open.delete(slot)
        }
      }
      exited = false
      scrolled = scrollPercent()
      clicks.clear()
      requests.clear()
    }
    generation++
    loading.clear()
    forms = published
    switchOn = published[0]?.requireVerifiedAddress ?? switchOn
    placements.disconnect()
    if (forms.some((form) => form.format === 'embedded')) {
      placements.observe(document.body, {
        childList: true,
        subtree: true,
        attributes: true,
        attributeFilter: ['data-sphericon-placement'],
      })
    }
    if (validUntil > expiresAt) {
      failed.clear()
    }
    expiresAt = validUntil
    if (Date.now() < expiresAt && !forcedLiveFormID()) {
      audience.update(forms)
    }
    evaluate()
  }
}
