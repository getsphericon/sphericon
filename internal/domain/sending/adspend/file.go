package adspend

import (
	"cmp"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contactimports"
	"github.com/getsphericon/sphericon/internal/domain/contacts/contacts"
	"github.com/getsphericon/sphericon/internal/kernel/batch"
	"github.com/getsphericon/sphericon/internal/kernel/csvfile"
	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/money"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/adspendorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

const (
	// maxFileRows is the most rows of one file, which a request reads and writes while the Member
	// waits: over a year of a hundred campaigns.
	maxFileRows = 50_000
	// maxWrongRows is how many wrong rows of a file are told.
	maxWrongRows = 100
	// maxNumberLength is the most characters of a cell that holds a number: far over any amount or
	// count, and short enough to read at no cost.
	maxNumberLength = 64
)

// Refusals of a file, which is then refused whole, and of a cell or a row of it. A file that cannot be
// read as CSV is refused as an import of Contacts refuses it.
var (
	// ErrColumnMissing: the header names no column of a value every row needs (Args "Column").
	ErrColumnMissing = validation.Refuse("adspend: the file lacks a column", i18n.ErrorsAdSpendColumnMissing)
	// ErrColumnRepeated: two columns hold the same value (Args "First", "Second").
	ErrColumnRepeated = validation.Refuse("adspend: a column is repeated", i18n.ErrorsAdSpendColumnRepeated)
	// ErrTooManyRows: the file has more than maxFileRows (Args "Max").
	ErrTooManyRows = validation.Refuse("adspend: too many rows", i18n.ErrorsAdSpendTooManyRows)
	// ErrCellCount: the row has another number of cells than the header.
	ErrCellCount = validation.Refuse("adspend: the row has another number of cells", i18n.ErrorsAdSpendCellCount)
	// ErrNotDate: the day is not written in the file's date format.
	ErrNotDate = validation.RefuseField(fieldname.Day, "adspend: not a date", i18n.ErrorsAdSpendNotDate)
	// ErrNotNumber: a cell is not a number written with the file's decimal separator.
	ErrNotNumber = validation.Refuse("adspend: not a number", i18n.ErrorsAdSpendNotNumber)
	// ErrNotWhole: a count is not a whole number.
	ErrNotWhole = validation.Refuse("adspend: not a whole number", i18n.ErrorsAdSpendNotWhole)
)

// FileInput is a CSV file of ad spend and how it writes its dates and numbers, which the Member who
// has it says: 03/04 is two days, and a file does not tell which.
type FileInput struct {
	File             io.Reader
	DateFormat       csvimport.DateFormat
	DecimalSeparator csvimport.DecimalSeparator
}

// File is what a file of ad spend holds.
type File struct {
	// RightRows and WrongRows are how many rows are kept and how many are not.
	RightRows int
	WrongRows int
	// Wrong are the first maxWrongRows of the wrong rows, in the order of the file.
	Wrong []WrongRow
	// FirstDay and LastDay are the period of the right rows, nil with none.
	FirstDay *time.Time
	LastDay  *time.Time
	// Totals are what the right rows spent, by currency in alphabetical order.
	Totals []money.Amount
	// Ignored are the columns that hold nothing of ad spend, as the header names them.
	Ignored []string
	// Elsewhere are the places that hold spend of the right rows' campaigns on their days already,
	// besides the rows a file gave for the same account. Only a preview says it.
	Elsewhere []Elsewhere
}

// WrongRow is a row that is not kept: its line of the file, the header's the first, and why.
type WrongRow struct {
	Line int
	Why  i18n.Text
}

// PreviewFile reads a file and says what it holds. It keeps nothing.
func (m *Module) PreviewFile(ctx context.Context, s *scoped.Scoped, in FileInput) (File, error) {
	r, err := read(in)
	if err != nil {
		return File{}, err
	}
	found, err := near(ctx, s, saying(r.items))
	if err != nil {
		return File{}, err
	}
	r.items = heldOf(found, adspendorigin.File).settle(r.items)
	out := r.tell()
	out.Elsewhere = elsewhereOf(adspendorigin.File, right(r.items), found)
	return out, nil
}

// LoadFile keeps the right rows of a file, each in the place of the one a file gave before for its
// account, campaign and day, and says what became of the file as PreviewFile does. The rows are of one
// load, made by the Member of loader, by which they are undone at once (UndoLoad). All of it is one
// transaction, so a load that fails leaves nothing.
func (m *Module) LoadFile(ctx context.Context, s *scoped.Scoped, in FileInput, loader *ent.Membership) (File, error) {
	r, err := read(in)
	if err != nil {
		return File{}, err
	}
	r.items, err = m.keep(ctx, s, giver{origin: adspendorigin.File, loader: &loader.ID}, r.items)
	if err != nil {
		return File{}, err
	}
	return r.tell(), nil
}

// reading is a file that was read: its rows, right and wrong, and the line each begins on.
type reading struct {
	columns

	items []batch.Item[checked]
	lines []int
}

func read(in FileInput) (reading, error) {
	data, err := io.ReadAll(in.File)
	if err != nil {
		return reading{}, err
	}
	csvFile, err := contactimports.Inspect(data)
	if err != nil {
		return reading{}, err
	}
	if csvFile.Rows > maxFileRows {
		return reading{}, ErrTooManyRows.Args(map[string]any{"Max": maxFileRows})
	}
	columns, err := columnsOf(csvFile.Header)
	if err != nil {
		return reading{}, err
	}
	items, lines, err := columns.rows(csvFile.Reader(), in)
	if err != nil {
		return reading{}, err
	}
	return reading{columns: columns, items: refuseRepeated(items), lines: lines}, nil
}

// The names a column of the file may have for each value, in any letter case and with any spaces or
// signs between the words: ours, and those of the reports of Google Ads ("Impr.", "Customer ID") and
// Meta Ads ("Amount spent", "Clicks (all)"), as their help names them.
var columnNames = map[string][]string{
	fieldname.Day:          {"day", "date"},
	fieldname.AccountID:    {"accountid", "customerid"},
	fieldname.CampaignID:   {"campaignid"},
	fieldname.CampaignName: {"campaign", "campaignname"},
	fieldname.Currency:     {"currency", "currencycode"},
	fieldname.Spend:        {"spend", "cost", "amountspent"},
	fieldname.Impressions:  {"impressions", "impr"},
	fieldname.Clicks:       {"clicks", "clicksall"},
}

// columns are where a file holds each value, by its field.
type columns struct {
	header  []string
	at      map[string]int
	ignored []string
	// currency is the one the header of the amount names, as "Amount spent (USD)" does; empty when it
	// names none. A column of the currency goes before it.
	currency string
}

// allOf is what an export writes in a currency's place for a figure of every kind, as in
// "Clicks (all)". It is the code of the Albanian lek too, which no header is taken to mean.
const allOf = "ALL"

// amountIn is the header of an amount that names its currency.
var amountIn = regexp.MustCompile(`^(.+)\(([A-Z]{3})\)$`)

// fieldNamed is the field a header names, empty for none, and the currency it names with it.
func fieldNamed(header string) (field, currency string) {
	if parts := amountIn.FindStringSubmatch(strings.TrimSpace(header)); len(parts) == 3 && parts[2] != allOf && money.Known(parts[2]) &&
		slices.Contains(columnNames[fieldname.Spend], bare(parts[1])) {
		return fieldname.Spend, parts[2]
	}
	field, _ = lo.FindKeyBy(columnNames, func(_ string, names []string) bool { return slices.Contains(names, bare(header)) })
	return field, ""
}

// columnsOf finds the values in a header, or refuses a file that lacks one every row needs or has one
// twice.
func columnsOf(header []string) (columns, error) {
	c := columns{header: header, at: map[string]int{}}
	for i, name := range header {
		field, currency := fieldNamed(name)
		first, taken := c.at[field]
		switch {
		case field == "":
			c.ignored = append(c.ignored, name)
		case taken:
			return columns{}, ErrColumnRepeated.Args(map[string]any{"First": header[first], "Second": name})
		default:
			c.at[field] = i
			c.currency = cmp.Or(c.currency, currency)
		}
	}
	for _, needed := range []struct {
		name   string
		fields []string
	}{
		{"Day", []string{fieldname.Day}},
		{"Campaign", []string{fieldname.CampaignName, fieldname.CampaignID}},
		{"Currency", []string{fieldname.Currency}},
		{"Spend", []string{fieldname.Spend}},
	} {
		named := needed.name == "Currency" && c.currency != ""
		if !named && !lo.SomeBy(needed.fields, func(f string) bool { return lo.HasKey(c.at, f) }) {
			return columns{}, ErrColumnMissing.Args(map[string]any{"Column": needed.name})
		}
	}
	return c, nil
}

// bare is a column's name in small letters without anything between its words.
func bare(name string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, name)
}

