package contacts

import (
	"encoding/csv"
	"encoding/json"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/samber/lo"
	"github.com/shopspring/decimal"

	"github.com/getsphericon/sphericon/internal/kernel/fieldname"
	"github.com/getsphericon/sphericon/internal/kernel/patch"
	"github.com/getsphericon/sphericon/internal/kernel/phone"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
	"github.com/getsphericon/sphericon/internal/vocabulary/customfieldtype"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// The readers turn the text of a CSV import's cell into the value of a Contact's field (ADR 0138),
// one per field type, each in the format the Member chose for its column. Each returns a value or
// the reason it read none (a csvimport.Reason, "" when it read one); a value one cannot read is
// dropped from its row and reported, never guessed. A blank cell is no value: the caller leaves
// it out before a reader sees it, so a blank cell changes nothing.

// ReadTextAttribute sets the text core attribute of the contract's name on core to the value of a
// cell. A cell it cannot read, and a name of no text attribute, leave core as it is.
func ReadTextAttribute(core *Core, name, cell string) csvimport.Reason {
	a, ok := textAttributes[name]
	if !ok {
		return ""
	}
	v, reason := a.read(cell)
	if reason != "" {
		return reason
	}
	*a.field(core) = patch.Set(v)
	return ""
}

// ReadCountry is an ISO 3166-1 alpha-2 country code, in upper case.
func ReadCountry(cell string) (string, csvimport.Reason) {
	return textAttributes[fieldname.Country].read(cell)
}

func (a textAttribute) read(cell string) (string, csvimport.Reason) {
	v, ok := a.value(cell)
	if !ok {
		return "", a.reason
	}
	return v, ""
}

// ReadNumber is a number written with sep as its decimal separator: an optional sign,
// digits and at most one separator, no grouping and no exponent. A number too large to hold is
// refused, as is anything else.
func ReadNumber(cell string, sep csvimport.DecimalSeparator) (json.Number, csvimport.Reason) {
	s := strings.TrimSpace(cell)
	if s == "" || strings.ContainsAny(s, "eE_ ") {
		return "", csvimport.ReasonNotNumber
	}
	other := lo.Ternary(sep == csvimport.DecimalComma, csvimport.DecimalPoint, csvimport.DecimalComma)
	if strings.Contains(s, other.Char()) || strings.Count(s, sep.Char()) > 1 {
		return "", csvimport.ReasonNotNumber
	}
	s = strings.Replace(s, sep.Char(), ".", 1)
	digits := strings.TrimLeft(s, "+-")
	if len(s)-len(digits) > 1 || digits == "" || digits == "." || strings.ContainsFunc(digits, func(r rune) bool { return r != '.' && (r < '0' || r > '9') }) {
		return "", csvimport.ReasonNotNumber
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(v, 0) {
		return "", csvimport.ReasonNotNumber
	}
	// Keep the accepted range, but normalize the CSV spelling without passing its digits
	// through the rounded float. A leading plus or decimal point is not valid JSON.
	number, err := decimal.NewFromString(s)
	if err != nil {
		return "", csvimport.ReasonNotNumber
	}
	return json.Number(number.String()), ""
}

// booleans are the spellings ReadBool takes, in lower case.
var booleans = map[string]bool{
	"true": true, "false": false,
	"yes": true, "no": false,
	"1": true, "0": false,
	"t": true, "f": false,
	"y": true, "n": false,
}

// ReadBool is a boolean written true/false, yes/no, 1/0, t/f or y/n, in any case.
func ReadBool(cell string) (bool, csvimport.Reason) {
	v, ok := booleans[strings.ToLower(strings.TrimSpace(cell))]
	if !ok {
		return false, csvimport.ReasonNotBoolean
	}
	return v, ""
}

// ReadDate is a calendar date written in format f, as midnight UTC of that date (how a birthday is
// held). A date and time (rfc3339) gives its date in loc, the Workspace's time zone.
func ReadDate(cell string, f csvimport.DateFormat, loc *time.Location) (time.Time, csvimport.Reason) {
	t, dated, reason := parseDate(cell, f)
	if reason != "" {
		return time.Time{}, reason
	}
	if !dated {
		t = t.In(loc)
	}
	return localcalendar.DateOf(t).Midnight(), ""
}

// ReadMoment is when a consent fact occurred, written in format f (ADR 0154): a date and time
// (rfc3339) at its offset, a date alone at the start of that day in loc, the Workspace's time zone.
func ReadMoment(cell string, f csvimport.DateFormat, loc *time.Location) (time.Time, csvimport.Reason) {
	t, dated, reason := parseDate(cell, f)
	if reason != "" {
		return time.Time{}, reason
	}
	if dated {
		year, month, day := t.Date()
		return time.Date(year, month, day, 0, 0, 0, 0, loc), ""
	}
	return t, ""
}

// ReadDatetime is the value of a datetime Custom field written in format f, in an ISO form the
// field's type reads (TypeReads): a date as `2006-01-02`, which is read in the Workspace time zone
// as every value without an offset is, and a date and time (rfc3339) with its offset.
func ReadDatetime(cell string, f csvimport.DateFormat) (string, csvimport.Reason) {
	t, dated, reason := parseDate(cell, f)
	if reason != "" {
		return "", reason
	}
	if dated {
		return t.Format(time.DateOnly), ""
	}
	return t.Format(time.RFC3339), ""
}

// parseDate reads cell in format f: the date it writes and whether it is a date alone. RFC 3339
// writes a date alone as its full-date (`2006-01-02`), as a datetime Custom field holds one, so
// an rfc3339 column reads one too.
func parseDate(cell string, f csvimport.DateFormat) (time.Time, bool, csvimport.Reason) {
	layout := f.Layout()
	if layout == "" {
		return time.Time{}, false, csvimport.ReasonNotDate
	}
	cell = strings.TrimSpace(cell)
	dated := f != csvimport.DateTimeRFC3339
	t, err := time.Parse(layout, cell)
	if err != nil && !dated {
		t, err = time.Parse(time.DateOnly, cell)
		dated = true
	}
	if err != nil || t.Year() < 1 {
		return time.Time{}, false, csvimport.ReasonNotDate
	}
	return t, dated, ""
}

// ReadPhone is a phone number in E.164 (ADR 0075): one written without its country code is read in
// country, the row's or the import's default, and refused when there is none.
func ReadPhone(cell, country string) (string, csvimport.Reason) {
	v, err := phone.Normalize(cell, country)
	if err != nil {
		return "", csvimport.ReasonNotPhone
	}
	return v, ""
}

// ReadEmail is an email address as the Contact intake takes it: one bare address, in its Email
// case.
func ReadEmail(cell string) (string, csvimport.Reason) {
	v, err := validation.ParseEmail(FieldEmail, cell)
	if err != nil {
		return "", csvimport.ReasonNotEmail
	}
	return v.String(), ""
}

// ReadTags are the Tag names of a cell, written as one CSV record (comma-separated, a name holding
// a comma quoted, spaces after a comma allowed), each trimmed; a cell no CSV reader reads is refused; blank names are left out, and a name longer than a Tag takes
// refuses the cell.
func ReadTags(cell string) ([]string, csvimport.Reason) {
	r := csv.NewReader(strings.NewReader(cell))
	r.FieldsPerRecord = -1
	r.TrimLeadingSpace = true
	record, err := r.Read()
	if err != nil {
		return nil, csvimport.ReasonNotTag
	}
	var names []string
	for _, raw := range record {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		name, err := validation.Name(raw)
		if err != nil {
			return nil, csvimport.ReasonNotTag
		}
		names = append(names, name)
	}
	return names, ""
}

// ReadCustomField is the value of a Custom field of type t: a number written with sep, a boolean,
// a datetime in format f, or a string as written (trimmed). The value is of the JSON type the
// field's type reads (TypeReads).
func ReadCustomField(t customfieldtype.Type, cell string, sep csvimport.DecimalSeparator, f csvimport.DateFormat) (any, csvimport.Reason) {
	switch t {
	case customfieldtype.Number:
		return asAny(ReadNumber(cell, sep))
	case customfieldtype.Bool:
		return asAny(ReadBool(cell))
	case customfieldtype.Datetime:
		return asAny(ReadDatetime(cell, f))
	case customfieldtype.String:
		// A string is the cell as written, below.
	}
	return strings.TrimSpace(cell), ""
}

func asAny[T any](v T, reason csvimport.Reason) (any, csvimport.Reason) {
	if reason != "" {
		return nil, reason
	}
	return v, ""
}
