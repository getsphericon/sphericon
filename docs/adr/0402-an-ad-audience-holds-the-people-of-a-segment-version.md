---
status: accepted
build: done
---

# An Ad audience holds the people of a Segment version and nobody else

Builds on [[0316-a-segment-keeps-a-version-of-its-condition-for-each-edit-and-every-use-pins-one]] and
[[0350-each-subscription-and-import-stream-keeps-its-own-state-and-runs-in-the-background]]. Amends
[[0387-an-oauth-callback-is-verified-before-anything-is-answered-about-its-account]] (a Provider that signs no
callback).

## Context

A team that runs ads wants to show them to the people of a Segment, or to keep them away from people who already
bought. An advertising platform takes a list of hashed email addresses and phone numbers and finds its own users
among them. Exported by hand, such a list is old the next day, and a person who unsubscribes stays in it.

Passing people's data to an advertising platform is another purpose than writing to them. It needs its own
ground, which the app cannot know.

## Decisions

- **An Ad audience is a use of a Segment.** It names a Connection to an Ad platform and a Segment version, and
  the app keeps the list at the platform in step with it. A Segment has one Ad audience in a Connection.
- **It pins the version**, as every armed use does. An edit of the Segment changes nobody's ads until a Member
  with the permission takes the newer version. Archiving the Segment leaves the Ad audience at work.
- **Every sync sends the whole list, which takes the place of the one before.** The app keeps no record of who
  was sent. Whoever left the Segment, unsubscribed or was erased is absent from the next list, and that is how
  they leave the platform.
- **A person is left out when the Workspace may not market to them**: their email address or their phone number is
  suppressed or unsubscribed from everything, or they are in the Control group. One such address leaves the whole
  person out, not only that address. An Unsubscribe of one Topic or one source says nothing of ads and leaves
  nobody out.
- **Only hashes leave the Instance.** The adapter writes an address the way its platform does, hashes it and
  sends the hash. No other field of a Contact is sent.
- **A list is replaced once a day**, so a person is gone from it within 24 hours of leaving. The platform's own
  processing comes on top. A sync that failed is tried again each hour, and the console shows the age of the last list
  the platform took and processed, so that an old one is seen. A list still being processed, or one the platform
  failed to process, does not count: the people of the one before may still be there.
- **Someone answers for the ground.** Turning an Ad audience on takes a statement that the people of the Segment
  may be passed on to the platform for advertising. The Ad audience keeps who stated it and when, and the Audit
  log has an entry. Taking a newer version takes the statement again, since it is about other people.
- **It has a Permission of its own**, `ad_audiences:manage`, for Owners and Admins. Any Member sees the Ad
  audiences of a Segment.
- **Only a person turns one on, in the console.** `/api` and MCP offer no operation for it, as with the Consent
  statement ([[0268-marketing-email-on-a-saas-instance-is-armed-after-a-person-states-the-list-consented]]).
- **Turning it off deletes the list at the platform.** A list left there would hold people who unsubscribe later,
  with nothing to take them out. When the platform cannot delete it, because something there is built on it or
  the access is gone, the app says so and tries again each day. A Member may instead leave the list at the
  platform, which the Audit log records.
- **A platform that cannot replace a list takes the new one beside the one before.** The one before goes when
  the platform has processed the new one, so ads run on meanwhile, and the app reads the state each hour until
  then. When a list with people who left cannot be deleted, the app says so beside the state of the audience. The
  next list or the next deletion tries again. When the audience itself is gone from the platform and a list of it
  is not, the app looks for that list by the audience's name each day, or in an hour when the platform did not
  answer.
- **A platform that replaces a list in steps is not sent another before it is done.** It takes the new list in,
  which may last a day, and only then lets those who left be removed. The app stores what the adapter says is
  under way and gives it back with the next reading. For such a platform the next list waits up to two days: sent
  after 22 hours it would put the removal off again and again, and nobody would ever leave.
- **A Connection that Ad audiences use cannot be deleted.** While it is paused, or the platform refuses its
  credentials, nothing is synced and the console says that people who left stay in the list.
- **A Provider that signs no OAuth callback is authorized by the exchange.** Its manifest says so
  (`unsigned_callback`). The state still ties the callback to the Member and the attempt. The adapter then
  exchanges the code, asks the Provider whose tokens they are and refuses those of any account but the one the
  Member named. Only after that does the app look for a conflict, so what it says of a taken account is said to
  someone who holds the account. This is safe because such a Provider's new grant leaves the earlier ones
  working, which the manifest asserts too.
- **Revoking an authorization the Provider cannot take back** makes the app forget its tokens. The console tells the
  Member to end the access at the Provider.

## Considered options

- **Send who joined and who left.** It is less to send, and needs a record of who was sent, which is one more
  store of personal data. A change lost on the way would leave a person in the list for good. The smallest change
  some platforms take is larger than one person.
- **Follow the newest version of the Segment.** A Member who may edit Segments and not pass people on to a
  platform would do so by an edit.
- **Ask for the statement once per Workspace**, as for marketing email. That one is about a list the Workspace
  writes to; this one is about a transfer to a named platform, and the people differ by Segment.
- **Leave the list at the platform when the Ad audience is turned off.** It keeps running ads working, and breaks
  the promise to whoever unsubscribes afterwards.
- **An Automation Step that adds a person to a list.** It answers to an event at once. It can be added later
  beside this.

## Consequences

- A platform that shows ads only to a list of some size gets no shorter one: the app says that the Segment is too
  small and tries again at the next sync.
- A Workspace that is deleted or suspended stops its syncs. Its lists stay at the platform until their owner
  deletes them there.
- The platform's own copies, such as a list it built of people alike, are outside the app's reach.