// rows reads each row below the header, and the line it begins on.
func (c columns) rows(r *csv.Reader, in FileInput) (items []batch.Item[checked], lines []int, err error) {
	if _, err := r.Read(); err != nil {
		return nil, nil, err
	}
	for {
		cells, err := r.Read()
		if errors.Is(err, io.EOF) {
			return items, lines, nil
		}
		if err != nil {
			return nil, nil, err
		}
		line, _ := r.FieldPos(0)
		row, err := c.row(cells, in)
		items, lines = append(items, batch.Item[checked]{Value: row, Err: err}), append(lines, line)
	}
}

// row reads the cells of one row, or refuses every one of them that is wrong; a wrong row still says
// the campaign and the day it could read.
func (c columns) row(cells []string, in FileInput) (checked, error) {
	if len(cells) != len(c.header) {
		return checked{}, ErrCellCount
	}
	row := Row{
		AccountID:    c.cell(cells, fieldname.AccountID),
		CampaignID:   c.cell(cells, fieldname.CampaignID),
		CampaignName: c.cell(cells, fieldname.CampaignName),
		Currency:     strings.ToUpper(c.cell(cells, fieldname.Currency)),
	}
	if !lo.HasKey(c.at, fieldname.Currency) {
		row.Currency = c.currency
	}
	var dayErr, spendErr, impressionsErr, clicksErr error
	row.Day, dayErr = day(c.cell(cells, fieldname.Day), in.DateFormat)
	row.Spend, spendErr = number(fieldname.Spend, c.cell(cells, fieldname.Spend), in.DecimalSeparator)
	row.Impressions, impressionsErr = whole(fieldname.Impressions, c.cell(cells, fieldname.Impressions), in.DecimalSeparator)
	row.Clicks, clicksErr = whole(fieldname.Clicks, c.cell(cells, fieldname.Clicks), in.DecimalSeparator)
	if err := validation.Fields(dayErr, spendErr, impressionsErr, clicksErr); err != nil {
		return checked{Row: row}, err
	}
	return check(row)
}

