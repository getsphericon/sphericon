// Package authorkind names who wrote a change to an authored object (GLOSSARY: Author, ADR 0132):
// the one list the author tables store and the contracts' AuthorKind carries. It is a leaf, so the
// ent schema types the author tables' kind with it.
package authorkind

// Kind is what wrote a change.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md). A new kind (ADR 0139's
// assistant) is added by adding its constant, then following the lint errors, which name each
// switch that does not handle it, and those of `mise run generate`, where goverter maps it to the
// contract's AuthorKind.
type Kind string

const (
	// User is a User in the app, in their own session.
	User Kind = "user"
	// APIToken is the Workspace's API token, or a User's Personal token, named with its User.
	APIToken Kind = "api_token"
	// Connection is a Connection, named with the User it acts for and its client's self-declared
	// name and host.
	Connection Kind = "connection"
)

// all is every kind, in the order of the closed list.
var all = []Kind{User, APIToken, Connection}

// Values is every kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string {
	values := make([]string, len(all))
	for i, k := range all {
		values[i] = string(k)
	}
	return values
}
