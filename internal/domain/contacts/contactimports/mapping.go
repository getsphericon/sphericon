package contactimports

import (
	"context"
	"errors"
	"strings"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/customfield"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactsexport"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactimportbounds"
	"github.com/getsphericon/sphericon/internal/kernel/csvfile"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/internal/vocabulary/fieldpath"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// Refusals of a mapping. A refusal of a column names the field of it refused, by the column's
// index under `columns` (`columns[1].dateFormat`, ADR 0206), or the column itself when what it
// writes is refused.
var (
	// ErrColumnCount means the mapping has another number of columns than the file.
	ErrColumnCount = validation.RefuseField(fieldname.Columns, "contactimports: the mapping has another number of columns than the file", i18n.ErrorsContactImportColumnCount)
	// ErrColumnUndecided means a column needs a target or an explicit skip.
	ErrColumnUndecided = validation.RefuseField(fieldname.Columns, "contactimports: a column still needs a decision", i18n.ErrorsContactImportColumnUndecided)
	// ErrUnknownTarget means a column names a key, an attribute or a kind no import writes.
	ErrUnknownTarget = validation.RefuseField(fieldname.Columns, "contactimports: a column names nothing an import writes", i18n.ErrorsContactImportUnknownTarget)
	// ErrUnknownCustomField means a column names a Custom field the Workspace has not.
	ErrUnknownCustomField = validation.RefuseField(fieldname.Columns, "contactimports: a column names a custom field the workspace has not", i18n.ErrorsContactImportUnknownCustomField)
	// ErrDateFormatRequired means a date column (the birthday, a datetime Custom field) names no
	// format: the Member chooses one, which is never guessed.
	ErrDateFormatRequired = validation.RefuseField(fieldname.DateFormat, "contactimports: a date column needs its format", i18n.ErrorsContactImportDateFormatRequired)
	// ErrTargetRepeated means two columns write the same key, attribute or Custom field.
	ErrTargetRepeated = validation.RefuseField(fieldname.Columns, "contactimports: two columns write the same value", i18n.ErrorsContactImportTargetRepeated)
	// ErrDecimalSeparator means a decimal separator other than a point or a comma.
	ErrDecimalSeparator = validation.RefuseField(fieldname.DecimalSeparator, "contactimports: the decimal separator is a point or a comma", i18n.ErrorsContactImportDecimalSeparator)
	// ErrDefaultCountry means a default country that is no two-letter country code.
	ErrDefaultCountry = validation.RefuseField(fieldname.DefaultCountry, "contactimports: the default country is no country code", i18n.ErrorsContactImportDefaultCountry)
	// ErrEmailVerifiedUnanswered means a file with email addresses and no column saying which are
	// verified has no answer for the whole file (ADR 0428).
	ErrEmailVerifiedUnanswered = validation.RefuseField(fieldname.EmailVerified, "contactimports: say whether the file's addresses are verified", i18n.ErrorsContactImportEmailVerifiedUnanswered)
)

// keys and attributes are what a key and an attribute column may name, by the contract's names.
var (
	keys       = []string{fieldname.SubjectID, fieldname.Email, fieldname.Phone}
	attributes = []string{
		fieldname.FirstName, fieldname.LastName, fieldname.TimeZone, fieldname.Country,
		fieldname.Locale, fieldname.City, fieldname.Avatar, fieldname.Birthday,
	}
)

// MappingInput is a mapping a Member saves, the "only add new Contacts" choice and the "treat
// them as new sign-ups" one, which makes the run's Events live (events.ImportAsNew). Role is the
// Role of the Member who saves it, whose Permissions a column that creates a Custom field asks.
type MappingInput struct {
	Mapping      csvimport.Mapping
	OnlyAddNew   bool
	AsNewSignUps bool
	// Role is the saving Member's: a new Custom field needs custom_fields:manage, a Suppression
	// suppressions:manage (ADR 0138).
	Role memberrole.Role
	// MembershipID and MemberName are the saving Member's, kept with the answer for the file when they give or
	// change it (ADR 0428). The answer's own By in Mapping is not read.
	MembershipID int64
	MemberName   string
}

// SaveMapping saves how the import id reads its file and makes it `ready`. A column per column of
// the file, each naming what it writes: a key or an attribute by the contract's name, a Custom field
// the Workspace has by its key, a new Custom field (checkedNewCustomField, which needs
// custom_fields:manage of the Member's Role), Tags, or nothing; no two writing the same value; a date column (the
// birthday, a datetime Custom field) with its format and no other column with one. The decimal
// separator is a point or a comma, the default country a country code or none, the Tag for every
// row a Tag's name or blank for none, trimmed. An import that runs or ran keeps its mapping
// (ErrStarted), one whose run starts while it is saved included: the save reads the import under its
// row's lock, as Run does.
func (m *Module) SaveMapping(ctx context.Context, s *scoped.Scoped, id int64, in MappingInput) (View, error) {
	imp, err := load(ctx, s, id)
	if err != nil {
		return View{}, err
	}
	if err := mayCreateFields(in.Role, in.Mapping); err != nil {
		return View{}, err
	}
	mapping, err := m.checkedMapping(ctx, s, imp, in.Mapping)
	if err != nil {
		return View{}, err
	}
	if err := mayRecord(mapping, in.Role); err != nil {
		return View{}, err
	}
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		// Under the row's lock a run that started meanwhile is seen, and refuses the save.
		standing, err := locked(ctx, ts, imp.ID)
		if err != nil {
			return err
		}
		answeredBy(mapping, standing.Mapping, in)
		return m.machine(ts, imp.ID, func(q *scoped.ContactImportScopedUpdate) {
			q.SetMapping(mapping).SetOnlyAddNew(in.OnlyAddNew).SetAsNewSignUps(in.AsNewSignUps)
		}).FireCtx(ctx, triggerSaveMapping)
	})
	if err != nil {
		return View{}, err
	}
	return m.Get(ctx, s, id)
}

