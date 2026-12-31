package resources

import (
	"io"
	"strconv"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/customfield"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/sitelinks"
	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// contactImportReportURL is the path the browser follows to download an import's refused rows'
// report: the contract's SiteContactImports report under the /ui prefix (ADR 0138).
func contactImportReportURL(l contactimports.ReportLink) string {
	return sitelinks.ContactImportsReport(strconv.FormatInt(l.WorkspaceID, 10), strconv.FormatInt(l.ImportID, 10), l.Token).String()
}

// contactImportMapping is the mapping of an import in the contract's shape: each column by its
// kind, and the choices for every row.
func contactImportMapping(c Converter, v contactimports.View) siteapi.ContactImportMapping {
	columns := make([]siteapi.ContactImportColumn, len(v.Mapping.Columns))
	for i, col := range v.Mapping.Columns {
		columns[i] = contactImportColumn(c, col)
	}
	return siteapi.ContactImportMapping{
		Columns:          columns,
		DecimalSeparator: c.ContactImportDecimalSeparator(v.Mapping.DecimalSeparator),
		DefaultCountry:   convert.NilNonZero[siteapi.NilCountryCode](siteapi.CountryCode(v.Mapping.DefaultCountry)),
		Tag:              v.Mapping.Tag,
		OnlyAddNew:       v.Import.OnlyAddNew,
		AsNewSignUps:     v.Import.AsNewSignUps,
		EmailVerified:    contactImportAnswer(v.Mapping.EmailVerified),
	}
}

// contactImportAnswer is the answer for the file, null while none is given.
func contactImportAnswer(answer *csvimport.VerifiedAnswer) siteapi.NilBool {
	if answer == nil {
		return siteapi.NilBool{Null: true}
	}
	return siteapi.NewNilBool(answer.Verified)
}

// contactImportAnsweredBy is who gave the answer for the file, null without one.
func contactImportAnsweredBy(v contactimports.View) siteapi.NilString {
	if answer := v.Mapping.EmailVerified; answer != nil {
		return siteapi.NewNilString(answer.By)
	}
	return siteapi.NilString{Null: true}
}

// contactImportColumn is a column of a mapping by its kind. A stored mapping is checked when it is
// saved, so a kind it does not know is an ignored column's never.
func contactImportColumn(c Converter, col csvimport.Column) siteapi.ContactImportColumn {
	format := siteapi.NilContactImportDateFormat{Null: true}
	if col.DateFormat != "" {
		format = siteapi.NewNilContactImportDateFormat(c.ContactImportDateFormat(col.DateFormat))
	}
	// A stored mapping is checked when it is saved, so a key, an attribute or a field type outside its
	// contract enum leaves the column undecided.
	switch col.Kind {
	case csvimport.KindKey:
		if key, ok := convert.ParseEnum[siteapi.ContactImportKey](col.Key); ok {
			return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportKeyColumnContactImportColumnSum(siteapi.ContactImportKeyColumn{
				Kind: siteapi.ContactImportKeyColumnKindKey, Key: key,
			})}
		}
	case csvimport.KindAttribute:
		if attribute, ok := convert.ParseEnum[siteapi.ContactImportAttribute](col.Attribute); ok {
			return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportAttributeColumnContactImportColumnSum(siteapi.ContactImportAttributeColumn{
				Kind: siteapi.ContactImportAttributeColumnKindAttribute, Attribute: attribute, DateFormat: format,
			})}
		}
	case csvimport.KindCustomField:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportCustomFieldColumnContactImportColumnSum(siteapi.ContactImportCustomFieldColumn{
			Kind: siteapi.ContactImportCustomFieldColumnKindCustomField, Key: col.Key, DateFormat: format,
		})}
	case csvimport.KindNewCustomField:
		if fieldType, ok := closedset.ParseValid(col.FieldType, customfield.TypeValidator); ok {
			return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportNewCustomFieldColumnContactImportColumnSum(siteapi.ContactImportNewCustomFieldColumn{
				Kind: siteapi.ContactImportNewCustomFieldColumnKindNewCustomField, Key: col.Key, Label: siteapi.Name(col.Label),
				Type: c.CustomFieldTypeToResource(fieldType), DateFormat: format,
			})}
		}
	case csvimport.KindTags:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportTagsColumnContactImportColumnSum(siteapi.ContactImportTagsColumn{
			Kind: siteapi.ContactImportTagsColumnKindTags,
		})}
	case csvimport.KindRefusal, csvimport.KindConsent, csvimport.KindEngagementTracking, csvimport.KindTime:
		return contactImportFactColumn(c, col, format)
	case csvimport.KindEmailVerified:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportEmailVerifiedColumnContactImportColumnSum(siteapi.ContactImportEmailVerifiedColumn{
			Kind: siteapi.ContactImportEmailVerifiedColumnKindEmailVerified, Values: lo.CoalesceSliceOrEmpty(lo.FromPtr(col.Fact).Values),
		})}
	case csvimport.KindIgnore:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportIgnoreColumnContactImportColumnSum(siteapi.ContactImportIgnoreColumn{
			Kind: siteapi.ContactImportIgnoreColumnKindIgnore,
		})}
	case csvimport.KindUndecided:
	}
	return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportUndecidedColumnContactImportColumnSum(siteapi.ContactImportUndecidedColumn{
		Kind: siteapi.ContactImportUndecidedColumnKindUndecided,
	})}
}

