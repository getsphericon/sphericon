---
build: [4395, 4396, 4397, 4398, 4428]
---

# Ad spend is kept by campaign and day, and read beside Orders

Builds on [[0425-the-tracker-records-the-start-of-a-visit-and-a-contact-keeps-its-first-and-last-source]].

## Context

With the source of a person known, a marketer still cannot tell whether a campaign paid off: what it cost is in the ad
platform. A blogger or a billboard has no platform at all, and an agency's fee is in no ad account.

## Decisions

### Spend

- **One row for each origin, ad account, campaign and day**: the campaign's ID and name, the currency, the spend as an
  exact decimal ([[0405-money-is-an-exact-decimal-in-the-currencys-main-unit]]), impressions and clicks. The origin is a
  Connection, a file, the API or a Member's entry. The day is the ad account's own.
- **A campaign goes by its ID, else by its exact name.** Within one origin, account and day, a row with only the name and a
  row with an ID and that name are one campaign, so one replaces the other. A name that several IDs have is refused,
  and so is such a pair among entries by hand, as entries that overlap.
- **Origins and accounts add up.** The same spend given to two of them counts twice, so the preview of a file and the form of
  an entry warn the person when another origin or account holds spend of the campaign on those days. Only a Connection
  replaces what another origin gave, where a Member chose so.
- **Writing it takes the Permission `ad_spend:manage`**, which an owner and an admin hold; reading it is any Member's. The
  scope `ad_spend:write` is granted only by a person who holds it
  ([[0061-access-to-an-operation-is-declared-in-the-contract]]).
- **It comes from four doors**: a Connection of an ad platform, a CSV file, the external API, and an entry by hand for a
  campaign and a period, spread evenly over its days. The last three need no adapter, so any platform works from the start.
- **A Connection reads each day anew the last 30 days**, since platforms correct their figures. A row sent again replaces
  the one before. A campaign and day the platform no longer reports goes to zero and keeps its row.
- **The reading is off until a Member turns it on**, and the first read takes the history the platform tells.
- **A choice about spend given twice holds for the places it was made for**: the origin and the ad account that the
  Member was shown. A read, of the history or of a day, that meets spend a person gave for the same campaigns and days in a
  place without a choice waits, and shows the place. The Member chooses to replace that spend or to add the two up, and
  later reads do the same there without asking. Replace deletes nothing of a place it was not chosen for, and a
  choice names the places it was made about: it is refused when the read waits for others by then. A place with
  another ad account is shown too, since an exported file may write the same account in another way.
