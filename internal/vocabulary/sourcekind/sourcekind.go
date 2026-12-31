// Package sourcekind names what brought a person to the site (GLOSSARY: Source, ADR 0425). It is a leaf, so the ent schema types the column with it.
package sourcekind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what a Source is. A Contact with no Source is unknown, which is no Kind: nothing was seen.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Kind string

const (
	// PaidSearch is an ad of a search engine.
	PaidSearch Kind = "paid_search"
	// PaidSocial is an ad of a social network.
	PaidSocial Kind = "paid_social"
	// PaidOther is an ad shown anywhere else, or by a platform that does not say where.
	PaidOther Kind = "paid_other"
	// OrganicSearch is an unpaid result of a search engine.
	OrganicSearch Kind = "organic_search"
	// OrganicSocial is an unpaid link in a social network.
	OrganicSocial Kind = "organic_social"
	// Email is a link in an email this Workspace did not send as a Broadcast or an Automation.
	Email Kind = "email"
	// Message is a link in a Broadcast or an Automation of this Workspace, on any Channel.
	Message Kind = "message"
	// AIAssistant is a link in an answer of an AI assistant.
	AIAssistant Kind = "ai_assistant"
	// Referral is a link on any other site.
	Referral Kind = "referral"
	// Direct is a visit that says nothing of what brought it.
	Direct Kind = "direct"
)

// Kinds is every Kind.
var Kinds = closedset.Order[Kind]{
	PaidSearch: 0, PaidSocial: 1, PaidOther: 2, OrganicSearch: 3, OrganicSocial: 4,
	Email: 5, Message: 6, AIAssistant: 7, Referral: 8, Direct: 9,
}

// Values is every Kind as a string, for the ent enum column typed with it.
func (Kind) Values() []string { return Kinds.Values() }