// contactImportRefusal is why a previewed row would be refused, null when it would be written.
func contactImportRefusal(c Converter, refusal *csvimport.Issue) siteapi.NilContactImportIssue {
	return convert.NilVia[siteapi.NilContactImportIssue](refusal, c.ContactImportIssueToResource)
}

// contactImportSuggestedEmail is the address a previewed row likely meant, null without a typo.
func contactImportSuggestedEmail(suggested string) siteapi.NilEmailAddress {
	return convert.NilNonZero[siteapi.NilEmailAddress](siteapi.EmailAddress(suggested))
}

// fileIn is an uploaded file's body, read by the module as it is.
func fileIn(r io.Reader) io.Reader { return r }

// contactImportMappingIn is the mapping a request saves: each column by its kind, a date format
// through the enum's method, and the choices for every row ("" for a default country the request
// leaves null).
func contactImportMappingIn(c Inputs, source *siteapi.ContactImportMappingInput) csvimport.Mapping {
	columns := make([]csvimport.Column, len(source.Columns))
	for i := range source.Columns {
		columns[i] = contactImportColumnIn(c, &source.Columns[i])
	}
	return csvimport.Mapping{
		Columns:          columns,
		DecimalSeparator: c.ContactImportDecimalSeparatorIn(source.DecimalSeparator),
		DefaultCountry:   lo.FromPtr((*string)(source.DefaultCountry.Ptr())),
		Tag:              source.Tag,
		EmailVerified:    contactImportAnswerIn(source.EmailVerified),
	}
}

// contactImportAnswerIn is the answer a request gives for the file, nil for none. Who gave it is
// the module's to say.
func contactImportAnswerIn(answer siteapi.NilBool) *csvimport.VerifiedAnswer {
	if v, ok := answer.Get(); ok {
		return &csvimport.VerifiedAnswer{Verified: v}
	}
	return nil
}

