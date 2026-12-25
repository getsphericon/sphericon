package eetest

import "github.com/getsphericon/sphericon/ent"

// Seed creates a row for every test that calls it, so it gives the reason a test would.
func Seed(c *ent.Client) { // want Seed:"writes through helper"
	c.Tag.Create().SaveX() // want `^rule 10:`
}
