// Package noimport reaches the raw client through another package's struct and does not import ent
// itself: the rule reads the manifest of the package that declares the client's type.
package noimport

import "github.com/getsphericon/sphericon/internal/domain/contacts/envs"

func Bad(env *envs.Env) {
	_ = env.DB.Widget // want `rule 18: Widget is Workspace-owned`
}

func Good(env *envs.Env) {
	_ = env.DB.Person
}
