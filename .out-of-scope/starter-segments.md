# Starter Segments

A new Workspace has no Segments, and the New Segment page starts from an empty Condition. The app offers no ready
Segments, such as new, engaged, quiet, customers and lapsed customers: neither created in the Workspace nor picked on
that page to fill the form.

## Why this is out of scope

- **A fixed set fits one kind of product.** Customers and lapsed customers mean something to a store. A SaaS product
  asks who signed up and never started, or whose trial ends soon, and those are Events of its own that the app cannot
  know in advance.
- **A ready number reads as advice.** 180 days without an order is long for coffee and says nothing about furniture.
- **Little is common to all.** New, engaged and quiet Contacts are left, too few for a part of the interface of their
  own.

What fits a Workspace starts from its own data:

- a description becomes a Condition, over the Workspace's own Event actions, Custom fields and Tags (ADR 0139, #1667);
- a Recommendation proposes a Segment when a detector finds Contacts who stopped clicking (ADR 0164, #2805);
- an agent builds a Segment over MCP, with the `win-back` and `list-hygiene` prompts.

The first needs a model configured on the Instance and the Workspace owner's consent. Without them, a new Member still
starts from the empty form.

Revisit when Members of Workspaces without a model are seen to stop at the empty form. Start then from the three common
Segments.
