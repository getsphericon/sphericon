package automationstep

import (
	"database/sql/driver"
	"fmt"
	"uuid"
)

// ParseID reads an ID from its text.
func ParseID(s string) (ID, error) {
	u, err := uuid.Parse(s)
	return ID(u), err
}

// MustParseID is ParseID that panics on text that is not a UUID: for ids written in code.
func MustParseID(s string) ID { return ID(uuid.MustParse(s)) }

// String is the UUID's lowercase text.
func (id ID) String() string { return uuid.UUID(id).String() }

// IsZero reports whether id is no id: the zero UUID.
func (id ID) IsZero() bool { return id == ID{} }

// Compare orders ids by their bytes, as their text sorts.
func (id ID) Compare(other ID) int { return uuid.UUID(id).Compare(uuid.UUID(other)) }

// MarshalText writes the UUID's text, so a stored document and a map key carry the id as text.
func (id ID) MarshalText() ([]byte, error) { return uuid.UUID(id).MarshalText() }

// UnmarshalText reads the UUID's text.
func (id *ID) UnmarshalText(b []byte) error { return (*uuid.UUID)(id).UnmarshalText(b) }

// Value writes the id to a uuid column as its text.
func (id ID) Value() (driver.Value, error) { return id.String(), nil }

// Scan reads the id from a uuid column, which the driver hands over as its text.
func (id *ID) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return id.UnmarshalText([]byte(v))
	case []byte:
		return id.UnmarshalText(v)
	default:
		return fmt.Errorf("automationstep: cannot scan %T into an ID", src)
	}
}
