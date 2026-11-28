package applink

import (
	"slices"
	"strings"
)

// Page is a page of the app the Instance links to: a route of the SPA, written as
// src/routeTree.gen.ts names it (a `$name` segment is a parameter). Every Page is declared here,
// and a test holds each to that file, so a renamed route fails the build instead of a mailed link.
type Page struct {
	route string
}

// pages is every declared Page, in declaration order.
var pages []Page

// page declares the Page of route.
func page(route string) Page {
	p := Page{route: route}
	pages = append(pages, p)
	return p
}

// The pages of the app the Instance links to.
var (
	// Home is the app's start page.
	Home = page("/")
	// Login is the login page; a provider sign-in lands on it with a challenge or a refusal.
	Login = page("/login")
	// ForgotPassword asks for a password reset link.
	ForgotPassword = page("/forgot-password")
	// ResetPassword opens a mailed password reset link (its `token`).
	ResetPassword = page("/reset-password")
	// VerifyEmail opens a mailed verification link (its `token`).
	VerifyEmail = page("/verify-email")
	// ConfirmEmailChange opens a mailed email change link (its `token`).
	ConfirmEmailChange = page("/confirm-email-change")
	// DeleteAccount opens a mailed account deletion link (its `token`).
	DeleteAccount = page("/delete-account")
	// SigninNotMe undoes a provider account linked to a User by someone else (its `token`).
	SigninNotMe = page("/signin-not-me")
	// SigninPending asks the Sign-up items of a provider sign-up held for them (its `token`).
	SigninPending = page("/signin-pending")
	// AccountSecurity is the account's security settings: the Second factor, the Linked identities.
	AccountSecurity = page("/account/security")
	// Invitation opens an Invitation link; its parameter is the Invitation's token.
	Invitation = page("/invitations/$token")
	// LinkExpired is the neutral page of a short link whose URL is gone.
	LinkExpired = page("/link-expired")
	// Confirm is the double opt-in confirmation page (its `token`; none for a link of no Instance).
	Confirm = page("/confirm")
	// Unsubscribe is the unsubscribe confirmation page (its `token`, `channel` and `all`).
	Unsubscribe = page("/unsubscribe")
	// OAuthConsent is the OAuth consent screen, with the authorization request as its query.
	OAuthConsent = page("/oauth/consent")
)

// Pages is every Page the Instance links to.
func Pages() []Page { return slices.Clone(pages) }

// Route is the page's route as src/routeTree.gen.ts names it.
func (p Page) Route() string { return p.route }

// Link is the page with its parameters filled in order, each escaped as one path segment. A
// count of params other than the route's parameters is a programming error, and it panics.
func (p Page) Link(params ...string) Link {
	return fill(p.route, func(s string) bool { return strings.HasPrefix(s, "$") }, params)
}
