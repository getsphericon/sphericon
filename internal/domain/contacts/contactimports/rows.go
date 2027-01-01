package contactimports

import (
	"context"
	"strings"
	"time"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/csvfile"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailverifiedvia"
	"github.com/getsphericon/sphericon/internal/vocabulary/timezone"
)

// reading is what reading a file's rows needs beside the rows: the mapping, the type of each
// Custom field a column writes and the Workspace's time zone, which a date and time is dated in.
type reading struct {
	mapping csvimport.Mapping
	header  []string
	fields  map[string]customfieldtype.Type
	zone    *time.Location
	// now is when the import reads its rows: a stated time after it is dropped (ADR 0138).
	now time.Time
}

// workspaceZone is the time zone of the Workspace of s.
func workspaceZone(ctx context.Context, s *scoped.Scoped) (*time.Location, error) {
	ws, err := s.Workspace(ctx)
	if err != nil {
		return nil, err
	}
	return timezone.Zone(nil, ws.Timezone)
}

// readingOf is the reading, as of now, of a file with header by mapping, for the Workspace of s.
func (m *Module) readingOf(ctx context.Context, s *scoped.Scoped, header []string, mapping csvimport.Mapping) (reading, error) {
	zone, err := workspaceZone(ctx, s)
	if err != nil {
		return reading{}, err
	}
	defined, err := customFieldTypes(ctx, s, mapping.Columns)
	if err != nil {
		return reading{}, err
	}
	fields := withNewFields(defined, mapping)
	return reading{mapping: mapping, header: header, fields: fields, zone: zone, now: m.now()}, nil
}

// readRow is a row of the file as read: the intake row it writes, the values it drops and, when it
// is refused before the intake sees it, why.
type readRow struct {
	in      contacts.IntakeInput
	dropped []csvimport.Issue
	refusal *csvimport.Issue
	// refusals are the refusals the row records whatever the intake makes of it (ADR 0138).
	refusals []refusalFact
}

// rowState is a row being read: what is read of it so far and its phone cell ("" for none), which
// is read last, in the country the row names.
type rowState struct {
	readRow

	reading reading
	phone   string
	phoneAt int
	// facts are the refusal, consent and tracking values its cells named, settled once its keys
	// are read.
	facts []pendingFact
	// verified is the column whose cell says yes, the row's address is verified; nil when none does.
	verified *int
}

// drop records that the value of column at could not be read, and why.
func (r *rowState) drop(at int, reason csvimport.Reason) {
	r.dropped = append(r.dropped, issue(&at, reason, r.reading.header))
}

// cellReader reads one cell of a column of its kind into the row; a cell it cannot read it drops
// (rowState.drop).
type cellReader func(r *rowState, col csvimport.Column, at int, cell string)

// cellReaders are the readers of the kinds of column. In a preview an undecided column reads
// nothing, as a skipped column does.
var cellReaders = map[csvimport.Kind]cellReader{
	csvimport.KindKey:         readKey,
	csvimport.KindAttribute:   readAttribute,
	csvimport.KindCustomField: readCustomField,
	// A new Custom field is read in the type the Member chose, before the run creates it too.
	csvimport.KindNewCustomField: readCustomField,
	csvimport.KindTags:           readTags,
	csvimport.KindUndecided:      func(*rowState, csvimport.Column, int, string) {},
	csvimport.KindIgnore:         func(*rowState, csvimport.Column, int, string) {},

	csvimport.KindRefusal:            readRefusal,
	csvimport.KindConsent:            readConsent,
	csvimport.KindEngagementTracking: readTracking,
	csvimport.KindEmailVerified:      readEmailVerified,
	// A time column is read with the fact it times (reading.settle).
	csvimport.KindTime: func(*rowState, csvimport.Column, int, string) {},
}