// checkedMapping is mapping as SaveMapping keeps it, or its refusal.
func (m *Module) checkedMapping(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport, mapping csvimport.Mapping) (csvimport.Mapping, error) {
	if err := validation.Items(fieldname.Columns, len(mapping.Columns), 0, contactimportbounds.ColumnsMaxItems); err != nil {
		return csvimport.Mapping{}, err
	}
	if len(mapping.Columns) != len(imp.Header) {
		return csvimport.Mapping{}, ErrColumnCount
	}
	if mapping.DecimalSeparator != csvimport.DecimalPoint && mapping.DecimalSeparator != csvimport.DecimalComma {
		return csvimport.Mapping{}, ErrDecimalSeparator
	}
	if mapping.DefaultCountry != "" {
		country, reason := contacts.ReadCountry(mapping.DefaultCountry)
		if reason != "" {
			return csvimport.Mapping{}, ErrDefaultCountry
		}
		mapping.DefaultCountry = country
	}
	// A blank Tag is none: the frontend sends what was typed (ADR 0206).
	mapping.Tag = strings.TrimSpace(mapping.Tag)
	if mapping.Tag != "" {
		tag, err := validation.Name(mapping.Tag)
		if err != nil {
			return csvimport.Mapping{}, refusedAs(err, fieldname.Tag)
		}
		mapping.Tag = tag
	}
	fields, err := customFieldTypes(ctx, s, mapping.Columns)
	if err != nil {
		return csvimport.Mapping{}, err
	}
	written := map[string]bool{}
	out := mapping
	out.Columns = make([]csvimport.Column, len(mapping.Columns))
	for i, col := range mapping.Columns {
		at := fieldpath.Index(fieldname.Columns, i)
		checked, err := checkedColumn(col, fields)
		if err != nil {
			return csvimport.Mapping{}, columnRefusal(err, at)
		}
		target := targetOf(checked)
		if written[target] {
			return csvimport.Mapping{}, ErrTargetRepeated.On(at)
		}
		written[target] = target != ""
		out.Columns[i] = checked
	}
	if err := pairs(out.Columns); err != nil {
		return csvimport.Mapping{}, err
	}
	if out.EmailVerified, err = checkedAnswer(out); err != nil {
		return csvimport.Mapping{}, err
	}
	if err := m.checkedTopics(ctx, s, out.Columns); err != nil {
		return csvimport.Mapping{}, err
	}
	return out, nil
}

