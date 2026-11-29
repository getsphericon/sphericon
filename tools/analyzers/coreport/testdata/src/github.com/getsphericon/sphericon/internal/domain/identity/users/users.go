package users

import "context"

type User struct{ ID string }

// Module fills passkeys.Users without naming it.
type Module struct{}

func (*Module) Prove(context.Context, *User) error { return nil }

// Brand fills emailtemplates.Brands, as brandkits.Module does too.
func (*Module) Brand(ctx context.Context, workspace string) (string, error) { return "", nil }

// Error is a core type converted to the universe's error, never checked.
type Error struct{}

func (*Error) Error() string { return "refused" }

func Fail() error { return &Error{} }
