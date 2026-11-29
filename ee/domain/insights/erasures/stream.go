package erasures

import (
	"context"
	"fmt"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
	"github.com/getsphericon/sphericon/internal/kernel/publicid"
)

// ErasureRows fetches one page of the Workspace's Erasure Export stream.
func (m *Module) ErasureRows(ctx context.Context, s *ent.Scoped, after exportstream.Cursor, n int) ([]exportstream.ErasureRow, error) {
	rows, err := s.Erasure().Query().
		Where(predicate.Erasure(exportstream.Seek(after))).
		Order(exportstream.Order).
		Limit(n).
		All(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]exportstream.ErasureRow, len(rows))
	for i, e := range rows {
		if out[i], err = m.erasureRow(e); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// erasureRow is the stream's row of an Erasure, its hashes opened with the cipher: a hash that does
// not open fails the page rather than leave the row out or hand out ciphertext.
func (m *Module) erasureRow(e *ent.Erasure) (exportstream.ErasureRow, error) {
	email, err := m.open(e.EmailHashEncrypted)
	if err != nil {
		return exportstream.ErasureRow{}, err
	}
	phone, err := m.open(e.PhoneHashEncrypted)
	if err != nil {
		return exportstream.ErasureRow{}, err
	}
	return exportstream.ErasureRow{
		ID:         publicid.ID(e.ID),
		ContactID:  publicid.Ptr(e.ContactID),
		SubjectID:  e.SubjectID,
		VisitorIDs: e.VisitorIds,
		EmailHash:  email,
		PhoneHash:  phone,
		ErasedAt:   e.ErasedAt.UTC(),
		CreatedAt:  e.CreatedAt.UTC(),
		UpdatedAt:  e.UpdatedAt.UTC(),
	}, nil
}

// open is a sealed hash in the clear; nil for none.
func (m *Module) open(sealed *string) (*string, error) {
	if sealed == nil {
		return nil, nil
	}
	hash, err := m.cipher.Decrypt(*sealed)
	if err != nil {
		return nil, fmt.Errorf("open an erasure hash: %w", err)
	}
	return new(string(hash)), nil
}
