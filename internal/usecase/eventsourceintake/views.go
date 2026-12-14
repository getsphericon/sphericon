package eventsourceintake

import (
	"context"

	"github.com/getsphericon/sphericon/ent"
)

// ActionPageView and ActionScreenView are the actions of a page and a screen view. `page.view` is the
// one the tracker records for a page (packages/analytics trackPageView); `screen.view` is its twin for an app screen.
const (
	ActionPageView   = "page.view"
	ActionScreenView = "screen.view"
)

// The properties of a page's Event, as the tracker records them.
var pageProperties = []string{"url", "path", "title", "referrer"}

// page records `page.view` with the URL, path, title and referrer of the page, as the tracker does.
func (u *UseCase) page(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	props := map[string]any{}
	for _, key := range pageProperties {
		if v, ok := in.Message.Properties[key]; ok {
			props[key] = v
		}
	}
	return u.record(ctx, s, in, ActionPageView, props)
}

// screen records `screen.view` with the name of the screen.
func (u *UseCase) screen(ctx context.Context, s *ent.Scoped, in Input) (Result, error) {
	props := map[string]any{}
	name := in.Message.Name
	if name == "" {
		name, _ = in.Message.Properties["name"].(string)
	}
	if name != "" {
		props["name"] = name
	}
	return u.record(ctx, s, in, ActionScreenView, props)
}

// ignore answers a call type the Event source takes and deliberately never records.
func ignore(reason string) call {
	return func(context.Context, *ent.Scoped, Input) (Result, error) {
		return Result{Outcome: Ignored, Reason: reason}, nil
	}
}
