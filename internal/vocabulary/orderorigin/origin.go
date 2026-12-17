// Package orderorigin names the external system and account that issued an order.
package orderorigin

import (
	"errors"
	"fmt"
	"strings"
)

// Feed is the path by which a Workspace receives facts about an origin.
type Feed string

const (
	Direct    Feed = "direct"
	Forwarded Feed = "forwarded"
)

// Origin is the issuing system and its stable store or account, independent of any Connection.
type Origin struct {
	System string `json:"system"`
	Store  string `json:"store"`
}

// Validate checks the components without normalizing external identifiers.
func (o Origin) Validate() error {
	if !validPart(o.System) || !validPart(o.Store) {
		return errors.New("order system and store must both be non-empty identifiers of at most 255 bytes without surrounding whitespace")
	}
	return nil
}

func validPart(part string) bool {
	return part != "" && part == strings.TrimSpace(part) && len(part) <= 255 && !strings.ContainsRune(part, 0)
}

// Rule selects the authoritative feed for an origin.
type Rule struct {
	System string `json:"system"`
	Store  string `json:"store"`
	Feed   Feed   `json:"feed"`
}

// Origin identifies the orders to which the rule applies.
func (r Rule) Origin() Origin { return Origin{System: r.System, Store: r.Store} }

// ValidateRules checks a replacement set before saving it.
func ValidateRules(rules []Rule) error {
	seen := make(map[Origin]bool, len(rules))
	for _, rule := range rules {
		o := rule.Origin()
		if err := o.Validate(); err != nil {
			return err
		}
		if rule.Feed != Direct && rule.Feed != Forwarded {
			return fmt.Errorf("unknown authoritative order feed %q", rule.Feed)
		}
		if seen[o] {
			return fmt.Errorf("there is more than one authoritative feed for system %q and store %q", o.System, o.Store)
		}
		seen[o] = true
	}
	return nil
}
