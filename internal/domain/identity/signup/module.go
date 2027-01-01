// Package signup is the Sign-up (GLOSSARY, ADR 0030, ADR 0031, ADR 0102), a domain module of
// identity without a table, and every step that makes a User Verified: the Sign-up itself, with
// verification required or off, the verification link, the reset link of an Unverified User, an
// Owner made from a shell (ADR 0237), a provider sign-in that creates or takes over a User, and the
// completion of a pending sign-up. It sits above the users module and the Second factors, neither
// of which owns the Sign-up: each step writes the User's part through the users module's ...In
// functions, which hold the rules of the User's rows, and makes no Workspace.
//
// A person who joined none then names their Organization (Naming, ADR 0411), which makes, on one
// transaction, the Organization, the first Workspace with its Owner Membership, the Send cap it
// starts with (read from suspension's default Send cap, ADR 0067, ADR 0146) and its
// `workspace.create` Audit entry (memberships.Module.CreateWorkspaceIn); an Owner made from a shell
// gets the same at once. A Verified User's later Workspaces are internal/usecase/workspaceview's.
//
// The sign-in through a Sign-in provider is here whole (ADR 0111): the provider's answer, the
// Invitation the flow began from, the Sign-up items, the decision, the Second factor and the
// `user.login` entry, so its driver only turns what happened into a cookie or a redirect.
//
// It takes the raw client's transactions: a User and its first Workspace belong to no Workspace
// when the step starts, so there is no *scoped.Scoped to take.
package signup