// contactImportColumnIn is a column a request maps, by its kind; a column of no kind writes
// nothing, which the save refuses.
func contactImportColumnIn(c Inputs, col *siteapi.ContactImportColumnInput) csvimport.Column {
	dateFormat := func(f siteapi.NilContactImportDateFormat) csvimport.DateFormat {
		if v, ok := f.Get(); ok {
			return c.ContactImportDateFormatIn(v)
		}
		return ""
	}
	switch col.OneOf.Type {
	case siteapi.ContactImportKeyColumnInputContactImportColumnInputSum:
		return csvimport.Column{Kind: csvimport.KindKey, Key: string(col.OneOf.ContactImportKeyColumnInput.Key)}
	case siteapi.ContactImportAttributeColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportAttributeColumnInput
		return csvimport.Column{Kind: csvimport.KindAttribute, Attribute: string(v.Attribute), DateFormat: dateFormat(v.DateFormat)}
	case siteapi.ContactImportCustomFieldColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportCustomFieldColumnInput
		return csvimport.Column{Kind: csvimport.KindCustomField, Key: v.Key, DateFormat: dateFormat(v.DateFormat)}
	case siteapi.ContactImportNewCustomFieldColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportNewCustomFieldColumnInput
		return csvimport.Column{
			Kind: csvimport.KindNewCustomField, Key: v.Key, Label: string(v.Label),
			FieldType: string(v.Type), DateFormat: dateFormat(v.DateFormat),
		}
	case siteapi.ContactImportTagsColumnInputContactImportColumnInputSum:
		return csvimport.Column{Kind: csvimport.KindTags}
	case siteapi.ContactImportIgnoreColumnInputContactImportColumnInputSum:
		return csvimport.Column{Kind: csvimport.KindIgnore}
	case siteapi.ContactImportUndecidedColumnInputContactImportColumnInputSum:
		return csvimport.Column{Kind: csvimport.KindUndecided}
	case siteapi.ContactImportRefusalColumnInputContactImportColumnInputSum,
		siteapi.ContactImportConsentColumnInputContactImportColumnInputSum,
		siteapi.ContactImportEngagementTrackingColumnInputContactImportColumnInputSum,
		siteapi.ContactImportTimeColumnInputContactImportColumnInputSum:
		return contactImportFactColumnIn(c, col)
	case siteapi.ContactImportEmailVerifiedColumnInputContactImportColumnInputSum:
		return csvimport.Column{Kind: csvimport.KindEmailVerified, Fact: &csvimport.Fact{Values: col.OneOf.ContactImportEmailVerifiedColumnInput.Values}}
	}
	return csvimport.Column{}
}

// contactImportFactColumn is a refusal, consent, Engagement tracking or time column of a mapping.
func contactImportFactColumn(c Converter, col csvimport.Column, format siteapi.NilContactImportDateFormat) siteapi.ContactImportColumn {
	fact := lo.FromPtr(col.Fact)
	switch col.Kind {
	case csvimport.KindRefusal:
		values := make([]siteapi.ContactImportRefusalValue, len(fact.Refusals))
		for i, v := range fact.Refusals {
			values[i] = siteapi.ContactImportRefusalValue{Value: v.Value, Refusal: c.ContactImportRefusal(v.Refusal), TopicID: nilEntityID(v.TopicID)}
		}
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportRefusalColumnContactImportColumnSum(siteapi.ContactImportRefusalColumn{
			Kind: siteapi.ContactImportRefusalColumnKindRefusal, Channel: c.ContactImportRefusalChannel(fact.Channel), Values: values,
		})}
	case csvimport.KindConsent:
		ev := lo.FromPtr(fact.Evidence)
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportConsentColumnContactImportColumnSum(siteapi.ContactImportConsentColumn{
			Kind: siteapi.ContactImportConsentColumnKindConsent, Channel: c.ContactImportConsentChannel(fact.Channel),
			Values: lo.CoalesceSliceOrEmpty(fact.Values),
			Evidence: siteapi.ContactImportConsentEvidence{
				Wording: evidenceText(ev.Wording), WordingColumn: evidenceColumn(ev.Wording),
				Source: evidenceText(ev.Source), SourceColumn: evidenceColumn(ev.Source),
				Brand: evidenceText(ev.Brand), BrandColumn: evidenceColumn(ev.Brand),
			},
		})}
	case csvimport.KindEngagementTracking:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportEngagementTrackingColumnContactImportColumnSum(siteapi.ContactImportEngagementTrackingColumn{
			Kind: siteapi.ContactImportEngagementTrackingColumnKindEngagementTracking, Channel: c.ContactImportConsentChannel(fact.Channel),
			Granted: lo.CoalesceSliceOrEmpty(fact.Values), Denied: lo.CoalesceSliceOrEmpty(fact.Denied),
		})}
	case csvimport.KindTime:
		return siteapi.ContactImportColumn{OneOf: siteapi.NewContactImportTimeColumnContactImportColumnSum(siteapi.ContactImportTimeColumn{
			Kind: siteapi.ContactImportTimeColumnKindTime, Of: nilInt32(fact.Of), DateFormat: format,
		})}
	case csvimport.KindKey, csvimport.KindAttribute, csvimport.KindCustomField, csvimport.KindNewCustomField,
		csvimport.KindTags, csvimport.KindIgnore, csvimport.KindUndecided, csvimport.KindEmailVerified:
		// No fact column: contactImportColumn maps it.
	}
	return siteapi.ContactImportColumn{}
}

