package scopegen

import "fmt"

// scopesExtension is where an operation declares the scopes its credential needs.
const scopesExtension = "x-required-scopes"

// RequiredScopes are the scopes the operation declares; an operation must declare them.
func RequiredScopes(op Operation) ([]string, error) {
	scopes, declared, err := op.Strings(scopesExtension)
	if err != nil {
		return nil, err
	}
	if !declared {
		return nil, fmt.Errorf("%s declares no %s: declare its scopes in TypeSpec, an empty list for none", op, scopesExtension)
	}
	return scopes, nil
}
