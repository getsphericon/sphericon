package contactimports

import (
	"slices"
	"strconv"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/internal/domain/contacts/channelstop"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/domain/identity/memberships"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/provenance"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/suppressionfact"
)

// The headers a CSV export of Contacts writes beyond the contract's names (ADR 0138), which a
// proposal maps by itself so that one Workspace's export imports into another as it is: a Custom
// field's, and each Channel's state.

// exportedRefusals are the opted-out scopes of an export that a refusal column records, by Channel:
// `everything`, and `broadcasts` where an opt-out keeps that scope (email, Telegram); an opt-out of
// one Automation or of one Topic (its scope `automation:<id>` or `topic:<id>`) names an id of the
// exporting Workspace, means nothing in another and is not listed: a cell of such a scope matches no
// value and records nothing, and the import reports nothing for it. On SMS a person stops everything (ADR 0138), so an SMS opt-out of broadcasts is recorded
// as one of everything: a refusal comes back no narrower than it was.
func exportedRefusals(channel channels.Channel) []csvimport.RefusalValue {
	broadcasts := csvimport.RefusalBroadcasts
	if !channelstop.AcceptsHand(channel, sendingsource.Broadcasts(), events.UnsubscribedByImported) {
		broadcasts = csvimport.RefusalEverything
	}
	return []csvimport.RefusalValue{
		{Value: sendingsource.Everything().String(), Refusal: csvimport.RefusalEverything},
		{Value: sendingsource.Broadcasts().String(), Refusal: broadcasts},
	}
}

// suppressionReasons are the reasons of a Suppression an export writes, every reason the schema has,
// each recorded as a Suppression (of the manual reason) in the importing Workspace.
var suppressionReasons = suppressionfact.Reason("").Values()

// provenances are the provenances of a Confirmation an export writes, every provenance the schema
// has, each recorded as an imported Confirmation.
var provenances = provenance.Confirmation("").Values()

// channelPart is a header of a Channel's state: the Channel and the part of its state.
type channelPart struct {
	channel channels.Channel
	part    string
}

// channelParts are the headers of the Channels' states an export writes.
var channelParts = func() map[string]channelPart {
	parts := []string{
		contactsexport.PartState, contactsexport.PartOptedOutScopes, contactsexport.PartOptedOutAt,
		contactsexport.PartSuppressionReason, contactsexport.PartConfirmation, contactsexport.PartConfirmedAt,
	}
	out := map[string]channelPart{}
	for _, ch := range channels.All() {
		for _, p := range parts {
			out[contactsexport.ChannelHeader(ch, p)] = channelPart{channel: ch, part: p}
		}
	}
	return out
}()

// timedPart is the part of a Channel's state whose time a header of the export states, by that
// header's part.
var timedPart = map[string]string{
	contactsexport.PartOptedOutAt:  contactsexport.PartOptedOutScopes,
	contactsexport.PartConfirmedAt: contactsexport.PartConfirmation,
}

// exported proposes the columns of an export's own headers.
type exported struct {
	// fields are the types of the Workspace's Custom fields, by key.
	fields map[string]customfieldtype.Type
	// sep is the decimal separator the proposal reads numbers with.
	sep csvimport.DecimalSeparator
	// role is the Role of the import's Member: a column it may not save (a new Custom field without
	// custom_fields:manage, a Suppression without suppressions:manage) is not proposed.
	role memberrole.Role
}

// column is the column proposed for header at, whose sample cells are cells (read back as written,
// csvfile.Unguarded), and whether the header is one of an export's. A time column's Of is resolved
// by times once every column is proposed.
func (e exported) column(header string, at int, cells []string) (csvimport.Column, bool) {
	header = strings.TrimSpace(header)
	switch header {
	case string(contactsexport.ColumnCreatedVia), string(contactsexport.ColumnCreatedAt), string(contactsexport.ColumnUpdatedAt):
		return csvimport.Column{Kind: csvimport.KindIgnore}, true
	case contactsexport.HeaderEmailVerified:
		return csvimport.Column{Kind: csvimport.KindEmailVerified, Fact: &csvimport.Fact{Values: []string{strconv.FormatBool(true)}}}, true
	}
	if contactsexport.OfSource(header) {
		return csvimport.Column{Kind: csvimport.KindIgnore}, true
	}
	if key, ok := strings.CutPrefix(header, contactsexport.CustomFieldPrefix); ok {
		return e.customField(strings.TrimSpace(key), cells)
	}
	cp, ok := channelParts[header]
	if !ok {
		return csvimport.Column{}, false
	}
	switch cp.part {
	case contactsexport.PartState:
		return csvimport.Column{Kind: csvimport.KindIgnore}, true
	case contactsexport.PartOptedOutScopes:
		return csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{Channel: cp.channel, Refusals: exportedRefusals(cp.channel)}}, true
	case contactsexport.PartSuppressionReason:
		if !memberships.Allows(e.role, memberships.PermSuppressionsManage) {
			return csvimport.Column{Kind: csvimport.KindUndecided}, true
		}
		return csvimport.Column{Kind: csvimport.KindRefusal, Fact: &csvimport.Fact{
			Channel: cp.channel,
			Refusals: lo.Map(suppressionReasons, func(r string, _ int) csvimport.RefusalValue {
				return csvimport.RefusalValue{Value: r, Refusal: csvimport.RefusalSuppression}
			}),
		}}, true
	case contactsexport.PartConfirmation:
		if !lo.Contains(consentChannels, cp.channel) {
			return csvimport.Column{Kind: csvimport.KindIgnore}, true
		}
		return csvimport.Column{Kind: csvimport.KindConsent, Fact: &csvimport.Fact{
			Channel: cp.channel,
			Values:  slices.Clone(provenances),
			// The provenance is how the consent was collected, the closest an export holds to where.
			// The export holds neither the wording the person was shown nor the brand they agreed to:
			// both are left blank, which the save refuses until the Member gives them, so no proof of
			// consent is made up.
			Evidence: &csvimport.Evidence{Source: csvimport.EvidencePart{Column: new(at)}},
		}}, true
	case contactsexport.PartOptedOutAt, contactsexport.PartConfirmedAt:
		return csvimport.Column{Kind: csvimport.KindTime, DateFormat: csvimport.DateTimeRFC3339, Fact: &csvimport.Fact{}}, true
	}
	return csvimport.Column{}, false
}

