---
build: [1435, 1436]
---

# A sending Broadcast is cancelled, and a deactivated Automation ends its Enrollments

## Context

Nothing the Workspace controlled stopped a send in progress. A Broadcast left `sending` only by ending or
failing, and Unschedule works only from `scheduled`; a Broadcast found wrong while it went out kept going,
unless a Staff hold or a suspension paused the whole Workspace (ADR 0007). Deactivating an Automation stopped
new Enrollments, and every Enrollment already in it walked on and sent its remaining steps, so a wrong step kept
reaching people for as long as its waits lasted.

A stop has to be as easy to reach as the mistake was to make: a person or an agent who finds a bad
send must be able to end it without first being trusted to send.

## Decisions

### Cancel a sending Broadcast

- **Cancel** moves a Broadcast from `sending` to **`cancelled`**, a final state. It is a state move
  outside an editor, a compare-and-swap on the state alone (ADR 0046, ADR 0119). Unschedule stays the
  way back from `scheduled` to draft.
- **It stops what has not started.** No Recipient without an Outbound message gets one after the move; a message
  already claimed or handed to the provider goes out, since a provider cannot be called back. Only a send that
  still waits for its slot under the Provider limit has its claim withdrawn: nothing of it has left
  ([[0409-the-connections-bucket-alone-sets-the-pace-of-a-send]]). Cancel answers how many Recipients were left
  unsent.
- **On `site` it also ends the messages already sent**, and is offered after the send too
  ([[0361-a-site-message-is-sent-when-it-is-stored-and-ends-when-its-source-is-stopped]]).
- **Its figures stay derived.** The Recipients of a cancelled Broadcast that have no Outbound message
  are counted as `cancelled`; it has no `pending`. No row is written for them.
- **A hold does not change it**: a held Broadcast is `sending`, and Cancel ends it like any other.
- **Cancel only narrows reach, so it is authoring, not send-class**: `broadcasts:write`, and over MCP
  it is listed without `mcp:send`. A Connection that cannot send can still stop a send.
- There is **no Pause and Resume**. Resume would arm a send again, a second state would meet holds
  and deferrals, and the need behind it, fixing a mistake and reaching the rest, is a new Broadcast to
  a Segment (ADR 0266).

### Deactivate ends the Enrollments in flight

- **Deactivate always ends them** ([[0212-deactivating-an-automation-ends-its-enrollments]]): new Enrollments
  stop and every active one moves to `exited` at that moment, so no waiting step of theirs sends; a message
  already claimed goes out. The live Site messages the Automation sent end too (ADR 0361).
- **The console says how many Enrollments are active** before it, and Deactivate answers how many it ended.
- **It stays authoring** (`automations:write`): it only narrows reach.
- An Automation has **no Pause** of its own. Resuming in-flight Enrollments later would release sends
  whose moment has passed, which a Publish of a fixed version does not do.

## Considered options

- **Deactivate asking whether the active Enrollments finish or end.** An Automation that stops taking new
  Contacts while the ones in it walk on is a case only one vendor covers; it would come back as an operation of
  its own, not as an option of Deactivate (ADR 0212).