- **A platform that only asks to wait is told of as a failure** once no period was read whole for three days.
- **Reading spend is a Capability of a Connection**, with state and runs as an Import stream has
  ([[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]). A Connection of audiences
  gains it beside them. The app names no platform
  ([[0319-the-app-has-no-code-for-a-particular-provider]]).

### A file undone at once

- **Each loaded file is a load**: when, which Member, how many rows it gave. A Member with `ad_spend:manage`, or a token
  with `ad_spend:write`, undoes it whole. The rows that are still of the load are deleted, in one transaction with one
  record in the Audit log.
- **The values that its rows had replaced do not come back.** To keep them would be to keep every version of the spend,
  for a mistake that loading the earlier file again mends. The confirmation says before the undo how many rows go and how
  many of them had replaced an earlier one, so a row remembers, when the load writes it, whether one was there.
- **A row is of the load that gave it last, also when the values were the same.** Were a repeated row left to the
  earlier load, undoing that one would take rows that the later file gives too. No other origin writes a row of a file, since each keeps its own, so a load only loses rows: to a later file, to a
  deletion, or to a Connection that replaces them.
- **The undo names the number of rows that was confirmed**, and is refused when the load has another left by then. As a load
  only loses rows, the same number is the same rows.
- **A load is one transaction**, so none is seen half done and a failed one leaves nothing. A file without a right row makes
  none.
- **Rows from before the loads were kept belong to none**: they stay, and are deleted as before
  ([[0200-until-1-0-a-migration-keeps-no-data-of-earlier-releases]]).
- **A load outlives the Member who made it** and then names nobody; the Audit log keeps the name
  ([[0050-a-user-deletes-themself-at-once-and-the-audit-log-keeps-their-name]]).

### The report

- **It has a row for each campaign**: spend, impressions, clicks, new Contacts, new buyers, Orders, revenue, cost of a new
  buyer and return on ad spend.
- **An Order belongs to the last source before it** that is not direct, within the Ad window: 30 days by default, set by the
  Workspace. This is read when the report is, from the visits and the Orders, so a change of the window or a visit stitched
  later changes the whole past alike.
- **Definitions.** A new Contact counts by its first source, on the day it came. A new buyer is a person with their first
  Order in the period. Revenue is by the Order's day, less refunds and cancellations. Cost of a new buyer is spend divided
  by new buyers; return is revenue divided by spend.
- **A campaign is matched** by `utm_id`. A visit without one is matched by an ID in `utm_campaign`, else by the exact name.
  A `utm_id` that no spend has rules out every campaign with an ID, so the name beside it matches only spend that has no
  ID at all.
- **A name that several campaigns have matches none of them.** What came by it has a row of its own. Once that has an
  Order, the cost of a new buyer and the return of each campaign with the name are unknown, and the report says why.
- **The names are those of all the Workspace's spend, whatever its day**, so a visit is of the same campaign in every
  report, whatever its period and the Ad window. A name that a later campaign uses again is then of several, in the
  reports of the past too, and only `utm_id` tells them apart.
- **What does not match has rows of its own**: visits without a campaign, and spend without visits. A campaign with visits
  and no spend says the spend is unknown, not zero.
- **Currencies are not converted.** Spend is shown in each currency, and return only where spend and revenue share one.
- **It is a report apart from that of messages.** An Order may stand in both, under two rules. Each names its rule and
  says that the two are not added up. The credit of messages does not change (ADR 0064).

How it is built:

- **The source of an Order is found by the rule that finds a Contact's own**, over the visits and the leads in the window
  before it, from the newest back. Nothing is kept on the Order. The cost is that of the Orders in the period, not of the
  Workspace's Contacts or its history.
- **A cost of a new buyer is shown as a return is**: only where all the spend known is in the Reporting currency. An Order
  in another currency is in no figure and is listed.
- **A day of an ad account counts as the Report day of the same date**, though the two may begin at different hours.
- **An Order that has no source but a direct one in its window has a row of its own**, beside the visits without a
  campaign.
- **The database groups the visits of the period by what they call their campaign**, so millions of them are read. The
  report takes the 10,000 most visited campaigns, since anybody can send a visit, and says when there are more: one that
  only visits name may be missing then, and none is said to have no visits.
- **The names of all the spend are read by a loose scan of an index**, one probe for each campaign and not each day.
- **Campaigns without any spend are joined by the names that the visits of the same report give.**
- **A campaign with an Order by a visit before the period is not said to have no visits**: its links carry their tags.

### The Warehouse feed

- **One more table, `ad_spend`**, with an integer ID that stays with its account, campaign and day, so a corrected figure
  replaces its row by the contract that stands ([[0417-a-warehouse-feed-writes-a-workspaces-data-into-the-customers-own-database]]).
  Visits are there as Events, with a view.

## Considered options

- **Click IDs instead of `utm_id`.** To turn one into a campaign takes a request to each platform, and the click may be gone.
- **Write the tags into the ad platform.** It needs the right to change the customer's ads.
- **One report for ads and messages with one winner for each Order.** It would change what a message has earned whenever an
  ad is clicked.
- **Keep the source on the Order.** The past would hold several meanings after each change of the window.

## Consequences

- A recent campaign looks worse than it is until its people buy. Revenue by the day the customer came is a later view.
- Each Instance needs access of its own to a platform's API: for Google Ads a Google Cloud project, for Meta Ads an app
  with `ads_read`. This is read from their docs and tried on a real account before each adapter is built.
