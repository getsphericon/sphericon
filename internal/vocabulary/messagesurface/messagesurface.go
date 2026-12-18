// Package messagesurface names the part of the product that asked for a send, as a send's origin
// and the Events of its message carry it. It is a leaf, so an Event and the contract's webhook data
// hold the type.
package messagesurface

// Surface is the part of the product that asked for a send: the kind of its Outbound message, or a
// Test send, which has none.
type Surface string

const (
	Broadcast     Surface = "broadcast"
	Automation    Surface = "automation"
	Transactional Surface = "transactional"
	Confirmation  Surface = "confirmation"
	Preference    Surface = "preference"
	// Test is a Test send of a Broadcast or a template, which has no Outbound message.
	Test Surface = "test"
)
