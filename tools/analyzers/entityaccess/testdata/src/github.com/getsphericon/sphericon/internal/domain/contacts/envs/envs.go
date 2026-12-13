// Package envs holds an ent client in a struct, as the test harness's environment does.
package envs

import "github.com/getsphericon/sphericon/ent"

type Env struct {
	DB *ent.Client
}
