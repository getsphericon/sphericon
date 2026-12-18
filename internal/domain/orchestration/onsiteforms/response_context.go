package onsiteforms

import (
	"github.com/getsphericon/sphericon/internal/kernel/bounds/onsiteformsbounds"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/onsiteformdef"
)

// ResponseContext describes the page and visit entry of a Visitor with Tracker consent.
type ResponseContext struct {
	Page          string
	EntryReferrer string
	EntryCampaign onsiteformdef.EntryCampaign
}

func (c ResponseContext) addTo(properties map[string]any) error {
	if err := validation.MaxLength(fieldname.Context+"."+fieldname.Page, c.Page, onsiteformsbounds.ResponsePageMaxLength); err != nil {
		return err
	}
	if err := validation.MaxLength(fieldname.Context+"."+fieldname.EntryReferrer, c.EntryReferrer, onsiteformsbounds.ResponseEntryReferrerMaxLength); err != nil {
		return err
	}
	if c.Page != "" {
		properties["page"] = c.Page
	}
	if c.EntryReferrer != "" {
		properties["entryReferrer"] = c.EntryReferrer
	}
	if c.EntryCampaign != (onsiteformdef.EntryCampaign{}) {
		properties["entryCampaign"] = c.EntryCampaign
	}
	return nil
}
