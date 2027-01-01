package outboundmessages

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"entgo.io/ent/dialect/sql"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/ent/testsendreceipt"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages/testsendreceipts"
	"github.com/getsphericon/sphericon/internal/kernel/lifecycle"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// Keep an unmatched callback retryable during the provider call. A send interrupted before
// its acceptance was saved stops delaying unrelated notices after this interval.
const testSendInFlight = 5 * time.Minute

// finishTestSend replaces the pending receipt with the returned provider reference, or drops
// it when the send failed. Acceptance without an id leaves evidence of a possible Test send.
// A concurrent Erasure that deleted it wins.
func finishTestSend(ctx context.Context, s *scoped.Scoped, id int64, providerID string, accepted bool) error {
	if !accepted {
		_, err := s.TestSendReceipt().Delete().Where(testsendreceipt.ID(id), testsendreceipt.ProviderIDDigestIsNil()).Exec(ctx)
		return err
	}
	err := lifecycle.Latch(ctx, func(ctx context.Context) (bool, error) {
		changed, err := s.TestSendReceipt().Update().Where(testsendreceipt.ID(id), testsendreceipt.ProviderIDDigestIsNil()).
			SetProviderIDDigest(testsendreceipts.Message(providerID)).Save(ctx)
		return changed == 1, err
	})
	if errors.Is(err, lifecycle.ErrInvalidTransition) {
		return nil
	}
	return err
}

// TestSendMatch is the evidence for an unmatched callback's origin.
type TestSendMatch int

const (
	NoTestSend TestSendMatch = iota
	PossibleTestSend
	ConfirmedTestSend
)

// TestSendDestinations are those of addresses a Test send went to through the Integration, read
// together: for any other address MatchTestSend answers NoTestSend.
func (m *Module) TestSendDestinations(ctx context.Context, s *scoped.Scoped, integrationID int64, addresses []emailaddress.Address) (map[emailaddress.Address]bool, error) {
	byDigest := make(map[string]emailaddress.Address, len(addresses))
	for _, address := range addresses {
		byDigest[testsendreceipts.Destination(s.WorkspaceID(), address.String())] = address
	}
	sent := map[emailaddress.Address]bool{}
	if len(byDigest) == 0 {
		return sent, nil
	}
	digests, err := s.TestSendReceipt().Query().
		Where(testsendreceipt.IntegrationID(integrationID), testsendreceipt.DestinationDigestIn(slices.Collect(maps.Keys(byDigest))...)).
		Unique(true).Select(testsendreceipt.FieldDestinationDigest).Strings(ctx)
	if err != nil {
		return nil, fmt.Errorf("find test send receipts: %w", err)
	}
	for _, digest := range digests {
		sent[byDigest[digest]] = true
	}
	return sent, nil
}

// MatchTestSend resolves provider ids exactly, however old the receipt is: a receipt is kept as
// the send it identifies is (ADR 0215). A receipt for the same recipient and Integration with a
// different or missing id can rule out run evidence only.
func (m *Module) MatchTestSend(ctx context.Context, s *scoped.Scoped, ref EmailCallbackReference) (TestSendMatch, error) {
	receipts := s.TestSendReceipt().Query().Where(testsendreceipt.IntegrationID(ref.IntegrationID),
		testsendreceipt.DestinationDigest(testsendreceipts.Destination(s.WorkspaceID(), ref.Address.String())))
	now := m.now()
	digest := testsendreceipts.Message(ref.MessageID)
	if ref.MessageID != "" {
		// Prefer an exact match, then the latest pending receipt, then any accepted send.
		// Read one snapshot even if a sender is concurrently completing its receipt.
		receipts.Unique(false).Order(func(q *sql.Selector) {
			col := q.C(testsendreceipt.FieldProviderIDDigest)
			q.OrderExpr(sql.DescExpr(sql.And(sql.NotNull(col), sql.EQ(col, digest))), sql.DescExpr(sql.IsNull(col)))
		}, testsendreceipt.ByCreatedAt(sql.OrderDesc()))
	}
	receipt, err := receipts.Select(testsendreceipt.FieldProviderIDDigest, testsendreceipt.FieldCreatedAt).First(ctx)
	switch {
	case ent.IsNotFound(err):
		return NoTestSend, nil
	case err != nil:
		return NoTestSend, err
	case ref.MessageID == "":
		return PossibleTestSend, nil
	case receipt.ProviderIDDigest != nil && *receipt.ProviderIDDigest == digest:
		return ConfirmedTestSend, nil
	case receipt.ProviderIDDigest == nil && receipt.CreatedAt.After(now.Add(-testSendInFlight)):
		return PossibleTestSend, errors.New("test send awaiting a provider receipt")
	default:
		return PossibleTestSend, nil
	}
}
