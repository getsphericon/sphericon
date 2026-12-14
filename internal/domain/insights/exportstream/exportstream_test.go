package exportstream_test

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"pgregory.net/rapid"

	"github.com/getsphericon/sphericon/internal/domain/insights/exportstream"
)

func cursorGen() *rapid.Generator[exportstream.Cursor] {
	return rapid.Custom(func(t *rapid.T) exportstream.Cursor {
		micros := rapid.Int64Range(0, 4_000_000_000_000_000).Draw(t, "micros")
		id := rapid.Int64Range(1, 1<<62).Draw(t, "id")
		return exportstream.Cursor{At: time.UnixMicro(micros), ID: id}
	})
}

// A token read back is the position it was issued for, or a consumer would resume elsewhere.
func TestCursorRoundTrips(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		c := cursorGen().Draw(t, "cursor")

		got, err := exportstream.ParseCursor(c.String())

		require.NoError(t, err)
		assert.Truef(t, got.At.Equal(c.At), "%v came back at %v", c, got.At)
		assert.Equal(t, c.ID, got.ID)
	})
}

// The cursor after a row sorts strictly after it and before anything later, so a page
// neither repeats its last row nor skips one that shares its instant.
func TestFollowingIsTheNextPositionOfTheSameInstant(t *testing.T) {
	rapid.Check(t, func(t *rapid.T) {
		c := cursorGen().Draw(t, "cursor")

		next := c.Following()

		assert.Truef(t, next.At.Equal(c.At), "%v is followed by %v", c, next)
		assert.Equal(t, c.ID+1, next.ID)
	})
}

// Whatever arrives as a cursor is either a position or the one refusal, never a panic.
func FuzzParseCursor(f *testing.F) {
	f.Add("")
	f.Add(exportstream.Cursor{At: time.UnixMicro(1_700_000_000_000_000), ID: 42}.String())
	f.Add("not-a-cursor")
	f.Add("MTox")
	f.Fuzz(func(t *testing.T, token string) {
		c, err := exportstream.ParseCursor(token)
		refusedCleanly := err == nil || errors.Is(err, exportstream.ErrBadCursor)
		require.Truef(t, refusedCleanly, "%q: unexpected error %v", token, err)
		noPositionWithAnError := err == nil || c.IsZero()
		require.Truef(t, noPositionWithAnError, "%q: a position and an error together", token)
	})
}

// The row check is what keeps a stream's encoder and the published contract one thing.
func TestValidateRowRefusesADriftedRow(t *testing.T) {
	const ok = `{"id":"1","action":"a","properties":{},"contactId":null,"visitorId":null,"visitorNamespace":null,"subjectId":"",` +
		`"email":null,"phone":null,"occurredAt":"2026-01-01T00:00:00Z","createdAt":"2026-01-01T00:00:00Z","updatedAt":"2026-01-01T00:00:00Z"}`
	err := exportstream.ValidateRow(exportstream.EventsSchema, []byte(ok))
	require.NoErrorf(t, err, "a conforming row is refused: %v", err)
	drifted := map[string]string{
		"an undeclared key":   `{"extra":1,` + ok[1:],
		"a missing key":       `{"id":"1"}`,
		"a wrongly typed key": `{"id":"1","action":7,` + ok[len(`{"id":"1","action":"a",`):],
	}
	for name, row := range drifted {
		err := exportstream.ValidateRow(exportstream.EventsSchema, []byte(row))
		assert.Errorf(t, err, "%s passes", name)
	}
}

// A row names its properties in camelCase, as every other response of the API does (ADR 0222): a
// snake_case row of the earlier contract is refused.
func TestValidateRowRefusesASnakeCaseRow(t *testing.T) {
	const snake = `{"id":"1","action":"a","properties":{},"contact_id":null,"visitor_id":null,"visitor_namespace":null,"subject_id":"",` +
		`"email":null,"phone":null,"occurred_at":"2026-01-01T00:00:00Z","created_at":"2026-01-01T00:00:00Z","updated_at":"2026-01-01T00:00:00Z"}`
	err := exportstream.ValidateRow(exportstream.EventsSchema, []byte(snake))
	require.Error(t, err)
}

type licensedExport struct{}

func (licensedExport) Licensed() bool { return true }

func TestEditionStreamsAreAbsentWithoutTheirReaders(t *testing.T) {
	streams := exportstream.New(licensedExport{}, nil, nil, nil)

	_, err := streams.Audit(t.Context(), nil, "bad cursor", 1)
	require.ErrorIs(t, err, exportstream.ErrNotOffered)

	_, err = streams.Erasures(t.Context(), nil, "bad cursor", 1)
	require.ErrorIs(t, err, exportstream.ErrNotOffered)
}
