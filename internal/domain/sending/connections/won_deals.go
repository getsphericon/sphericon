package connections

import (
	"context"
	"time"

	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/connection"
	"github.com/getsphericon/sphericon/ent/connectionimportstream"
	"github.com/getsphericon/sphericon/ent/connectiontopicsubscription"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/eventrecording"
	"github.com/getsphericon/sphericon/internal/domain/sending/providercatalog"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
	"github.com/getsphericon/sphericon/internal/vocabulary/orderorigin"
)

// errNoWonDeals refuses the setting on a Connection whose deals the app does not hear of.
var errNoWonDeals = validation.RefuseField(fieldname.CountWonDeals, "connections: the provider reports no won deals", i18n.ErrorsConnectionNoWonDeals)

// orderOrigin is the origin of the Orders that the account of row reports: the same for every Connection
// to the account. It is empty while the account is not known.
func orderOrigin(row *ent.Connection) orderorigin.Origin {
	account := StableAccountID(row)
	if account == "" {
		return orderorigin.Origin{}
	}
	return orderorigin.Origin{System: string(row.ProviderID), Store: account}
}

// DealOrdersOf says since when the won deals of row's account are Orders (ADR 0426), nil when they are not.
func DealOrdersOf(row *ent.Connection) *eventrecording.DealOrders {
	origin := orderOrigin(row)
	if row.WonDealsCountedSince == nil || origin.Validate() != nil {
		return nil
	}
	return &eventrecording.DealOrders{Origin: origin, Since: *row.WonDealsCountedSince}
}

// dealOrders reads DealOrdersOf of the Connection id in the transaction that applies what a stream of it
// read, so a page read before the setting was turned off makes no Order after it.
func dealOrders(id int64) func(context.Context, *scoped.Scoped) (*eventrecording.DealOrders, error) {
	return func(ctx context.Context, ts *scoped.Scoped) (*eventrecording.DealOrders, error) {
		row, err := readConnection(ctx, ts, id, dealFields)
		if err != nil {
			return nil, err
		}
		return DealOrdersOf(row), nil
	}
}

var dealFields = []string{
	connection.FieldProviderID, connection.FieldExternalAccount, connection.FieldProviderAccountID, connection.FieldWonDealsCountedSince,
}

// countWonDeals turns the setting of the Connection id on or off in update, on the transaction s. It
// counts from now on, and one that is on already keeps the moment it counts from.
func (m *Module) countWonDeals(ctx context.Context, s *scoped.Scoped, id int64, on bool, update *scoped.ConnectionScopedUpdateOne) error {
	if !on {
		update.ClearWonDealsCountedSince()
		return nil
	}
	// Held, so that of two saves at once the later keeps the moment of the first.
	row, err := lockConnection(ctx, s, id)
	if err != nil || row.WonDealsCountedSince != nil {
		return err
	}
	if !m.reportsWonDeals(ctx, row) {
		return errNoWonDeals
	}
	// A CRM tells the time of a winning in whole seconds, so one of this very second counts.
	update.SetWonDealsCountedSince(m.now().UTC().Truncate(time.Second))
	return nil
}

// reportsWonDeals says whether the Provider of row tells of the won deals of its account.
func (m *Module) reportsWonDeals(ctx context.Context, row *ent.Connection) bool {
	return m.manifestOf(ctx, row.ProviderID).GetDataSource().GetWonDeals() && orderOrigin(row).Validate() == nil
}

// dealsArrive says whether what tells of the deals of row's account is on. The manifest of a CRM does not
// say which topic or stream does: every topic of one is of deals, and so is every stream of Events. Without a
// manifest, while the executor cannot be reached, nothing says that they do not arrive.
func (m *Module) dealsArrive(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (bool, error) {
	manifest := m.manifestOf(ctx, row.ProviderID)
	if manifest == nil {
		return true, nil
	}
	source := manifest.GetDataSource()
	reception := source.GetReceiveEvents()
	if reception.GetMode() == v1.EventReceptionMode_EVENT_RECEPTION_MODE_DIRECT && len(source.GetSubscriptionTopics()) == 0 {
		// The Member gives the service the address by hand: whether what its callbacks are checked by is saved
		// here is all there is to see.
		stored, err := readConnection(ctx, s, row.ID, []string{connection.FieldReceptionVerificationEncrypted})
		if err != nil {
			return false, err
		}
		settings, err := m.savedReception(stored)
		if err != nil || providercatalog.HoldsReceptionSecrets(reception, settings.Verification) {
			return err == nil, err
		}
	}
	subscribed, err := s.ConnectionTopicSubscription().Query().
		Where(connectiontopicsubscription.ConnectionID(row.ID), connectiontopicsubscription.Active(true)).Exist(ctx)
	if err != nil || subscribed {
		return subscribed, err
	}
	streams := lo.FilterMap(source.GetImportStreams(), func(stream *v1.ImportStream, _ int) (string, bool) {
		return stream.GetId(), stream.GetReader() == v1.ImportReader_IMPORT_READER_EVENTS
	})
	if len(streams) == 0 {
		return false, nil
	}
	// A stream is read on from the end of its import.
	return s.ConnectionImportStream().Query().Where(
		connectionimportstream.ConnectionID(row.ID), connectionimportstream.StreamIDIn(streams...),
		connectionimportstream.Or(connectionimportstream.ReconcileAtNotNil(), connectionimportstream.ImportStateEQ(importstream.InProgress)),
	).Exist(ctx)
}

// WonDeals is what a Member is told of the setting "Count won deals as Orders" of a Connection.
type WonDeals struct {
	// Arriving says that what tells of the account's deals is on. Without it the setting counts nothing.
	Arriving bool
	// WithoutOrder is how many deals won since the setting was turned on made no Order, for want of an
	// amount or a currency an Order takes.
	WithoutOrder int64
	// OtherOrders says that the Workspace has Orders of another origin: a purchase that both report counts
	// twice, for the app matches none of them.
	OtherOrders bool
}

// wonDeals is nil of a Connection that neither hears of won deals nor counts them.
func (m *Module) wonDeals(ctx context.Context, s *scoped.Scoped, row *ent.Connection) (*WonDeals, error) {
	if row.WonDealsCountedSince == nil && !m.reportsWonDeals(ctx, row) {
		return nil, nil
	}
	var told WonDeals
	origin := orderOrigin(row)
	others, err := m.orders.OtherOrigins(ctx, s, origin)
	if err != nil {
		return nil, err
	}
	told.OtherOrders = others
	told.Arriving, err = m.dealsArrive(ctx, s, row)
	if err != nil {
		return nil, err
	}
	if row.WonDealsCountedSince != nil {
		without, err := m.orders.WonWithoutOrder(ctx, s, origin, *row.WonDealsCountedSince)
		if err != nil {
			return nil, err
		}
		told.WithoutOrder = int64(without)
	}
	return &told, nil
}
