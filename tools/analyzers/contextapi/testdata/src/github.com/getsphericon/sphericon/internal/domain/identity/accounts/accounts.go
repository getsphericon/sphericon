package accounts

import "github.com/getsphericon/sphericon/ent"

func Take(c *ent.Contact) {} // want `rule 5: accounts\.Take names ent\.Contact, an entity of contacts, a context above identity`
