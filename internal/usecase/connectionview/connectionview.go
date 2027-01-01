// Package connectionview is the use case that shows the Connections of a Workspace (ADR 0102, ADR 0327). The one status
// of a Connection covers its Warehouse feed and the reading of its ad spend too, which are kept above the modules that decide the rest of it.
package connectionview

import (
	"context"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/insights/warehousefeeds"
	"github.com/getsphericon/sphericon/internal/domain/sending/adspendreadings"
	"github.com/getsphericon/sphericon/internal/domain/sending/connections"
	"github.com/getsphericon/sphericon/internal/domain/sending/integrations"
	"github.com/getsphericon/sphericon/internal/domain/sending/stateless/connectionstatus"
	"github.com/getsphericon/sphericon/internal/kernel/pagination"
)

// UseCase reads and changes Connections, and answers each with its whole status.
type UseCase struct {
	connections  *connections.Module
	integrations *integrations.Module
	feeds        *warehousefeeds.Module
	adSpend      *adspendreadings.Module
}

// New builds the use case over the modules of the Connections and of what they are used for.
func New(accounts *connections.Module, senders *integrations.Module, feeds *warehousefeeds.Module, adSpend *adspendreadings.Module) *UseCase {
	return &UseCase{connections: accounts, integrations: senders, feeds: feeds, adSpend: adSpend}
}

// Accounts is connections.Module.Accounts.
func (u *UseCase) Accounts(ctx context.Context, s *scoped.Scoped) ([]connections.Account, error) {
	accounts, err := u.connections.Accounts(ctx, s)
	if err != nil {
		return nil, err
	}
	return accounts, u.tell(ctx, s, accounts)
}

// Page is connections.Module.AccountPage.
func (u *UseCase) Page(ctx context.Context, s *scoped.Scoped, p pagination.Params) (pagination.Page[connections.Account], error) {
	page, err := u.connections.AccountPage(ctx, s, p)
	if err != nil {
		return page, err
	}
	return page, u.tell(ctx, s, page.Items)
}

// Account is connections.Module.Account.
func (u *UseCase) Account(ctx context.Context, s *scoped.Scoped, id int64) (connections.Account, error) {
	account, err := u.connections.Account(ctx, s, id)
	return u.told(ctx, s, account, err)
}

// Details is connections.Module.Details.
func (u *UseCase) Details(ctx context.Context, s *scoped.Scoped, id int64) (connections.Details, error) {
	details, err := u.connections.Details(ctx, s, id)
	if err != nil {
		return details, err
	}
	details.Account, err = u.told(ctx, s, details.Account, nil)
	return details, err
}

// Update is integrations.Module.UpdateConnection.
func (u *UseCase) Update(ctx context.Context, s *scoped.Scoped, id int64, in connections.UpdateInput) (connections.Account, error) {
	account, err := u.integrations.UpdateConnection(ctx, s, id, in)
	return u.told(ctx, s, account, err)
}

// SetPaused is connections.Module.SetPaused.
func (u *UseCase) SetPaused(ctx context.Context, s *scoped.Scoped, id int64, paused bool) (connections.Account, error) {
	account, err := u.connections.SetPaused(ctx, s, id, paused)
	return u.told(ctx, s, account, err)
}

// CompleteOAuth is connections.Module.CompleteOAuth.
func (u *UseCase) CompleteOAuth(ctx context.Context, s *scoped.Scoped, callbackQuery string) (connections.Account, error) {
	account, err := u.connections.CompleteOAuth(ctx, s, callbackQuery)
	return u.told(ctx, s, account, err)
}

func (u *UseCase) told(ctx context.Context, s *scoped.Scoped, account connections.Account, err error) (connections.Account, error) {
	if err != nil {
		return account, err
	}
	accounts := []connections.Account{account}
	err = u.tell(ctx, s, accounts)
	return accounts[0], err
}

// tell adds to the accounts what a Member has to settle of their Warehouse feeds and of the readings of their ad
// spend: the same ones that Needs attention tells of.
func (u *UseCase) tell(ctx context.Context, s *scoped.Scoped, accounts []connections.Account) error {
	failing, err := u.feeds.ListFailing(ctx, s)
	if err != nil {
		return err
	}
	ids := lo.SliceToMap(failing, func(f warehousefeeds.Failing) (int64, struct{}) { return f.ConnectionID, struct{}{} })
	troubled, err := u.adSpend.ListTroubled(ctx, s)
	if err != nil {
		return err
	}
	unread := lo.SliceToMap(troubled, func(r adspendreadings.Troubled) (int64, struct{}) { return r.ConnectionID, struct{}{} })
	for i := range accounts {
		if lo.HasKey(ids, accounts[i].Connection.ID) {
			accounts[i] = accounts[i].WithTrouble(connectionstatus.TroubleWarehouseFeed)
		}
		if lo.HasKey(unread, accounts[i].Connection.ID) {
			accounts[i] = accounts[i].WithTrouble(connectionstatus.TroubleAdSpend)
		}
	}
	return nil
}
