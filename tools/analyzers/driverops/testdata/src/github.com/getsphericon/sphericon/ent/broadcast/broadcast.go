package broadcast

import "github.com/getsphericon/sphericon/ent"

const (
	FieldWorkspaceID = "workspace_id"
	FieldName        = "name"
)

func ID(int64) ent.Predicate    { return nil }
func Name(string) ent.Predicate { return nil }
