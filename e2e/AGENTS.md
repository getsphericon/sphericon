# End-to-end suite

End-to-end suite (ADR 0024, `e2e/` behind the `e2e` build tag, not part of `mise run test`):
`mise run test:e2e` rebuilds the checkout's `<PGDATABASE>_e2e` database, starts its own Mailpit and boots the
app in-process. `SPHERICON_E2E_HOLD=true mise run test:e2e` keeps the app and Mailpit up after the run (their URLs are
printed) until Ctrl-C, to inspect a failed scenario in the Mailpit UI. The app serves https with a certificate made
for the run (`tls.go`), which the process's default HTTP transport trusts: one-click unsubscribe exists only on an https URL. Scenarios are domain steps on
`e2e.Workspace` (`env.NewWorkspace(t).Ready()`, `ImportContacts`, `SendBroadcast`), one flat struct whose steps live in non-test files by concept
(`workspace.go`, `integration.go`, `contacts.go`, `broadcast.go`, `automation.go`, `consent.go`); `_test.go`
files hold only scenarios, and messages are authored as documents with `e2e.Paragraph(text)` or `e2e.ParagraphWithLink(text, label, href)`. Mail is observed only through
the Workspace's `Inbox`: one wait (`w.Inbox.Wait(e2e.Match{To, Subject})`) and one absence check
(`w.Inbox.RequireNone`); it deletes every message it saw on cleanup.

The application knows nothing of the suite (ADR 0193): what a scenario needs is the environment's.
DNS is the suite's own in-process server (`dns.go`), which `net.DefaultResolver` dials. A step that
adds a domain publishes the records the product shows for it (`AddVerifiedSendingDomain`,
`AddVerifiedJoinDomain`) before it verifies; a Contact's address is at one of the domains that have a
mail exchanger there (`w.NewRecipient()`, `recipientsDomain`, `ownersDomain`), or the Contact intake
refuses it as a domain without mail (ADR 0117).

<!-- full run -->