// checkedEmailVerified is an email-verified column's fact: the values that mean yes.
func checkedEmailVerified(in csvimport.Fact) (csvimport.Fact, error) {
	values, err := checkedValues(in.Values, contactimportbounds.VerifiedValuesMinItems, contactimportbounds.VerifiedValuesMaxItems)
	if err != nil {
		return in, err
	}
	return csvimport.Fact{Values: values}, nil
}

// checkedAnswer is the answer for the file as mapping keeps it (ADR 0428): a file with a column of
// email addresses and none saying which are verified needs one; any other keeps none, so that a
// column wins over it.
func checkedAnswer(mapping csvimport.Mapping) (*csvimport.VerifiedAnswer, error) {
	named := addressColumn(mapping) >= 0
	said := lo.SomeBy(mapping.Columns, func(c csvimport.Column) bool { return c.Kind == csvimport.KindEmailVerified })
	switch {
	case !named || said:
		return nil, nil
	case mapping.EmailVerified == nil:
		return nil, ErrEmailVerifiedUnanswered
	}
	return &csvimport.VerifiedAnswer{Verified: mapping.EmailVerified.Verified}, nil
}

// answeredBy names who gave the answer of mapping: who gave the standing one when it says the same
// of the same column of addresses, else the Member saving.
func answeredBy(mapping, standing csvimport.Mapping, in MappingInput) {
	answer, before := mapping.EmailVerified, standing.EmailVerified
	switch {
	case answer == nil:
	case before != nil && before.Verified == answer.Verified && addressColumn(standing) == addressColumn(mapping):
		answer.By, answer.MembershipID = before.By, before.MembershipID
	default:
		answer.By, answer.MembershipID = in.MemberName, in.MembershipID
	}
}

// addressColumn is the position of the column of email addresses in mapping, -1 without one.
func addressColumn(mapping csvimport.Mapping) int {
	_, at, _ := lo.FindIndexOf(mapping.Columns, func(c csvimport.Column) bool { return targetOf(c) == "key:"+fieldname.Email })
	return at
}

// refusedAs is err reported against the request field named field.
func refusedAs(err error, field string) error {
	if r, ok := errors.AsType[*validation.RefusalError](err); ok {
		return r.On(field)
	}
	return err
}

// columnRefusal is the refusal of the column at, its place under `columns`: of the field of it the
// refusal names (`columns[1].dateFormat`), or of the column itself for a refusal of what it writes.
func columnRefusal(err error, at string) error {
	r, ok := errors.AsType[*validation.RefusalError](err)
	if !ok {
		return err
	}
	if r.Field() == "" || r.Field() == fieldname.Columns {
		return r.On(at)
	}
	return r.On(validation.Nested(at, r.Field()))
}

// checkedColumn is a column as a mapping keeps it, or its refusal. A date format is kept on a date
// column only: a column of another kind or type ignores the one it carries (ADR 0206). What a time
// column and an evidence part name of the other columns is checked by pairs.
func checkedColumn(col csvimport.Column, fields map[string]customfieldtype.Type) (csvimport.Column, error) {
	switch col.Kind {
	case csvimport.KindKey:
		if !lo.Contains(keys, col.Key) {
			return col, ErrUnknownTarget
		}
		return csvimport.Column{Kind: col.Kind, Key: col.Key}, nil
	case csvimport.KindAttribute:
		if !lo.Contains(attributes, col.Attribute) {
			return col, ErrUnknownTarget
		}
		out := csvimport.Column{Kind: col.Kind, Attribute: col.Attribute}
		if col.Attribute == fieldname.Birthday {
			return dated(out, col.DateFormat)
		}
		return out, nil
	case csvimport.KindCustomField:
		t, ok := fields[col.Key]
		if !ok {
			return col, ErrUnknownCustomField.Args(map[string]any{"Key": col.Key})
		}
		out := csvimport.Column{Kind: col.Kind, Key: col.Key}
		if t == customfieldtype.Datetime {
			return dated(out, col.DateFormat)
		}
		return out, nil
	case csvimport.KindNewCustomField:
		return checkedNewCustomField(col, fields)
	case csvimport.KindUndecided:
		return col, ErrColumnUndecided
	case csvimport.KindTags, csvimport.KindIgnore:
		return csvimport.Column{Kind: col.Kind}, nil
	case csvimport.KindRefusal:
		return checkedFact(col, checkedRefusal)
	case csvimport.KindConsent:
		return checkedFact(col, checkedConsent)
	case csvimport.KindEngagementTracking:
		return checkedFact(col, checkedTracking)
	case csvimport.KindEmailVerified:
		return checkedFact(col, checkedEmailVerified)
	case csvimport.KindTime:
		of := lo.FromPtr(col.Fact).Of
		if of == nil {
			return col, ErrTimeOf
		}
		return dated(csvimport.Column{Kind: col.Kind, Fact: &csvimport.Fact{Of: of}}, col.DateFormat)
	}
	return col, ErrUnknownTarget
}

