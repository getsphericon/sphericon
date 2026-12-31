// Package adspendoverlap is what a Workspace holds of the same ad spend twice (ADR 0427): the places it was given
// to, and what a Member wants done about it. It is a leaf, so the ent schema types its columns with it.
package adspendoverlap

import "github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"

// Place is where spend was given: an origin and an ad account of it, empty for none.
type Place struct {
	Origin    adspendorigin.Origin
	AccountID string
}

// Elsewhere is a place, an origin and an account of it, that holds spend of the same campaigns on the
// same days as some rows of another place. The two are added up, which may count one spend twice.
type Elsewhere struct {
	Origin adspendorigin.Origin `json:"origin"`
	// AccountID is empty for the rows of no account.
	AccountID string `json:"account_id"`
	// Campaigns are the first of the campaigns, in alphabetical order, and MoreCampaigns how many there
	// are beyond them.
	Campaigns     []string `json:"campaigns"`
	MoreCampaigns int      `json:"more_campaigns"`
}

// Place is the place alone.
func (e Elsewhere) Place() Place { return Place{Origin: e.Origin, AccountID: e.AccountID} }

// Choice is what the reads of a Connection do with spend that a person gives, by hand, by file or through the API,
// for the same campaigns and days.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Choice string

const (
	// Replace removes the spend a person gave as the Connection's comes in.
	Replace Choice = "replace"
	// Add keeps both, which are added up.
	Add Choice = "add"
)

// Settled is the choice a Member made for a place they were shown. It holds for every read from then on, and for no
// other place.
type Settled struct {
	Origin    adspendorigin.Origin `json:"origin"`
	AccountID string               `json:"account_id"`
	Choice    Choice               `json:"choice"`
}
