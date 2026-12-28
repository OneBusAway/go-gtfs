// Package csv is a wrapper around the stdlib csv library that provides a nice API for the GTFS static parser.
//
// Because, of course, everything can be solved with another layer of indirection.
package csv

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/OneBusAway/go-gtfs/constants"
	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

type File struct {
	name                   constants.StaticFile
	csvReader              *csv.Reader
	headerMap              map[string]int
	headerContent          []string
	duplicateColumns       map[string]struct{}
	usedDuplicateColumns   []string
	rowNumber              int
	padShortRows           bool
	shortRows              int
	firstShortRow          int
	missingRequiredColumns []string
	currentRow             *row
	ioErr                  error
	closer                 func() error
}

type row struct {
	cells       []string
	missingKeys []string
}

func New(name constants.StaticFile, reader io.ReadCloser) (*File, error) {
	csvReader := BOMAwareCSVReader(reader)
	firstRow, err := csvReader.Read()
	// We don't reuse the first/header record as we keep this around
	// for populating static warnings.
	csvReader.ReuseRecord = true
	if err == io.EOF {
		_ = reader.Close()
		return nil, fmt.Errorf("CSV file contains no rows")
	} else if err != nil {
		_ = reader.Close()
		return nil, err
	}
	m := map[string]int{}
	var duplicates map[string]struct{}
	for i, colHeader := range firstRow {
		key := strings.TrimSpace(colHeader)
		if _, exists := m[key]; exists && key != "" {
			if duplicates == nil {
				duplicates = make(map[string]struct{})
			}
			duplicates[key] = struct{}{}
			continue
		}
		m[key] = i
	}
	return &File{
		name:             name,
		headerMap:        m,
		headerContent:    firstRow,
		duplicateColumns: duplicates,
		csvReader:        csvReader,
		closer:           reader.Close,
	}, nil
}

func (f *File) Name() constants.StaticFile {
	return f.name
}

func (f *File) HeaderContent() []string {
	return f.headerContent
}

// UsedDuplicateColumns reports the duplicate headings requested so far, once per name.
func (f *File) UsedDuplicateColumns() []string {
	return f.usedDuplicateColumns
}

// PadShortRows makes NextRow read a row with fewer fields than the header as
// if its missing last fields were empty. By default such a row is an error.
func (f *File) PadShortRows() {
	f.padShortRows = true
}

// ShortRows returns how many rows were padded so far and the number of the
// first one.
func (f *File) ShortRows() (count, firstRowNumber int) {
	return f.shortRows, f.firstShortRow
}

func (f *File) columnIndex(name string) (int, bool) {
	if _, repeated := f.duplicateColumns[name]; repeated {
		f.usedDuplicateColumns = append(f.usedDuplicateColumns, name)
		delete(f.duplicateColumns, name)
	}
	index, found := f.headerMap[name]
	return index, found
}

type RequiredColumn struct {
	i int
	s string
	f *File
}

func (f *File) RequiredColumn(s string) RequiredColumn {
	i, b := f.columnIndex(s)
	if !b {
		f.missingRequiredColumns = append(f.missingRequiredColumns, s)
		i = -1
	}
	return RequiredColumn{i, s, f}
}

func (p *File) MissingRequiredColumns() []string {
	if len(p.missingRequiredColumns) == 0 {
		return nil
	}
	return p.missingRequiredColumns
}

func (c RequiredColumn) Read() string {
	r := c.f.currentRow
	if c.i >= len(r.cells) || r.cells[c.i] == "" {
		r.missingKeys = append(r.missingKeys, c.s)
		return ""
	}
	return c.f.currentRow.cells[c.i]
}

type OptionalColumn struct {
	i int
	f *File
}

func (f *File) OptionalColumn(s string) OptionalColumn {
	i, b := f.columnIndex(s)
	if !b {
		i = -1
	}
	return OptionalColumn{i: i, f: f}
}

// Exists reports whether the column is in the file's header.
func (c OptionalColumn) Exists() bool {
	return c.i >= 0
}

func (c OptionalColumn) Read() string {
	if c.i < 0 {
		return ""
	}
	// We copy the string pointer because the CSV library reuses the byte array across rows.
	s := c.f.currentRow.cells[c.i]
	return s
}

func (c OptionalColumn) ReadOr(s string) string {
	if c.i < 0 {
		return s
	}
	return c.f.currentRow.cells[c.i]
}

func (f *File) NextRow() bool {
	cells, err := f.csvReader.Read()
	if err == io.EOF {
		f.currentRow = nil
		return false
	}
	// With this error, the CSV library also returns the row.
	if f.padShortRows && errors.Is(err, csv.ErrFieldCount) && len(cells) < len(f.headerContent) && !allBlank(cells) {
		for len(cells) < len(f.headerContent) {
			cells = append(cells, "")
		}
		if f.shortRows == 0 {
			f.firstShortRow = f.rowNumber + 1
		}
		f.shortRows++
		err = nil
	}
	if err != nil {
		f.currentRow = nil
		f.ioErr = err
		return false
	}
	if f.currentRow == nil {
		f.currentRow = &row{}
	}
	f.rowNumber += 1
	f.currentRow.cells = cells
	f.currentRow.missingKeys = nil
	return true
}

func allBlank(cells []string) bool {
	for _, cell := range cells {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func (f *File) RowContent() []string {
	if f.rowNumber == 0 {
		return f.HeaderContent()
	}
	if f.currentRow == nil {
		return []string{}
	}
	return f.currentRow.cells
}

func (f *File) RowNumber() int {
	return f.rowNumber
}

func (f *File) MissingRowKeys() []string {
	return f.currentRow.missingKeys
}

func (f *File) Close() error {
	closeErr := f.closer()
	if f.ioErr != nil {
		return f.ioErr
	}
	return closeErr
}

// From: https://stackoverflow.com/a/76023436
//
// BOMAwareCSVReader will detect a UTF BOM (Byte Order Mark) at the
// start of the data and transform to UTF8 accordingly.
// If there is no BOM, it will read the data without any transformation.
func BOMAwareCSVReader(reader io.Reader) *csv.Reader {
	var transformer = unicode.BOMOverride(encoding.Nop.NewDecoder())
	return csv.NewReader(transform.NewReader(reader, transformer))
}
