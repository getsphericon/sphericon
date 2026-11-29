package example

import (
	"context"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/tag"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
)

func root(ctx context.Context, s *ent.Scoped) { _, _ = s.Workspace(ctx) }

const _ = tag.Table // want "internal/kernel/example reads Tag"

const _ = workspacestanding.Table // want "internal/kernel/example reads WorkspaceStanding"
