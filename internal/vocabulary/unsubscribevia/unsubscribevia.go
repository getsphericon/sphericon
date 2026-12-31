// Package unsubscribevia names how an Unsubscribe was recorded. It is a leaf, so the ent schema types the column with it.
package unsubscribevia

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Via is the way an Unsubscribe was recorded.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Via string

const (
	// Keyword is a text message's stop keyword.
	Keyword Via = "keyword"
	// Button is a button of a message.
	Button Via = "button"
	// Block is a block of a message.
	Block Via = "block"
	// Link is the unsubscribe link.
	Link Via = "link"
	// OneClick is a one-click request of the mail client.
	OneClick Via = "one_click"
	// RefusedSend is a send the Destination refused.
	RefusedSend Via = "refused_send"
	// Manual is a member.
	Manual Via = "manual"
	// API is the external API.
	API Via = "api"
	// Imported is an import.
	Imported Via = "imported"
	// AddressChange is an address change carrying the refusal over.
	AddressChange Via = "address_change"
	Merge         Via = "merge"
	// Action is an automation's action.
	Action Via = "action"
)

var order = closedset.Order[Via]{Keyword: 0, Button: 1, Block: 2, Link: 3, OneClick: 4, RefusedSend: 5, Manual: 6, API: 7, Imported: 8, AddressChange: 9, Action: 10, Merge: 11}

// Values is every Via as a string, for the ent enum column typed with it.
func (Via) Values() []string { return order.Values() }
