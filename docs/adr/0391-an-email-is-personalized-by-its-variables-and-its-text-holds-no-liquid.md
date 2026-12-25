---
status: accepted
build: done
---

# An email is personalized by its variables, and its text holds no Liquid

Amends [[0218-an-email-is-written-in-blocknote-and-rendered-to-html-in-go]] (a variable has a
fallback, a text holds no Liquid, and no condition is planned) and
[[0136-a-wait-for-event-keeps-the-event-that-ended-it-for-later-steps]] (how an email names a property
of an Event).

## Context

A variable of the editor had no text for a Contact without the value, so an author typed
`{{ first_name | default: "you" }}` into the text. A text is escaped whole, so that tag reached the
engine broken and the save failed with the engine's syntax error, while `{{ first_name }}` typed by
hand happened to work. A property of an Event could only be typed: the `{{` menu did not offer it.

## Decisions

- **A variable has an optional fallback**, a second prop beside its name, set in a popover on it. The
  server writes `{{ name | default: "fallback" }}`, and both the value and the fallback are escaped at
  send. A double quote ends a Liquid string and a backslash escapes in it, so a fallback holds neither, nor a brace or a line break, and
  it is at most 200 characters.
- **A text of the document holds no Liquid.** A text, a link's text, a button's text and an image's
  name and caption with `{{` or `{%` are refused at their path. Nothing is parsed. The render also
  writes every `{` of a text as a character reference, so two texts side by side make no tag.
- **The `{{` menu takes a property by its name.** A name typed under a source the message has
  (`event.properties.`, `awaited.<name>.properties.`, `http.<name>.body.`) is offered as a variable.
  A property whose name is no variable's name (a space, punctuation) cannot be put into an email.
- **An email has no conditions and no loops.** What differs for a group of Contacts is a message of
  its own to a Segment.

The subject and the preview text keep their merge tags, and so do the addresses of links, buttons and
images, and the messages of the other Channels.