// row reads the cells of a row: a row with another number of cells than the header is refused as
// it is, each cell is read back as the app's CSV writer was given it (csvfile.Unguarded), a blank cell is no value and changes nothing, every other cell is read by its column's
// reader, the phone last in the country the row names (else the import's default), and a row that
// names no alias key is refused. The Tag for every row is added to every row.
func (rd reading) row(cells []string) readRow {
	if len(cells) != len(rd.mapping.Columns) {
		refusal := issue(nil, csvimport.ReasonCellCount, rd.header)
		return readRow{refusal: &refusal}
	}
	state := &rowState{reading: rd}
	// A cell the app's own CSV writer guarded with a leading apostrophe (a phone in E.164, a
	// negative number) is read as it was written, by every reader and by settle.
	cells = lo.Map(cells, func(cell string, _ int) string { return csvfile.Unguarded(cell) })
	for at, col := range rd.mapping.Columns {
		cell := cells[at]
		if strings.TrimSpace(cell) == "" {
			continue
		}
		read, ok := cellReaders[col.Kind]
		if !ok {
			continue
		}
		read(state, col, at, cell)
	}
	if state.phone != "" {
		country := lo.CoalesceOrEmpty(lo.FromPtr(state.in.Country.Ptr()), rd.mapping.DefaultCountry)
		if v, reason := contacts.ReadPhone(state.phone, country); reason == "" {
			state.in.Phone = &v
		} else {
			state.drop(state.phoneAt, reason)
		}
	}
	rd.settle(state, cells)
	rd.verify(state)
	if rd.mapping.Tag != "" {
		state.in.Tags = append(state.in.Tags, rd.mapping.Tag)
	}
	if state.in.SubjectID == nil && state.in.Email == nil && state.in.Phone == nil {
		refusal := issue(nil, csvimport.ReasonNoKey, rd.header)
		state.refusal = &refusal
	}
	return state.readRow
}

// readEmailVerified notes that the cell says yes.
func readEmailVerified(r *rowState, col csvimport.Column, at int, cell string) {
	if lo.SomeBy(lo.FromPtr(col.Fact).Values, func(v string) bool { return is(cell, v) }) {
		r.verified = &at
	}
}

// verify says of the row's address that it is verified, once its keys are read (ADR 0428): when its
// column says yes, else when the answer for the file does. A yes of a column on a row with no
// address is dropped and reported. A no says nothing: an import takes no verified address back.
func (rd reading) verify(r *rowState) {
	answered := rd.mapping.EmailVerified != nil && rd.mapping.EmailVerified.Verified
	switch {
	case r.verified == nil && !answered:
	case r.in.Email != nil:
		r.in.EmailVerified = patch.Set(emailverifiedvia.Import)
	case r.verified != nil:
		r.drop(*r.verified, csvimport.ReasonNoDestination)
	}
}

// readKey fills an alias key: a subject ID as written, an email read as the intake takes it, a
// phone read last.
func readKey(r *rowState, col csvimport.Column, at int, cell string) {
	switch col.Key {
	case fieldname.SubjectID:
		v := strings.TrimSpace(cell)
		r.in.SubjectID = &v
	case fieldname.Email:
		v, reason := contacts.ReadEmail(cell)
		if reason != "" {
			r.drop(at, reason)
			return
		}
		r.in.Email = &v
	case fieldname.Phone:
		r.phone, r.phoneAt = cell, at
	}
}

// readAttribute writes a core attribute: the birthday a date in the column's format, any other as
// contacts.ReadTextAttribute reads it.
func readAttribute(r *rowState, col csvimport.Column, at int, cell string) {
	if col.Attribute == fieldname.Birthday {
		v, reason := contacts.ReadDate(cell, col.DateFormat, r.reading.zone)
		if reason != "" {
			r.drop(at, reason)
			return
		}
		r.in.Birthday = patch.Set(v)
		return
	}
	if reason := contacts.ReadTextAttribute(&r.in.Core, col.Attribute, cell); reason != "" {
		r.drop(at, reason)
	}
}

