// Package topicreading is the use case that reads a Topic as its page in the console shows it: the
// Topic with the Automations and Broadcasts that belong to it (ADR 0276). The topics module knows none
// of them, so the read composes them here.
package topicreading

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/topics"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// Listed is a Topic with the kept Automations and Broadcasts that belong to it, each by id.
type Listed struct {
	Topic       *ent.Topic
	Automations []*ent.Automation
	Broadcasts  []*ent.Broadcast
}

// UseCase reads Topics with what belongs to them.
type UseCase struct {
	topics      *topics.Module
	automations *automations.Module
	broadcasts  *broadcasts.Module
}

// New builds the Topic page read.
func New(t *topics.Module, a *automations.Module, b *broadcasts.Module) *UseCase {
	return &UseCase{topics: t, automations: a, broadcasts: b}
}

// List is one page of the Workspace's Topics, each with its Automations and Broadcasts, read for the whole page at
// once.
func (u *UseCase) List(ctx context.Context, s *ent.Scoped, p pagination.Params, f topics.ListFilter) (pagination.Page[Listed], error) {
	page, err := u.topics.List(ctx, s, p, f)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	autos, bcasts, err := u.belongingTo(ctx, s, page.Items)
	if err != nil {
		return pagination.Page[Listed]{}, err
	}
	return page.Map(func(t *ent.Topic) Listed {
		return Listed{Topic: t, Automations: autos[t.ID], Broadcasts: bcasts[t.ID]}
	}), nil
}

// Get is one Topic with its Automations and Broadcasts. An unknown id is topics.ErrNotFound.
func (u *UseCase) Get(ctx context.Context, s *ent.Scoped, id int64) (Listed, error) {
	t, err := u.topics.Get(ctx, s, id)
	if err != nil {
		return Listed{}, err
	}
	autos, bcasts, err := u.belongingTo(ctx, s, []*ent.Topic{t})
	if err != nil {
		return Listed{}, err
	}
	return Listed{Topic: t, Automations: autos[t.ID], Broadcasts: bcasts[t.ID]}, nil
}

// belongingTo reads the Automations and the Broadcasts of the Topics, each keyed by the Topic's id.
func (u *UseCase) belongingTo(ctx context.Context, s *ent.Scoped, rows []*ent.Topic) (autos map[int64][]*ent.Automation, bcasts map[int64][]*ent.Broadcast, err error) {
	ids := make([]int64, len(rows))
	for i, t := range rows {
		ids[i] = t.ID
	}
	autos, err = u.automations.InTopics(ctx, s, ids)
	if err != nil {
		return nil, nil, err
	}
	bcasts, err = u.broadcasts.InTopics(ctx, s, ids)
	if err != nil {
		return nil, nil, err
	}
	return autos, bcasts, nil
}
