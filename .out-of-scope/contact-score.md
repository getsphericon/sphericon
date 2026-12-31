# Contact Score

The app gives a Contact no Score: no points for Events and attributes, no number a Condition compares, and no Event when
a Contact crosses a threshold. Lead scoring, engagement scoring and points an Automation adds are the same request.

## Why this is out of scope

- **A Condition covers the common case.** "Did X at least N times in the last D days" is a Condition today, with a filter
  on the Event's properties, and groups combine several of them. A Segment, a Rule and a Branch read it.
- **Much of the market has none.** Klaviyo, Braze and Customer.io have no score built from rules. Scores by rules are common
  in tools for B2B sales, such as HubSpot, ActiveCampaign and Salesforce Account Engagement.
- **It is costly to do right.** Computed at each read, it is one count per component for every Contact of the Workspace.
  Kept as a counter, it drifts when a rule changes, an Event arrives late or two Contacts merge.

What is lost: a sum of weak signals of different kinds, a ranking of Contacts, and levels such as hot, warm and cold. A
customer who computes a number elsewhere can write it to a Custom field, which a Condition compares.

Revisit when Workspaces ask for a ranking or for a sum of signals that a Condition cannot say.

## Prior requests

- #4446: "Spec: a Score computed from Events and attributes (ADR 0129)"