// readCustomField writes a Custom field the Workspace has, read by its type.
func readCustomField(r *rowState, col csvimport.Column, at int, cell string) {
	t, ok := r.reading.fields[col.Key]
	if !ok {
		return
	}
	v, reason := contacts.ReadCustomField(t, cell, r.reading.mapping.DecimalSeparator, col.DateFormat)
	if reason != "" {
		r.drop(at, reason)
		return
	}
	if r.in.CustomFields == nil {
		r.in.CustomFields = map[string]any{}
	}
	r.in.CustomFields[col.Key] = v
}

// readTags adds the Tags a cell names.
func readTags(r *rowState, _ csvimport.Column, at int, cell string) {
	names, reason := contacts.ReadTags(cell)
	if reason != "" {
		r.drop(at, reason)
		return
	}
	r.in.Tags = append(r.in.Tags, names...)
}

// reasonMessages word each reason for the Member.
var reasonMessages = map[csvimport.Reason]i18n.ID{
	csvimport.ReasonNoKey:               i18n.ContactImportReasonNoKey,
	csvimport.ReasonCellCount:           i18n.ContactImportReasonCellCount,
	csvimport.ReasonRefused:             i18n.ContactImportReasonRefused,
	csvimport.ReasonTooLong:             i18n.ContactImportReasonTooLong,
	csvimport.ReasonNotNumber:           i18n.ContactImportReasonNotNumber,
	csvimport.ReasonNotBoolean:          i18n.ContactImportReasonNotBoolean,
	csvimport.ReasonNotDate:             i18n.ContactImportReasonNotDate,
	csvimport.ReasonNotPhone:            i18n.ContactImportReasonNotPhone,
	csvimport.ReasonNotEmail:            i18n.ContactImportReasonNotEmail,
	csvimport.ReasonNotTimeZone:         i18n.ContactImportReasonNotTimeZone,
	csvimport.ReasonNotCountry:          i18n.ContactImportReasonNotCountry,
	csvimport.ReasonNotLocale:           i18n.ContactImportReasonNotLocale,
	csvimport.ReasonNotImageURL:         i18n.ContactImportReasonNotImageUrl,
	csvimport.ReasonNotTag:              i18n.ContactImportReasonNotTag,
	csvimport.ReasonKeysNameTwoContacts: i18n.ContactImportReasonKeysNameTwoContacts,
	csvimport.ReasonEmailTypo:           i18n.ContactImportReasonEmailTypo,
	csvimport.ReasonNoTime:              i18n.ContactImportReasonNoTime,
	csvimport.ReasonTimeInFuture:        i18n.ContactImportReasonTimeInFuture,
	csvimport.ReasonNoDestination:       i18n.ContactImportReasonNoDestination,
	csvimport.ReasonNoEvidence:          i18n.ContactImportReasonNoEvidence,
	csvimport.ReasonRefusalNotRecorded:  i18n.ContactImportReasonRefusalNotRecorded,
}

// issue is a value of the column at (nil for the whole row) not written for reason, worded with
// the column's name in header.
func issue(at *int, reason csvimport.Reason, header []string) csvimport.Issue {
	return detailedIssue(at, reason, header, "")
}

// detailedIssue is an issue worded with detail too: the message of the module that refused the row
// or the value, or the likely address of a typo.
func detailedIssue(at *int, reason csvimport.Reason, header []string, detail string) csvimport.Issue {
	column := ""
	if at != nil {
		column = lo.NthOrEmpty(header, *at)
	}
	return csvimport.Issue{Column: at, Reason: reason, Message: i18n.T(reasonMessages[reason], map[string]any{"Column": column, "Detail": detail})}
}

// refusedIssue is the row refused by the Contact intake, worded with the intake's own message.
func refusedIssue(shown string) csvimport.Issue {
	return detailedIssue(nil, csvimport.ReasonRefused, nil, shown)
}
