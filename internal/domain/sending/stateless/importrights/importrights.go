// Package importrights decides what the import of a stream takes of its caller, by the kind of
// record the stream reads.
package importrights

// Kind is what a stream reads.
type Kind int

const (
	// Unknown is a stream the Provider no longer offers, or one of a kind not known here.
	Unknown Kind = iota
	Customers
	Events
	Orders
)

// Rights is what an import takes beyond managing its Connection.
type Rights struct {
	// Contacts is the right to import Contacts.
	Contacts bool
	// Events is the right to write Events.
	Events bool
}

// Of is what the import of a stream of kind takes. An Unknown one may bring either, so it takes
// both.
func Of(kind Kind) Rights {
	switch kind {
	case Customers:
		return Rights{Contacts: true}
	case Events:
		return Rights{Events: true}
	case Orders:
		return Rights{}
	case Unknown:
	}
	return Rights{Contacts: true, Events: true}
}
