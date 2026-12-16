---
status: accepted
build: [2886, 2887, 2888]
---

# An Automation's structure is checked with warnings that block nothing

## Context

Publish refuses an Automation a step of which cannot run. It says nothing of one that runs and does the wrong
thing: a cart reminder that goes to people who have already paid, or one sent the second the cart is filled.

## Decisions

- **The editor and the Publish dialog warn of three structures**:
  - a cart, checkout or product view Event as the Trigger, and no exit or goal that a completed Order meets;
  - the same Trigger, and a send Step reached with no wait before it;
  - `Order Completed` as the Trigger, a send Step reached with no wait before it, and an entry policy that leaves
    a later Order out: it reads as an order confirmation, which every Order should get.
- **A warning blocks nothing.** The author may mean it, and Publish goes on without a further question.
- **It is not Needs attention.** It is a property of a definition someone wrote, not a fault that appeared, and
  an author who means it could never clear the item.
- **It is computed from the definition and stored nowhere.** `/api` and MCP return the warnings with the draft
  and on Publish.
- **No fix is offered.** The warning names the Step or the setting to look at.

## Considered options

- **Refusing Publish.** These are practices, not errors.
- **Finding a branch no Contact can reach.** A Condition's truth depends on data the definition does not have.
