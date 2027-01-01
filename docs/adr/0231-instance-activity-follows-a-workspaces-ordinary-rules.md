---
build: [2419, 2420, 4535]
---

# Instance activity follows a Workspace's ordinary rules

> Builds on [[0225-staff-choose-a-workspace-for-instance-activity-events]] (the Activity Workspace).

ADR 0225 records how Users and Workspaces adopt the app as Events in a Workspace Staff select. It
was built as exceptions to the rules every Workspace follows: a recording path of its own through
the event bus, Events kept in part when their Contact goes, and a Workspace that cannot be deleted
while it is selected. The Instance is meant to use that Workspace as any customer uses theirs, so
that what it records about its own Users meets the rules a customer meets.

## Decision

- **Ordinary events, one ordinary consumer.** The module that owns each fact of ADR 0225 publishes
  it as an ordinary domain event (a Workspace created, a Sending domain verified, an Automation
  created or published, a Broadcast created or started sending; the Sign-up facts already are).
  Instance activity is one consumer of those events (ADR 0101), as the Notices are. It records
  each fact in the Activity Workspace through the ordinary Event intake, the one Collect uses. The
  event bus, the intake and Erasure know nothing of Instance activity.
- **The selection is read when a fact is handled.** A selection takes effect for facts handled
  after the change. A fact handled in the moments after Staff change the Workspace goes to the new
  one.
- **The Activity Workspace is deleted like any other.** Deleting it clears the selection and stops
  collection, and the Instance audit log records the change. Staff need not clear the selection
  first.
- **A User is an ordinary Contact**, identified as a customer's server identifies its users: a `subject_id` of
  `user:<id>`, and the email as a verified one. So a person the Workspace knew by email before, from a form of the
  site, is the same Contact after the Sign-up, a Merge works as for anyone, and the Workspace can mail its Users, put
  them in Segments and start Automations on what they do. The prefix keeps a User ID apart from the ids of another
  service tracked into the same Workspace.
- **The email is given once the User has proved it.** Anyone can sign up with another person's address
  ([[0030-email-verification-gates-access]]), and the Unverified User pruned later would take that person's Contact
  along. So a Sign-up not completed has no Contact, and its Event names none. An accepted Invitation lets a User in and
  proves no address ([[0158-an-invitation-link-verifies-an-address-but-proves-nothing]]): that Contact has no email
  until the address is proved. If another Contact holds the address by then, it is left out with a warning, as for any
  customer ([[0265-the-customers-server-replaces-a-contacts-email-and-phone-and-its-opt-outs-follow-them]]), and a
  Member may merge the two.
- **Marketing email needs the User's own consent**: the optional Sign-up item marked as consent to the operator's
  mailings ([[0062-sign-up-items-the-operator-sets-and-every-decision-is-recorded]]). Agreeing
  gives the Contact its email consent, and taking it back in the account settings unsubscribes it. An item left unticked
  takes back nothing the person agreed to elsewhere.
- **An Event names the Workspace it came from and its Organization.** A User may belong to several, so the two belong to
  the Event and not to the Contact, and cannot be added to past Events later.
- **User deletion erases the Contact first.** The Contact keeps a reference to its User, which only the Instance sets
  and nothing shows. Its one use is the deletion: it finds the Contact in every Workspace that was ever selected, runs
  an ordinary Erasure of each, and then deletes the User. The foreign key refuses the opposite order. What the person
  did before the Sign-up goes too, and an opt-out stays, as after any Erasure. A Merge keeps the reference, and
  refuses two Contacts that each have one. A fact the system caused with no User keeps its Event, which has no
  Contact.

## Considered options

- **An Internal Contact**: a Contact of a kind of its own, with the reference to the User and no `subject_id` or email,
  which could not be merged. We did this and dropped it. It kept User IDs apart from a customer's ids, which the prefix
  does as well, and each thing a customer does with a Contact needed an exception: mail, the join with a subscriber, the
  Identify from the browser.
- **Find the Contacts of a deleted User by `subject_id` alone.** It needs a history of the Workspaces ever selected.
- **Mark a whole Workspace as internal.** It is a Workspace like any other, with the Contacts of the site beside the
  Users.
- **A User reference on every Event.** An Event belongs to its Contact and goes with it, so the
  reference on the Contact suffices.
- **Delete the User first, then erase.** A reference to a deleted User would point at nothing
  until the erasure ran. A cascade would delete the Contact row past the steps of Erasure.
- **Keep the activity facts of a deleted User without identity.** It kept adoption counts, at the
  price of an Erasure that differs from every other Workspace's.
