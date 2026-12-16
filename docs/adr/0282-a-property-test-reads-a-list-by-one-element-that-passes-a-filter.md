---
status: accepted
build: [2874, 2875, 2876, 2877, 2878]
---

# A property test reads a list by one element that passes a filter

> Amends [[0133-a-trigger-exit-or-goal-matches-an-event-by-its-action-and-properties]],
> [[0153-a-conditions-event-test-filters-the-events-it-counts-by-their-properties]] and
> [[0180-a-property-test-runs-in-postgres-as-one-sql-json-path]] (a property that holds a list failed
> every test).

## Context

An Event's `products` is a list of objects. A property test reads a top-level key and fails on a list, so a
Trigger cannot say "an order that holds product Y". The `order` test of
[[0162-a-condition-tests-a-contacts-orders-and-their-lines]] asks whether any of the Contact's Orders held
it, not whether this one does.

Two tests on a list can be read in two ways. Over an order of one Y and three Z, "product Y" and "quantity
over 1" are both true of the list and of no line in it.

## Decisions

- **A property filter gains a list test**: the key of a list and a filter of its elements. It holds when at
  least one element passes the whole filter, so every test in it is about the same element.
- **The filter has the operators of any property filter**, under `and`, `or` and `not`, over the element's own
  keys. Over a list of plain values it tests the element itself.
- **Two list tests are two questions**, which different elements may answer, and the editor says so.
- **It stays two-valued.** A key that is missing, holds no list or holds an empty one fails the test, and a
  `not` over it holds: "no element is Y" is true of an order with no products.
- **One level.** An element's own list is not entered.
- **It is taken wherever a property filter is**: a Trigger, an exit, a goal, a Wait for event, a Rule's tests of
  its Event, an `event` leaf and an `awaited` copy. It compiles to the same SQL/JSON path, whose filter applies to
  one element at a time.

## Considered options

- **A path with a wildcard, `products[].id`, as a key.** Two such tests would match different elements, which
  is the error above, with nothing on the screen to show it.
- **"Every element" and a count.** "Every" holds for an empty list, which surprises, and nobody has asked for
  either.
- **An Event per line.** It multiplies the history and every count of the action.
