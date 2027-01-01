package analyticsreport

import (
	"cmp"
	"context"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/contacts/visitors"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/reportday"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// RecentActivityItem is the latest human action of a Contact on the chosen Report day.
type RecentActivityItem struct {
	ContactID    int64  `sql:"contact_id"`
	ContactLabel string `sql:"contact_label"`
	Action       string
	OccurredAt   time.Time `sql:"occurred_at"`
}

type RecentActivity struct {
	Day   string
	Items []RecentActivityItem
}

var ErrReportDay = validation.Refuse("analytics: invalid report day", i18n.ErrorsReportDayInvalid)

func (m *UseCase) RecentActivity(ctx context.Context, s *scoped.Scoped, day string) (*RecentActivity, error) {
	window, err := m.days(ctx, s, reportday.Last(1))
	if err != nil {
		return nil, err
	}
	if day != "" {
		at, err := time.ParseInLocation(reportday.Format, day, window.Loc)
		if err != nil {
			return nil, ErrReportDay
		}
		window = reportday.Trailing(at, window.Loc, 1)
	}
	var actions []RecentActivityItem
	err = s.Event().Query().Where(event.ContactIDNotNil(), events.HumanOnly(),
		event.OccurredAtGTE(window.Since), event.OccurredAtLT(window.Until),
		event.ActionIn(slices.Concat([]string{orders.ActionCompleted, visitors.ActionPageView, systemevent.VisitStarted, systemevent.OnsiteFormClicked, systemevent.OnsiteFormClosed,
			systemevent.OnsiteFormSubmitted, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.SmsReceived, systemevent.TelegramReceived,
		}, lo.Values(systemevent.UnsubscribedActions))...)).
		Modify(func(sel *sql.Selector) {
			id := sel.C(event.FieldContactID)
			person := sql.Table(contact.Table)
			sel.Join(person).On(id, person.C(contact.FieldID)).On(sel.C(event.FieldWorkspaceID), person.C(contact.FieldWorkspaceID))
			// raw sql: PostgreSQL DISTINCT ON keeps the first Event in each Contact's ordered group.
			sel.SelectExpr(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("DISTINCT ON (").Ident(id).WriteString(") ").Ident(id)
			})).AppendSelectExprAs(sql.ExprFunc(func(b *sql.Builder) {
				b.WriteString("COALESCE(").Ident(person.C(contact.FieldEmail)).Comma().Ident(person.C(contact.FieldSubjectID)).Comma().Ident(person.C(contact.FieldPhone)).WriteString(", '')")
			}), "contact_label").AppendSelect(sel.C(event.FieldAction), sel.C(event.FieldOccurredAt)).
				OrderBy(id, sql.Desc(sel.C(event.FieldOccurredAt)), sql.Desc(sel.C(event.FieldID)))
		}).Scan(ctx, &actions)
	if err != nil {
		return nil, err
	}
	slices.SortFunc(actions, func(a, b RecentActivityItem) int {
		if order := b.OccurredAt.Compare(a.OccurredAt); order != 0 {
			return order
		}
		return cmp.Compare(a.ContactID, b.ContactID)
	})
	return &RecentActivity{Day: window.First(), Items: actions}, nil
}
