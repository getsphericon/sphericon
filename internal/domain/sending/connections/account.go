package connections

import (
	"context"
	"errors"
	"slices"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/accountcheck"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
	"github.com/getsphericon/sphericon/internal/vocabulary/providers"
)

// Account is a Connection as the APIs show it: its row with the provider state, the messages sent
// through it over the last 24 hours, which count against its Provider limit, its one status
// (ADR 0327), its troubles, where it takes a new sender, and whether the account can be checked.
type Account struct {
	Connection *ent.Connection
	Sent24h    int
	Status     connectionstatus.Status
	// Troubles is what is wrong with one use of it alone, paused or held or not.
	Troubles   []connectionstatus.Trouble
	NewSenders NewSenders
	// CanCheck tells that a check of the account is not refused as unsupported.
	CanCheck bool
}

// Standing is what the provider last said about the account.
func (a Account) Standing() providerlimit.Standing { return providerlimit.StandingOf(a.Connection) }

// WithTrouble is the account with a trouble that a module above found.
func (a Account) WithTrouble(trouble connectionstatus.Trouble) Account {
	a.Troubles = append(slices.Clone(a.Troubles), trouble)
	a.Status = a.Status.Troubled()
	return a
}

// Accounts reads the accounts of the Workspace in name order.
func (m *Module) Accounts(ctx context.Context, s *scoped.Scoped) ([]Account, error) {
	rows, err := s.Connection().Query().Order(ent.Asc(connection.FieldName), ent.Asc(connection.FieldID)).
		Select(metadataFields...).All(ctx)
	if err != nil {
		return nil, err
	}
	return m.accountsOf(ctx, s, rows)
}

// AccountPage reads one page of accounts ascending by id, with the exact totals (ADR 0342).
// It selects the metadata only, which pagination.List cannot do.
func (m *Module) AccountPage(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[Account], error) {
	total, err := s.Connection().Query().Count(ctx)
	if err != nil {
		return pagination.Page[Account]{}, err
	}
	rows, err := s.Connection().Query().Order(ent.Asc(connection.FieldID)).
		Limit(p.PageSize).Offset(p.Offset()).Select(metadataFields...).All(ctx)
	if err != nil {
		return pagination.Page[Account]{}, err
	}
	accounts, err := m.accountsOf(ctx, s, rows)
	if err != nil {
		return pagination.Page[Account]{}, err
	}
	return pagination.NewPage(accounts, p, total), nil
}

// Account reads one account. An unknown id is ErrNotFound.
func (m *Module) Account(ctx context.Context, s *scoped.Scoped, id int64) (Account, error) {
	row, err := readConnection(ctx, s, id, metadataFields)
	return m.accountOrError(ctx, s, row, err)
}

// accountOrError is the account of the row a read or a write returned, or its error.
func (m *Module) accountOrError(ctx context.Context, s *scoped.Scoped, row *ent.Connection, err error) (Account, error) {
	if err != nil {
		return Account{}, err
	}
	accounts, err := m.accountsOf(ctx, s, []*ent.Connection{row})
	if err != nil {
		return Account{}, err
	}
	return accounts[0], nil
}

// accountsOf loads what the rows of a read or a write lack of their accounts.
func (m *Module) accountsOf(ctx context.Context, s *scoped.Scoped, rows []*ent.Connection) ([]Account, error) {
	accounts := make([]Account, len(rows))
	if len(rows) == 0 {
		return accounts, nil
	}
	if err := m.withStanding(ctx, s, rows...); err != nil {
		return nil, err
	}
	ids := lo.Map(rows, func(row *ent.Connection, _ int) int64 { return row.ID })
	sent, err := m.limits.Usage(ctx, s, ids...)
	if err != nil {
		return nil, err
	}
	offered, err := m.newSendersOf(ctx, s, rows)
	if err != nil {
		return nil, err
	}
	catalog, err := m.catalog.ObservedEntries(ctx)
	if err != nil {
		return nil, err
	}
	facts, err := m.statusFacts(ctx, s, catalog, rows)
	if err != nil {
		return nil, err
	}
	entries := lo.KeyBy(catalog, func(entry providercatalog.Entry) providers.ID { return entry.ProviderID })
	for i, row := range rows {
		rowFacts := facts[row.ID]
		status, troubles := connectionstatus.Of(rowFacts), rowFacts.Troubles()
		accounts[i] = Account{
			Connection: row, Sent24h: sent[row.ID], Status: status, Troubles: troubles, NewSenders: offered[i],
			CanCheck: accountcheck.Checkable(row.ExternalAccount != nil,
				errors.Is(entries[row.ProviderID].RequireAccountCheck(), providercatalog.ErrSetupUnsupported)),
		}
	}
	return accounts, nil
}