// dated is the date column out with its format, or ErrDateFormatRequired when it names none.
func dated(out csvimport.Column, format csvimport.DateFormat) (csvimport.Column, error) {
	if format.Layout() == "" {
		return out, ErrDateFormatRequired
	}
	out.DateFormat = format
	return out, nil
}

// customFieldTypes are the types of the Workspace's Custom fields the columns name, by key.
func customFieldTypes(ctx context.Context, s *scoped.Scoped, columns []csvimport.Column) (map[string]customfieldtype.Type, error) {
	named := lo.FilterMap(columns, func(c csvimport.Column, _ int) (string, bool) {
		if c.Kind == csvimport.KindNewCustomField {
			return contacts.NewCustomFieldKey(c.Key), true
		}
		return c.Key, c.Kind == csvimport.KindCustomField
	})
	defined, err := s.CustomField().Query().Where(customfield.KeyIn(named...)).All(ctx)
	if err != nil {
		return nil, err
	}
	return lo.SliceToMap(defined, func(f *ent.CustomField) (string, customfieldtype.Type) { return f.Key, f.Type }), nil
}

// sampleRows are the rows a proposal and a preview read: the first ones of the file.
const sampleRows = 20

// propose is the mapping proposed for imp's file before one is saved (ADR 0138): a header that
// names an alias key, a core attribute or a Custom field of the Workspace (in any case, with or
// without spaces, dashes or underscores), or Tags, is mapped to it, each target once, the first
// header that names it; a header of a CSV export of Contacts is mapped as the export means it
// (exported), so a Workspace's export imports into another as it is, but for a column the import's
// Member's Role may not save (a new Custom field, a Suppression). Such columns, blank headers,
// repeated headers and unrecognized headers need a decision (ADR 0288). A date column gets the one
// format its sample's cells all read in (read back as written, csvfile.Unguarded), none when
// several do or none does: the Member chooses then;
// a column whose sample is blank gets the format the export writes (ISO for a date, RFC 3339 for a
// time). Numbers are proposed with a point, a comma in a file separated by semicolons; the Tag for
// every row is "Imported" and the date.
func (m *Module) propose(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport) (csvimport.Mapping, error) {
	sample, err := sampleOf(ctx, s, imp)
	if err != nil {
		return csvimport.Mapping{}, err
	}
	defined, err := s.CustomField().Query().All(ctx)
	if err != nil {
		return csvimport.Mapping{}, err
	}
	zone, err := workspaceZone(ctx, s)
	if err != nil {
		return csvimport.Mapping{}, err
	}
	targets := map[string]csvimport.Column{"tags": {Kind: csvimport.KindTags}}
	for _, k := range keys {
		targets[headerKey(k)] = csvimport.Column{Kind: csvimport.KindKey, Key: k}
	}
	for _, a := range attributes {
		targets[headerKey(a)] = csvimport.Column{Kind: csvimport.KindAttribute, Attribute: a}
	}
	fields := lo.SliceToMap(defined, func(f *ent.CustomField) (string, customfieldtype.Type) { return f.Key, f.Type })
	for _, f := range defined {
		if _, taken := targets[headerKey(f.Key)]; !taken {
			targets[headerKey(f.Key)] = csvimport.Column{Kind: csvimport.KindCustomField, Key: f.Key}
		}
	}
	mapping := csvimport.Mapping{
		DecimalSeparator: lo.Ternary(imp.Delimiter == csvimport.DelimiterSemicolon, csvimport.DecimalComma, csvimport.DecimalPoint),
		Tag:              "Imported " + m.now().In(zone).Format("2006-01-02"),
	}
	ms, _, err := m.membership(ctx, s, imp)
	if err != nil {
		return csvimport.Mapping{}, err
	}
	export := exported{fields: fields, sep: mapping.DecimalSeparator}
	if ms != nil {
		export.role = ms.Role
	}
	headers := lo.CountValuesBy(imp.Header, proposalHeaderKey)
	used := map[string]bool{}
	for at, h := range imp.Header {
		key := headerKey(h)
		if key == "" || headers[proposalHeaderKey(h)] > 1 {
			mapping.Columns = append(mapping.Columns, csvimport.Column{Kind: csvimport.KindUndecided})
			continue
		}
		cells := lo.Map(sample, func(cells []string, _ int) string { return csvfile.Unguarded(lo.NthOrEmpty(cells, at)) })
		col, ok := export.column(h, at, cells)
		if !ok {
			col, ok = targets[key]
		}
		target := targetOf(col)
		if !ok || used[target] {
			mapping.Columns = append(mapping.Columns, csvimport.Column{Kind: csvimport.KindUndecided})
			continue
		}
		used[target] = target != ""
		switch {
		case col.Attribute == fieldname.Birthday:
			col.DateFormat = proposedFormat(cells, csvimport.DateISO)
		case col.Kind == csvimport.KindCustomField && fields[col.Key] == customfieldtype.Datetime:
			col.DateFormat = proposedFormat(cells, csvimport.DateTimeRFC3339)
		}
		mapping.Columns = append(mapping.Columns, col)
	}
	times(mapping.Columns, imp.Header)
	return mapping, nil
}

