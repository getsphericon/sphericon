// Package topicreading is the use case that reads a Topic as its page in the console shows it: the
// Topic with the Automations that belong to it (ADR 0276). The topics module knows none of them, so
// the read composes the two here. Broadcasts join the page the same way.
package topicreading

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Listed is a Topic with the kept Automations that belong to it, by id.
type Listed struct {
	Topic       *ent.Topic
	Automations []*ent.Automation
}

// UseCase reads Topics with what belongs to them.
type UseCase struct {
	topics      *topics.Module
	automations *automations.Module
}

// New builds the Topic page read.
func New(t *topics.Module, a *automations.Module) *UseCase {
	return &UseCase{topics: t, automations: a}
}

// Alone is a Topic a write answered, with nothing listed under it: a write's answer shows the Topic
// itself.
func Alone(t *ent.Topic) Listed { return Listed{Topic: t} }

// List is one page of the Workspace's Topics, each with its Automations, read for the whole page at
// once.
func (u *UseCase) List(ctx context.Context, s *ent.Scoped, p pagination.Params, f topics.ListFilter) (pagination.Page[Listed], error) {
	page, err := u.topics.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	by, err := u.automationsOf(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(t *ent.Topic) Listed { return Listed{Topic: t, Automations: by[t.ID]} }), nil
}

// Get is one Topic with its Automations. An unknown id is topics.ErrNotFound.
func (u *UseCase) Get(ctx context.Context, s *ent.Scoped, id int64) (Listed, error) {
	t, err := u.topics.Get(ctx, s, id)
	if err != nil {
		return Listed{}, err
	}
	by, err := u.automationsOf(ctx, s, []*ent.Topic{t})
	if err != nil {
		return Listed{}, err
	}
	return Listed{Topic: t, Automations: by[t.ID]}, nil
}

func (u *UseCase) automationsOf(ctx context.Context, s *ent.Scoped, rows []*ent.Topic) (map[int64][]*ent.Automation, error) {
	ids := make([]int64, len(rows))
	for i, t := range rows {
		ids[i] = t.ID
	}
	return u.automations.InTopics(ctx, s, ids)
}
