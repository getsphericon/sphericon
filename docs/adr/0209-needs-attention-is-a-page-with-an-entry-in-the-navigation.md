---
build: [2191, 2192, 2193]
---

# Needs attention is a page with an entry in the navigation

What stops or endangers a Workspace's mail (a Sending domain that lost its record, a provider that stopped the
account, a held Broadcast) was each on its own page, so a person learned of it by opening the right one. Most email
tools lead their home page with recent items or setup and put problems on a separate health page; Klaviyo leads with
an alerts block that is there only while something is wrong.

## Decisions

- **Needs attention is a live read, never stored.** Each item is a fact some row already holds, with a severity and the
  object it is about, so it cannot disagree with that row and cannot be dismissed. A failure that is not retried stays
  an item for 7 days. Whether an active Automation could send is asked of the send path itself, the same route and gate
  a send applies, so the list and the sends cannot drift.
- **A Workspace suspension and a Staff hold are not items.** They are states of the whole Workspace and stand in an alert
  above every page, whose text is the setter's message and whose button is the setter's action URL. A count of open items
  is never such an alert: side by side, the two read as one problem said twice.
- **It is a page of the Workspace**, with an entry in the navigation that is always there. With no item the page says that
  nothing needs attention, since a page reached from the navigation must say why it is empty. The entry stands after the
  sections where work is done, as it is none of them (ADR 0352).
- **The entry carries the count in a yellow badge**, one color whatever the severity, and nothing while there is none. When
  a narrow screen hides the sidebar, its burger carries a yellow dot, and the button's name says the count.
- **The overview says nothing of it.** The navigation does, on every page.
- **The count is the page's rows**, not the API's items: three Sending domains without DMARC are one row and count one.
- **One list, ordered by severity and then by age, with no color by severity.** Each row has a title that says what is wrong
  in one short sentence, and opens to what follows from it, how to fix it and every affected object.
- **Severity is what happens to sending now**: `blocked`, some mail does not go out at all; `degraded`, mail goes out
  later, in part or at risk; `notice`, sending is not hurt now. So a missing postal address is `blocked`, and a Sending
  domain without DMARC, whose bulk mail Gmail and Yahoo reject or spam-folder, is `degraded`.

## Considered options

- **The first block of the overview.** We did this and dropped it: with 17 kinds the block grew long and loud, and a summary
  on the landing page cannot explain problems of such different kinds.
- **A pointer on the overview**, first a sentence and then a yellow alert with the count. We did this and dropped it: the
  sentence was easy to pass over, and the alert repeated what the navigation says on every page.
- **An entry right below the overview, or a control in the header.** The first takes the second place of the sections for what
  is not one. The second adds an icon that says nothing while the page is empty.
- **Color by severity**: it alarms a marketer over a disabled Webhook endpoint as much as over stopped mail, and the order
  already puts what stops mail first.
- **Sections by severity or by area, with a filter**: few items are open at once, and the link of each row names its area.
- **Recommendations on the same page** (ADR 0164): a Recommendation has a state and is dismissed, while an item is a live
  fact. A dismissable advice next to a blocker teaches people to skip both.