// targetOf is the value a column writes, which no other column of its mapping may write: its key,
// attribute, Custom field, whether its address is verified, or its Channel's consent or
// Engagement tracking; "" for a column whose
// kind several columns may be (Tags, a refusal, a time, an ignored column).
func targetOf(col csvimport.Column) string {
	switch col.Kind {
	case csvimport.KindKey:
		return "key:" + col.Key
	case csvimport.KindAttribute:
		return "attribute:" + col.Attribute
	case csvimport.KindCustomField, csvimport.KindNewCustomField:
		return "customField:" + col.Key
	case csvimport.KindConsent, csvimport.KindEngagementTracking:
		return string(col.Kind) + ":" + string(col.Fact.Channel)
	case csvimport.KindEmailVerified:
		return string(col.Kind)
	case csvimport.KindTags, csvimport.KindRefusal, csvimport.KindTime, csvimport.KindIgnore, csvimport.KindUndecided:
	}
	return ""
}

// proposalHeaderKey preserves exact application-export headers before generic alias matching.
func proposalHeaderKey(header string) string {
	exact := strings.TrimSpace(header)
	if _, channelPart := channelParts[exact]; channelPart || strings.HasPrefix(exact, contactsexport.CustomFieldPrefix) {
		return exact
	}
	return headerKey(header)
}

// headerKey is a header as a proposal matches it: lower case, without spaces, dashes and
// underscores.
func headerKey(h string) string {
	return strings.NewReplacer(" ", "", "-", "", "_", "").Replace(strings.ToLower(strings.TrimSpace(h)))
}

// proposedFormat is the one date format every non-blank cell reads in, "" when none or several do,
// blank when every cell is blank.
func proposedFormat(cells []string, blank csvimport.DateFormat) csvimport.DateFormat {
	filled := lo.Filter(cells, func(c string, _ int) bool { return strings.TrimSpace(c) != "" })
	if len(filled) == 0 {
		return blank
	}
	fits := lo.Filter(csvimport.DateFormats, func(f csvimport.DateFormat, _ int) bool {
		return lo.EveryBy(filled, func(c string) bool { _, reason := contacts.ReadDatetime(c, f); return reason == "" })
	})
	// Dates alone read alike in ISO and in RFC 3339 (its full-date): ISO is proposed then.
	if lo.Contains(fits, csvimport.DateISO) {
		fits = lo.Without(fits, csvimport.DateTimeRFC3339)
	}
	if len(fits) != 1 {
		return ""
	}
	return fits[0]
}

// sampleOf are the cells of the first rows of imp's file.
func sampleOf(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport) ([][]string, error) {
	var sample [][]string
	for rec, err := range records(ctx, s, imp) {
		if err != nil {
			return nil, err
		}
		sample = append(sample, rec.cells)
		if len(sample) == sampleRows {
			break
		}
	}
	return sample, nil
}
