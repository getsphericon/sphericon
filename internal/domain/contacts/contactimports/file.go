package contactimports

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"iter"
	"slices"
	"unicode/utf8"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contactimportchunk"
	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/kernel/bounds/contactimportbounds"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/internal/kernel/seqreader"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/vocabulary/csvimport"
)

// ChunkSize is the size of the parts a file is kept in (ADR 0138): its job reads from the chunk its
// checkpoint names rather than the whole file. Every chunk but the last is this size.
const ChunkSize = 1 << 20

// bom is the UTF-8 byte order mark a spreadsheet may begin its file with.
var bom = []byte("\xEF\xBB\xBF")

// Refusals of an upload: the file is refused whole.
var (
	// ErrNUL means the file holds a NUL byte, which the database stores in no text.
	ErrNUL     = validation.Refuse("contactimports: the file holds a NUL character", i18n.ErrorsContactImportNul)
	ErrNotUTF8 = validation.Refuse("contactimports: the file is not UTF-8", i18n.ErrorsContactImportNotUtf8)
	// ErrNoHeader means the file has no row, so no header.
	ErrNoHeader = validation.Refuse("contactimports: the file has no header row", i18n.ErrorsContactImportNoHeader)
	// ErrTooManyColumns means a row has more cells than an import maps columns.
	ErrTooManyColumns = validation.Refuse("contactimports: the file has too many columns", i18n.ErrorsContactImportTooManyColumns)
	// ErrUnparsable means the file cannot be read as CSV: the refusal names the line.
	ErrUnparsable = validation.Refuse("contactimports: the file cannot be read as CSV", i18n.ErrorsContactImportUnparsable)
)

// UploadInput is an uploaded file and the Membership of the Member who uploads it.
type UploadInput struct {
	File         io.Reader
	MembershipID int64
}

// Upload keeps a CSV file of Contacts as a new import of the Workspace, `uploaded`, after reading
// it whole: it must be UTF-8 (a byte order mark is allowed and dropped), its cells separated by
// commas, semicolons or tabs (whichever its header row has most of outside quotes), its first row a
// header, no row of more cells than the contract's columns, and every row readable by the standard
// library's CSV reader; anything else is refused whole. The rows below the header are counted, and those with
// another number of cells than the header, which the run refuses. The file is kept as chunks of
// ChunkSize in the import's transaction.
func (m *Module) Upload(ctx context.Context, s *scoped.Scoped, in UploadInput) (View, error) {
	data, err := io.ReadAll(in.File)
	if err != nil {
		return View{}, err
	}
	facts, err := Inspect(data)
	if err != nil {
		return View{}, err
	}
	data = facts.Body
	ms, err := s.Membership().Query().Where(membership.ID(in.MembershipID)).WithUser().Only(ctx)
	if err != nil {
		return View{}, err
	}
	var imp *ent.ContactImport
	err = m.bus.WithinScopedTx(ctx, s, func(ts *scoped.Scoped) error {
		imp, err = ts.ContactImport().Create().
			SetMembershipID(in.MembershipID).
			SetProgressState(csvimport.ProgressStateUploaded).
			SetMemberName(ms.Edges.User.Name).
			SetDelimiter(facts.Delimiter).
			SetHeader(facts.Header).
			SetSize(int64(len(data))).
			SetRowCount(facts.Rows).
			SetMalformedRows(facts.Malformed).
			Save(ctx)
		if err != nil {
			return err
		}
		var chunks []*scoped.ContactImportChunkScopedCreate
		for part := range slices.Chunk(data, ChunkSize) {
			chunks = append(chunks, ts.ContactImportChunk().Create().SetContactImportID(imp.ID).SetSeq(len(chunks)).SetData(part))
		}
		return ts.ContactImportChunk().CreateBulk(chunks...).Exec(ctx)
	})
	if err != nil {
		return View{}, err
	}
	return m.view(ctx, s, imp)
}

// File is what an upload reads of its file: its body without the byte order mark, the delimiter
// of its cells, its header, its rows below the header and those with another number of cells.
type File struct {
	Body      []byte
	Delimiter csvimport.Delimiter
	Header    []string
	Rows      int
	Malformed int
}

// Reader is the CSV reader of the file's body, its header row first: any number of cells per row,
// quotes strict.
func (f File) Reader() *csv.Reader { return newReader(bytes.NewReader(f.Body), f.Delimiter) }

