// Package adlinks is the link suffix of each ad platform (GLOSSARY: Link suffix, ADR 0425): the query
// parameters a Member pastes into the platform, which it appends to the address of every ad with its own
// placeholders filled. A visit that carries them is a paid Source (visitsource) of a named campaign.
//
// The platforms are data (links.yml): no code here, in the contract or in the frontend knows one of them
// from another (ADR 0319).
package adlinks

import (
	_ "embed"
	"slices"
	"sync"

	"go.yaml.in/yaml/v4"

	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitsource"
	"github.com/getsphericon/sphericon/internal/domain/contacts/stateless/visitstart"
	"github.com/getsphericon/sphericon/internal/vocabulary/sourcekind"
)

//go:embed links.yml
var data []byte

// Step is what a person does with a suffix in its platform.
type Step string

// The steps.
const (
	// Paste puts the suffix into the field.
	Paste Step = "paste"
	// NameCampaigns is Paste, and on each campaign its name in the custom parameter `campaignname`,
	// where the platform has no placeholder of it.
	NameCampaigns Step = "name_campaigns"
	// AddToAddress puts the suffix on the website address of each ad, with the field turned off.
	AddToAddress Step = "add_to_address"
)

// Link is the suffix of one ad platform.
type Link struct {
	ID     string `yaml:"id"`
	Name   string `yaml:"name"`
	Field  string `yaml:"field"`
	Step   Step   `yaml:"step"`
	Suffix string `yaml:"suffix"`
}

// All is the one list of the suffixes.
var All = sync.OnceValue(func() []Link {
	var links []Link
	if err := yaml.Unmarshal(data, &links); err != nil {
		panic("adlinks: links.yml: " + err.Error())
	}
	return links
})

// IsPaid reports whether visits tagged so are ads, by the rule of a Source over their address alone:
// their `utm_source`, `utm_medium` and the click ID parameter they carry, each "" when they have none.
func IsPaid(source, medium, clickID string) bool {
	campaign := map[string]string{"utm_source": source, "utm_medium": medium}
	if clickID != "" {
		campaign[clickID] = "1"
	}
	found, ok := visitsource.OfVisit(visitstart.Entry{Campaign: campaign}, nil, nil)
	return ok && slices.Contains([]sourcekind.Kind{sourcekind.PaidSearch, sourcekind.PaidSocial, sourcekind.PaidOther}, found.Kind)
}
