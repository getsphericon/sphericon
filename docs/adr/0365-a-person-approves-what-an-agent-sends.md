---
build: done
---

# A person approves what an agent sends, each time or, for one address, in advance

Builds on [[0016-mcp-surface-projection-of-external-api]] (the send lock) and
[[0132-what-an-injected-agent-could-do-is-bounded-by-origin-marks-an-egress-lock-and-review]] (what a send over
MCP needs).

## Context

`mcp:send` is given once, on the consent screen, and holds for every send after it. An agent that
misread its task, or that text in the data steered, could then mail a whole Segment with nobody
looking. Many clients ask before a tool call, but by their own settings, and they show the arguments
(an id and a time), not what would be sent and to how many.

Since protocol 2026-07-28 a tool's answer may be a question: the client shows it and repeats the call
with the person's answer. Google's Workspace servers ask this way before an email leaves for anyone but
the user, and "approval" is the word agent tools share for it.

## Decision

- **Over `/mcp`, what an agent sends to another person needs an Approval.** An agent connected by
  consent and an API token are asked alike; a script without a person uses `/api`.
- **The User may approve messages to one address in advance**, by a Persistent approval: the scope
  `mcp:persistent_approval`, given on a box of its own under the send box, off by default, or put on an
  API token. A client cannot ask for it and the metadata does not name it.

  | The agent                                                                                                                                         | No Persistent approval | With one |
  | ------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------- | -------- |
  | schedules a Broadcast, publishes an Automation or a Rule                                                                                          | asks                   | asks     |
  | sends a Transactional email, a Confirmation request or a Test send to another address, or edits a Template that a Transactional send already uses | asks                   | sends    |
  | sends a Transactional email with copies, or changes an Organization                                                                               | asks                   | asks     |
  | sends a Test send to its User's own address, writes a draft, unschedules                                                                          | does                   | does     |

- **A Persistent approval is of mail to one address.** So it does not cover a Transactional email with copies,
  whose question names every copy, the reply address and every file in full
  ([[0397-a-transactional-email-carries-copies-a-reply-address-and-files]]), nor any change of an Organization:
  an Invitation is mail to another person, and who has access matters no less
  ([[0412-an-organization-token-manages-workspaces-and-people-never-data]]).
- **An Event an agent records asks nobody.** The Automation it starts was approved when it was
  published. The rule is about what the agent sends itself and what it changes in mail that goes out.
- **The question says what would happen, in the server's words**: the name, the channel, the count and
  the time in the Workspace's time zone; what starts an Automation and how many messages it holds; the
  address, the Template, the subject and what the agent fills in; the new hosts; the console's page. A
  client may fold a long question (one shows three lines), so what matters most comes first. It is read
  through `/api` as the caller, so a token that may send but not read is refused. The server puts no
  Contact's name in it.
- **What cannot be sent is refused before anyone is asked**: a Broadcast its review refuses or that has no
  recipients, a draft that Publish would refuse, a revision that is not the current one, a Transactional
  email `/api` refuses (its Template, addresses, variables or files).
- **An Approval holds for one call.** The state the client carries is sealed and names the token, the
  tool, the arguments and the revisions that were shown, a Broadcast's Segment version among them: the
  agent can edit the Segment while the question waits. It ends in an hour. The approved call takes an
  Idempotency-Key from it when the agent named none, so a repeat sends nothing more. The revisions are
  read again just before the call and not in its transaction, so an edit in the moment between is not
  caught.
- **A refusal is an answer.** The agent is told not to try again unless the person asks. Nothing is
  written and nothing is counted.
- **A client that can show no question sends nothing.** The answer names the console's page, and for one
  address the Persistent approval.
- **An Approval given through a client makes no host known** (ADR 0132). The server learns what the
  client says, not who said it.

Two parts of the MCP specification are left as they were, on purpose:

- `/mcp` does not check `Origin`. The check keeps a web page from using a session the browser holds, and
  `/mcp` takes a Bearer token and no cookie.
- A call that lacks a scope is a tool error, not a 403 challenge: the list already leaves out what the
  token may not call.

## Considered options

- **Trust the client to ask.** It is a setting of the client, and it cannot show a count or a new host.
- **Offer "always allow" in the question**, as Google does. For a Broadcast one careless answer would open
  every Segment; for one address the box says the same, where the person decides about the whole access.
- **Ask through a page of the console** (a URL question). It proves who answered, and costs a page, a
  stored request and a trip to the browser for every email. The answer in the client is worth less, which
  is why it makes no host known.
- **Store the questions.** The seal, the hour and the Idempotency-Key bound an answer without a table.

## Consequences

- `mcp:send` stays the first lock: without it the send tools are not listed and nothing asks.
- An Agent connection made before this asks from now on; nothing is taken from it.
- An agent that sends needs the read scope of what it sends.
- The site contract's word for the decision on an authorization request is consent, not approval.
- Glossary: **Approval**, **Persistent approval**.