// Inspect reads a file whole as Upload keeps it, or refuses it as Upload says: ErrNUL, ErrNotUTF8,
// ErrNoHeader, ErrTooManyColumns or ErrUnparsable.
func Inspect(data []byte) (File, error) {
	data = bytes.TrimPrefix(data, bom)
	if bytes.IndexByte(data, 0) >= 0 {
		return File{}, ErrNUL
	}
	if !utf8.Valid(data) {
		return File{}, ErrNotUTF8
	}
	f := File{Body: data, Delimiter: detectDelimiter(data)}
	// Before any row is read: the reader allocates every cell of a row before it returns it.
	if widerThan(data, f.Delimiter, contactimportbounds.ColumnsMaxItems) {
		return File{}, ErrTooManyColumns.Args(map[string]any{"Max": contactimportbounds.ColumnsMaxItems})
	}
	r := f.Reader()
	header, err := r.Read()
	if errors.Is(err, io.EOF) {
		return File{}, ErrNoHeader
	}
	if err != nil {
		return File{}, unparsable(err)
	}
	f.Header = header
	r.ReuseRecord = true // the rows are only counted
	for {
		record, err := r.Read()
		if errors.Is(err, io.EOF) {
			return f, nil
		}
		if err != nil {
			return File{}, unparsable(err)
		}
		f.Rows++
		if len(record) != len(header) {
			f.Malformed++
		}
	}
}

// unparsable is ErrUnparsable naming the line the reader stopped at.
func unparsable(err error) error {
	line := 0
	if pe, ok := errors.AsType[*csv.ParseError](err); ok {
		line = pe.Line
	}
	return ErrUnparsable.Args(map[string]any{"Line": line})
}

// delimiters are the characters a file may separate its cells by, by the ent enum.
var delimiters = map[csvimport.Delimiter]rune{
	csvimport.DelimiterComma:     ',',
	csvimport.DelimiterSemicolon: ';',
	csvimport.DelimiterTab:       '\t',
}

// detectDelimiter is the delimiter a file's header row has most of outside quotes; a comma when it
// has none.
func detectDelimiter(data []byte) csvimport.Delimiter {
	counts := map[rune]int{}
	quoted := false
	for _, c := range data {
		if c == '"' {
			quoted = !quoted
			continue
		}
		if !quoted && (c == '\n' || c == '\r') {
			break
		}
		if !quoted {
			counts[rune(c)]++
		}
	}
	best := csvimport.DelimiterComma
	for _, d := range []csvimport.Delimiter{csvimport.DelimiterSemicolon, csvimport.DelimiterTab} {
		if counts[delimiters[d]] > counts[delimiters[best]] {
			best = d
		}
	}
	return best
}

// widerThan reports whether a row of data has more than cells cells, counting its delimiters outside
// quotes without keeping anything of it. A quote that does not open a cell puts the count out of step,
// and the reader refuses the file at that quote, before the rows after it.
func widerThan(data []byte, d csvimport.Delimiter, cells int) bool {
	delimiter := delimiters[d]
	n, quoted := 1, false
	for _, c := range data {
		switch {
		case c == '"':
			quoted = !quoted
		case quoted:
		case c == '\n':
			n = 1
		case rune(c) == delimiter:
			n++
			if n > cells {
				return true
			}
		}
	}
	return false
}

// newReader is the standard library's CSV reader of a file with the delimiter: any number of cells
// per row (a row whose count differs is refused by the run, not the reader), quotes strict.
func newReader(r io.Reader, d csvimport.Delimiter) *csv.Reader {
	reader := csv.NewReader(r)
	reader.Comma = delimiters[d]
	reader.FieldsPerRecord = -1
	return reader
}

// chunksFrom are the bytes of imp's file from offset, one chunk read at a time from the one that
// holds it.
func chunksFrom(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport, offset int64) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		skip := offset % ChunkSize
		for seq := int(offset / ChunkSize); ; seq++ {
			chunk, err := s.ContactImportChunk().Query().
				Where(contactimportchunk.ContactImportID(imp.ID), contactimportchunk.Seq(seq)).
				Only(ctx)
			if ent.IsNotFound(err) {
				return
			}
			if err != nil {
				yield(nil, fmt.Errorf("read chunk %d: %w", seq, err))
				return
			}
			if !yield(chunk.Data[min(skip, int64(len(chunk.Data))):], nil) {
				return
			}
			skip = 0
		}
	}
}

// record is a row of the file below its header: its number, from 1, its cells, and the offset in
// the file where the row after it begins.
type record struct {
	row   int
	cells []string
	next  int64
}

// records are the rows of imp's file below its header, from the start.
func records(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport) iter.Seq2[record, error] {
	return recordsFrom(ctx, s, imp, 0, 0)
}

// recordsFrom are the rows of imp's file from the offset in it where the row after row begins: the
// header is skipped when row is 0, so the first is row 1.
func recordsFrom(ctx context.Context, s *scoped.Scoped, imp *ent.ContactImport, row int, offset int64) iter.Seq2[record, error] {
	return func(yield func(record, error) bool) {
		file := seqreader.New(chunksFrom(ctx, s, imp, offset))
		defer cleanup.Close(file, "the file of a contact import")
		r := newReader(file, imp.Delimiter)
		if row == 0 {
			if _, err := r.Read(); err != nil {
				yield(record{}, err)
				return
			}
		}
		for {
			cells, err := r.Read()
			if errors.Is(err, io.EOF) {
				return
			}
			if err != nil {
				yield(record{}, err)
				return
			}
			row++
			if !yield(record{row: row, cells: cells, next: offset + r.InputOffset()}, nil) {
				return
			}
		}
	}
}
