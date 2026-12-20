// Package eventsending queues what a consumer of a domain event sends outward from the event's
// envelope alone: the webhook deliveries and the Notices.
//
// Erasure purges the queued jobs that name a Contact, but river never deletes a running one, and
// these consumers do not load the Contact, so a consumer already running when the Erasure starts
// would queue sends with the Contact's data after the Erasure committed. A send about a Contact is
// therefore queued in a transaction that reads the Contact under FOR SHARE (contactlock.Module.Shared)
// and queues nothing once it is gone. An Erasure locks the Contact (contactlock.Module.Lock, FOR NO
// KEY UPDATE) in its first step, holds it to its commit and purges the queued jobs in between
// (events.QueuePurger). FOR SHARE conflicts with that lock, so the consumer either waits for the
// Erasure and finds the Contact gone, or commits its sends first and the Erasure, waiting for it,
// purges them as it does any queued job. A read of the Contact outside the transaction that queues,
// or one under FOR KEY SHARE (which Lock leaves free), would leave a window.
//
// What this does not close, and QueuePurger lists: from the consumer's commit to the Erasure's purge
// its sends are queued and river may fetch one, a running send is not purged, and one that fails is
// retried with the Contact's data; and an event that names its Contact only by a destination has no
// Contact row to lock.
package eventsending

import (
	"context"
	"fmt"

	"github.com/riverqueue/river"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactlock"
	"github.com/getsphericon/sphericon/internal/domain/identity/noticedelivery"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobextension"
)

type UseCase struct {
	bus           *events.Bus
	notices       *noticedelivery.Module
	locks         *contactlock.Module
	subscriptions *webhookendpoints.Subscriptions
}

func New(bus *events.Bus, notices *noticedelivery.Module, locks *contactlock.Module, subscriptions *webhookendpoints.Subscriptions) *UseCase {
	return &UseCase{bus: bus, notices: notices, locks: locks, subscriptions: subscriptions}
}

// QueueWebhooks queues one delivery job per enabled endpoint of s's Workspace that receives the
// delivery, job building each from its endpoint and the delivery's body, in one transaction of the bus. It queues none when
// the Contact the delivery names is gone (see the package comment). The endpoints are read first, so
// an event that no endpoint receives takes no lock on its Contact.
func (u *UseCase) QueueWebhooks(ctx context.Context, s *ent.Scoped, d events.WebhookDelivery, job func(e *ent.WebhookEndpoint, body []byte) river.JobArgs) error {
	return u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		endpoints, err := u.subscriptions.Subscribed(ctx, ts, d)
		if err != nil || len(endpoints) == 0 {
			return err
		}
		if present, err := u.present(ctx, ts, d.ContactID); err != nil || !present {
			return err
		}
		body, err := d.Body(ctx)
		if err != nil {
			return err
		}
		for _, e := range endpoints {
			if err := q.Enqueue(ctx, job(e, body), nil); err != nil {
				return err
			}
		}
		return nil
	})
}

// QueueNotices issues the Notices ev, an event of the Workspace s is the scope of, calls for
// (noticedelivery.Module.Issue) and queues the job of each, job building it, in one transaction of
// the bus: none when they are about a Contact that is gone (see the package comment).
func (u *UseCase) QueueNotices(ctx context.Context, s *ent.Scoped, ev events.DomainEvent, job func(n noticedelivery.Notice) river.JobArgs) error {
	notices, err := u.notices.Issue(ctx, ev)
	if err != nil || len(notices) == 0 {
		return err
	}
	// An event's Notices are about one Contact or none: the Notify that produces them names one.
	about := lo.Uniq(lo.FilterMap(notices, func(n noticedelivery.Notice, _ int) (int64, bool) {
		return n.ContactID, n.Delivery == noticedelivery.DeliveryAboutContact
	}))
	if len(about) > 1 {
		return fmt.Errorf("the Notices of %s are about %d Contacts, one at most", ev.EventName(), len(about))
	}
	return u.bus.WithinScopedEnqueueTx(ctx, s, func(ts *ent.Scoped, _ events.Publisher, q events.Enqueuer) error {
		if len(about) == 1 {
			if present, err := u.present(ctx, ts, about[0]); err != nil || !present {
				return err
			}
		}
		for _, n := range notices {
			if err := q.Enqueue(ctx, job(n), nil); err != nil {
				return err
			}
		}
		return nil
	})
}

// QueueAccountNotices is QueueNotices for an event of an account, which belongs to no Workspace and
// names no Contact: its Notices are queued through the river client of the job that runs this, with
// no scope and no lock.
func (u *UseCase) QueueAccountNotices(ctx context.Context, ev events.DomainEvent, job func(n noticedelivery.Notice) river.JobArgs) error {
	notices, err := u.notices.Issue(ctx, ev)
	if err != nil {
		return err
	}
	return jobextension.QueueEach(ctx, notices, job)
}

// present reports whether the Contact is in the Workspace, reading it under FOR SHARE to the end of
// the transaction. contactID 0 names no Contact and is present.
func (u *UseCase) present(ctx context.Context, s *ent.Scoped, contactID int64) (bool, error) {
	if contactID == 0 {
		return true, nil
	}
	return u.locks.Shared(ctx, s, contactID)
}