// cell is the cell of the field's column as it was before a spreadsheet guarded it, empty with no such
// column.
func (c columns) cell(cells []string, field string) string {
	at, ok := c.at[field]
	if !ok {
		return ""
	}
	return strings.TrimSpace(csvfile.Unguarded(cells[at]))
}

// day reads a day of the ad account. A date and time gives the date it writes, whatever its offset: it
// is the account's.
func day(cell string, format csvimport.DateFormat) (time.Time, error) {
	if format == csvimport.DateTimeRFC3339 {
		if at, err := time.Parse(time.RFC3339, cell); err == nil {
			cell = at.Format(time.DateOnly)
		}
	}
	d, reason := contacts.ReadDate(cell, format, time.UTC)
	if reason != "" {
		return time.Time{}, ErrNotDate
	}
	return d, nil
}

// numbers are the forms of a number by its decimal separator: digits, whole or in groups of three
// (1,234.56 or 1.234,56), and the decimals.
var numbers = map[csvimport.DecimalSeparator]*regexp.Regexp{
	csvimport.DecimalPoint: regexp.MustCompile(`^-?(\d+|\d{1,3}([, '\x{00a0}\x{202f}]\d{3})+)(\.\d+)?$`),
	csvimport.DecimalComma: regexp.MustCompile(`^-?(\d+|\d{1,3}([. '\x{00a0}\x{202f}]\d{3})+)(,\d+)?$`),
}

// number is the cell as a JSON number.
func number(field, cell string, separator csvimport.DecimalSeparator) (json.Number, error) {
	if utf8.RuneCountInString(cell) > maxNumberLength {
		return "", ErrNotNumber.On(field)
	}
	form, ok := numbers[separator]
	if !ok || !form.MatchString(cell) {
		return "", ErrNotNumber.On(field)
	}
	return json.Number(strings.Map(func(r rune) rune {
		switch {
		case string(r) == separator.Char():
			return '.'
		case r == '-' || unicode.IsDigit(r):
			return r
		}
		return -1
	}, cell)), nil
}

// whole is the cell as a count, nil for an empty one: it is unknown.
func whole(field, cell string, separator csvimport.DecimalSeparator) (*int64, error) {
	if cell == "" {
		return nil, nil
	}
	n, err := number(field, cell, separator)
	if err != nil {
		return nil, err
	}
	v, err := strconv.ParseInt(n.String(), 10, 64)
	if err != nil {
		return nil, ErrNotWhole.On(field)
	}
	return &v, nil
}

// tell is what the file holds.
func (r reading) tell() File {
	out := File{Ignored: r.ignored}
	totals := map[string]money.Amount{}
	for i, item := range r.items {
		if item.Err != nil {
			out.WrongRows++
			if len(out.Wrong) < maxWrongRows {
				out.Wrong = append(out.Wrong, WrongRow{Line: r.lines[i], Why: r.why(item.Err)})
			}
			continue
		}
		out.RightRows++
		spend := item.Value.spend
		totals[spend.Currency()] = totals[spend.Currency()].Plus(spend)
		if day := item.Value.Day; out.FirstDay == nil || day.Before(*out.FirstDay) {
			out.FirstDay = &day
		}
		if day := item.Value.Day; out.LastDay == nil || day.After(*out.LastDay) {
			out.LastDay = &day
		}
	}
	for _, currency := range slices.Sorted(maps.Keys(totals)) {
		out.Totals = append(out.Totals, totals[currency])
	}
	return out
}

// why is what is wrong with a row, each cell by the name its column has in the file.
func (c columns) why(err error) i18n.Text {
	fields := fieldsOf(err)
	reasons := make([]i18n.Text, 0, len(fields))
	for _, f := range fields {
		reason := i18n.Joined("; ", f.Messages...)
		if at, ok := c.at[f.Name]; ok {
			reason = i18n.Msg(i18n.AdSpendWrongCell, map[string]any{"Column": c.header[at], "Reason": reason})
		}
		reasons = append(reasons, reason)
	}
	if len(reasons) == 0 {
		return validation.TextOf(err)
	}
	return i18n.Joined("; ", reasons...)
}