// evidenceText is the text of an evidence part, ” when a column holds it or none is given yet.
func evidenceText(p csvimport.EvidencePart) string {
	if p.Column != nil {
		return ""
	}
	return p.Text
}

// evidenceColumn is the column of an evidence part, null when its text is given.
func evidenceColumn(p csvimport.EvidencePart) siteapi.NilInt32 { return nilInt32(p.Column) }

// contactImportFactColumnIn is a refusal, consent, Engagement tracking or time column a request
// maps.
func contactImportFactColumnIn(c Inputs, col *siteapi.ContactImportColumnInput) csvimport.Column {
	switch col.OneOf.Type {
	case siteapi.ContactImportRefusalColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportRefusalColumnInput
		values := make([]csvimport.RefusalValue, len(v.Values))
		for i, value := range v.Values {
			values[i] = csvimport.RefusalValue{Value: value.Value, Refusal: c.ContactImportRefusalIn(value.Refusal), TopicID: convert.KeyPtr[siteapi.EntityID](value.TopicID)}
		}
		return csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: c.ContactImportRefusalChannelIn(v.Channel), Refusals: values}}
	case siteapi.ContactImportConsentColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportConsentColumnInput
		ev := v.Evidence
		return csvimport.Column{Kind: csvimport.KindConsent, Fact: &csvimport.Fact{Channel: c.ContactImportConsentChannelIn(v.Channel), Values: v.Values, Evidence: &csvimport.Evidence{
			Wording: evidencePartIn(ev.Wording, ev.WordingColumn),
			Source:  evidencePartIn(ev.Source, ev.SourceColumn),
			Brand:   evidencePartIn(ev.Brand, ev.BrandColumn),
		}}}
	case siteapi.ContactImportEngagementTrackingColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportEngagementTrackingColumnInput
		return csvimport.Column{Kind: csvimport.KindEngagementTracking, Fact: &csvimport.Fact{Channel: c.ContactImportConsentChannelIn(v.Channel), Values: v.Granted, Denied: v.Denied}}
	case siteapi.ContactImportTimeColumnInputContactImportColumnInputSum:
		v := col.OneOf.ContactImportTimeColumnInput
		var format csvimport.DateFormat
		if f, ok := v.DateFormat.Get(); ok {
			format = c.ContactImportDateFormatIn(f)
		}
		fact := &csvimport.Fact{}
		if of, ok := v.Of.Get(); ok {
			fact.Of = new(int(of))
		}
		return csvimport.Column{Kind: csvimport.KindTime, DateFormat: format, Fact: fact}
	case siteapi.ContactImportKeyColumnInputContactImportColumnInputSum,
		siteapi.ContactImportAttributeColumnInputContactImportColumnInputSum,
		siteapi.ContactImportCustomFieldColumnInputContactImportColumnInputSum,
		siteapi.ContactImportNewCustomFieldColumnInputContactImportColumnInputSum,
		siteapi.ContactImportTagsColumnInputContactImportColumnInputSum,
		siteapi.ContactImportIgnoreColumnInputContactImportColumnInputSum,
		siteapi.ContactImportUndecidedColumnInputContactImportColumnInputSum,
		siteapi.ContactImportEmailVerifiedColumnInputContactImportColumnInputSum:
		// No fact column: contactImportColumnIn maps it.
	}
	return csvimport.Column{}
}

// evidencePartIn is an evidence part a request gives: the column that holds it, or its text.
func evidencePartIn(text string, column siteapi.NilInt32) csvimport.EvidencePart {
	p := csvimport.EvidencePart{Text: text}
	if v, ok := column.Get(); ok {
		p.Column = new(int(v))
	}
	return p
}