// customField is the column of an export's Custom field key: the Workspace's field of the key, whose
// date format propose fills as any datetime field's, else a new field of the key, labelled by it and
// typed as its sample reads (newFieldType); none when no new field may take the key, undecided when
// the Member's Role may not create one.
func (e exported) customField(key string, cells []string) (csvimport.Column, bool) {
	if _, ok := e.fields[key]; ok {
		return csvimport.Column{Kind: csvimport.KindCustomField, Key: key}, true
	}
	if contacts.CheckNewCustomFieldKey(key, false) != nil {
		return csvimport.Column{}, false
	}
	if !memberships.Allows(e.role, memberships.PermCustomFieldsManage) {
		return csvimport.Column{Kind: csvimport.KindUndecided}, true
	}
	label, err := validation.Name(key)
	if err != nil {
		return csvimport.Column{}, false
	}
	t, format := newFieldType(cells, e.sep)
	return csvimport.Column{Kind: csvimport.KindNewCustomField, Key: key, Label: label, FieldType: string(t), DateFormat: format}, true
}

// newFieldType is the type a new Custom field is proposed in from the sample of its column: a
// number when every non-blank cell reads as one and none is a code (codeLike), else a boolean, else
// a datetime in the one format they all read in, else text (also when every cell is blank).
func newFieldType(cells []string, sep csvimport.DecimalSeparator) (customfieldtype.Type, csvimport.DateFormat) {
	filled := lo.Filter(cells, func(c string, _ int) bool { return strings.TrimSpace(c) != "" })
	reads := func(read func(string) csvimport.Reason) bool {
		return len(filled) > 0 && lo.EveryBy(filled, func(c string) bool { return read(c) == "" })
	}
	switch {
	case !lo.SomeBy(filled, codeLike) && reads(func(c string) csvimport.Reason { _, r := contacts.ReadNumber(c, sep); return r }):
		return customfieldtype.Number, ""
	case reads(func(c string) csvimport.Reason { _, r := contacts.ReadBool(c); return r }):
		return customfieldtype.Bool, ""
	}
	if f := proposedFormat(filled, ""); f != "" {
		return customfieldtype.Datetime, f
	}
	return customfieldtype.String, ""
}

// codeLike reports whether a cell that may read as a number is a code whose characters count: a
// plus sign before it (a dialling code), or a zero before another digit (a postal code, `02134`),
// which a number would lose.
func codeLike(cell string) bool {
	c := strings.TrimSpace(cell)
	return strings.HasPrefix(c, "+") || (len(c) > 1 && c[0] == '0' && c[1] >= '0' && c[1] <= '9')
}

// times points each proposed time column, which only an export's header gets, at the column whose
// part it times (by header). One whose timed column is missing or records no fact is skipped; one
// whose timed column is undecided is undecided too.
func times(columns []csvimport.Column, header []string) {
	for i := range columns {
		col := &columns[i]
		if col.Kind != csvimport.KindTime {
			continue
		}
		cp := channelParts[strings.TrimSpace(header[i])]
		timed := contactsexport.ChannelHeader(cp.channel, timedPart[cp.part])
		of := slices.IndexFunc(header, func(h string) bool { return strings.TrimSpace(h) == timed })
		switch {
		case of >= 0 && columns[of].Kind == csvimport.KindUndecided:
			*col = csvimport.Column{Kind: csvimport.KindUndecided}
		case of < 0 || !timesFacts(columns[of].Kind):
			*col = csvimport.Column{Kind: csvimport.KindIgnore}
		default:
			col.Fact.Of = new(of)
		}
	}
}
