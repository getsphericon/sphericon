// Package adspendorigin names where a row of ad spend came from (ADR 0427). It is a leaf, so the ent
// schema can type a column with it.
package adspendorigin

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Origin is where a row of ad spend came from. A row is replaced only by its own origin: two origins
// that give the same campaign and day are two rows.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new origin is added by adding its
// constant, then following the lint errors.
type Origin string

const (
	// File is a CSV file a Member loaded.
	File Origin = "file"
	// API is a request of the external API.
	API Origin = "api"
	// Manual is an entry a Member made for a campaign and a period.
	Manual Origin = "manual"
	// Connection is a Connection of an ad platform, which reads its campaigns' spend.
	Connection Origin = "connection"
)

var order = closedset.Order[Origin]{File: 0, API: 1, Manual: 2, Connection: 3}

// Values is every Origin, as an ent enum column takes them.
func (Origin) Values() []string { return order.Values() }
