package audit

import "github.com/getsphericon/sphericon/ent"

// An Enterprise module has the core's contexts.
func Note(b *ent.Broadcast) {} // want `rule 5: audit\.Note names ent\.Broadcast, an entity of orchestration, a context above contacts`
