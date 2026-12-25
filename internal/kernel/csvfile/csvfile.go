// Package csvfile is the one way the app writes CSV (ADR 0138): a file a spreadsheet opens
// without running any of its cells. It begins with a UTF-8 BOM, is comma-delimited, and =, +, -,
// @, a tab or a carriage return that begins a cell is written with a leading apostrophe, since
// a spreadsheet evaluates such a cell and most cells the app writes are untrusted text (ADR 0132).
// A spreadsheet of a locale whose list separator is a semicolon cuts a line there and at a tab, not
// at the comma, so the same characters after a semicolon, a tab or a line end inside a cell are
// written the same way.
// No other package constructs the standard library's CSV writer (ast-grep rule
// one-csv-writer).
package csvfile

import (
	"bytes"
	"encoding/csv"
	"io"
	"iter"
	"strings"
)

// bom marks the file as UTF-8 for a spreadsheet that would otherwise guess its encoding.
const bom = "\xEF\xBB\xBF"

// formulaStarts are the first characters a spreadsheet reads as the start of a formula.
const formulaStarts = "=+-@\t\r"

// Writer writes records to an io.Writer as a CSV file, buffered until Flush.
type Writer struct {
	dst     io.Writer
	csv     *csv.Writer
	started bool
}

// NewWriter returns a Writer to w. Nothing is written to w before the first record.
func NewWriter(w io.Writer) *Writer {
	return &Writer{dst: w, csv: csv.NewWriter(w)}
}

// Write writes one record, the BOM first if it is the file's first; the caller's record is left
// as it is. The record may sit in the buffer until Flush.
func (w *Writer) Write(record []string) error {
	if !w.started {
		if _, err := io.WriteString(w.dst, bom); err != nil {
			return err
		}
		w.started = true
	}
	cells := make([]string, len(record))
	for i, cell := range record {
		cells[i] = neutralise(cell)
	}
	return w.csv.Write(cells)
}

// Flush writes the buffered records and returns the error of any write so far.
func (w *Writer) Flush() error {
	w.csv.Flush()
	return w.csv.Error()
}

// separators are the characters after which a spreadsheet may begin a new cell inside one of the
// file's: another locale's list separator, a tab, and a line end, which it does not read as quoted
// once a line is cut elsewhere than the file was written.
const separators = ";\t\n\r"

// neutralise puts an apostrophe before each character a spreadsheet would run, at the start of a
// cell and after a separator inside it.
func neutralise(cell string) string {
	var b strings.Builder
	from := 0
	for i := range len(cell) {
		if startsCell(cell, i) && strings.IndexByte(formulaStarts, cell[i]) >= 0 {
			b.WriteString(cell[from:i])
			b.WriteByte('\'')
			from = i
		}
	}
	if from == 0 && b.Len() == 0 {
		return cell
	}
	b.WriteString(cell[from:])
	return b.String()
}

// startsCell reports whether a spreadsheet may read a cell as beginning at i.
func startsCell(cell string, i int) bool {
	return i == 0 || strings.IndexByte(separators, cell[i-1]) >= 0
}

// guardedStarts are the characters a guarded cell read back has after its apostrophe: the
// formulaStarts, and the line feed of a cell that began with CRLF, since a CSV reader gives a CRLF
// in a cell back as LF.
const guardedStarts = formulaStarts + "\n"

// Unguarded is a cell read from a file as the writer was given it: each apostrophe neutralise puts
// before a character a spreadsheet would run is taken off, once. An apostrophe anywhere else is
// the cell's own and stays, so only a cell that held an apostrophe and such a character or a line
// end, at its start or after a separator, before it was written reads back otherwise.
func Unguarded(cell string) string {
	var b strings.Builder
	from := 0
	for i := 0; i+1 < len(cell); i++ {
		if cell[i] == '\'' && startsCell(cell, i) && strings.IndexByte(guardedStarts, cell[i+1]) >= 0 {
			b.WriteString(cell[from:i])
			from = i + 1
		}
	}
	b.WriteString(cell[from:])
	return b.String()
}

// Chunks writes each page of records as one chunk of a CSV file, the BOM in the first, for a
// module that yields a file instead of writing it (ADR 0111) and a driver that streams it
// (internal/kernel/seqreader). A chunk is the caller's to keep. The pages are read only as the
// chunks are; an error of the pages, or of the writer, ends the chunks with it.
func Chunks(pages iter.Seq2[[][]string, error]) iter.Seq2[[]byte, error] {
	return func(yield func([]byte, error) bool) {
		var buf bytes.Buffer
		w := NewWriter(&buf)
		for page, err := range pages {
			if err != nil {
				yield(nil, err)
				return
			}
			if err := w.writePage(page); err != nil {
				yield(nil, err)
				return
			}
			if !yield(bytes.Clone(buf.Bytes()), nil) {
				return
			}
			buf.Reset()
		}
	}
}

// List is a list of values held in one cell (a Contact's Tags, the scopes of its opt-outs): one
// CSV record, quoted as CSV requires, with no line end. A CSV reader gives the list back; the cell
// itself is neutralised as any other when a Writer writes it. No values is "".
func List(values []string) string {
	if len(values) == 0 {
		return ""
	}
	var b strings.Builder
	w := csv.NewWriter(&b)
	// A strings.Builder takes every write, so neither Write nor Flush can fail here.
	if err := w.Write(values); err != nil {
		panic("csvfile: a record written to memory failed: " + err.Error())
	}
	w.Flush()
	return strings.TrimSuffix(b.String(), "\n")
}

// writePage writes the records of a page and flushes them.
func (w *Writer) writePage(page [][]string) error {
	for _, record := range page {
		if err := w.Write(record); err != nil {
			return err
		}
	}
	return w.Flush()
}
