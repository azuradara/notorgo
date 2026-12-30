package imports

import (
	"bytes"
	"encoding/csv"
	"errors"
	"io"
	"iter"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/danielgtaylor/huma/v2"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

var (
	errFormat = huma.Error422UnprocessableEntity("the file is not a CSV file")
	errEmpty  = huma.Error422UnprocessableEntity("the file has no rows")
)

type file struct {
	comma   rune
	content []byte
	header  []string
}

type line struct {
	number int
	cells  []string
}

func parse(raw []byte) (file, error) {
	content, err := decode(raw)
	if err != nil || bytes.IndexByte(content, 0) >= 0 {
		return file{}, errFormat
	}

	var f file
	for _, comma := range ",;\t|" {
		header, err := newReader(content, comma).Read()
		if err == nil && len(header) > len(f.header) {
			f = file{comma: comma, content: content, header: trim(header)}
		}
	}

	if f.header == nil {
		return file{}, errFormat
	}

	return f, nil
}

func decode(raw []byte) ([]byte, error) {
	var fallback transform.Transformer = transform.Nop
	if !utf8.Valid(raw) {
		fallback = charmap.Windows1252.NewDecoder()
	}

	content, _, err := transform.Bytes(unicode.BOMOverride(fallback), raw)
	return content, err
}

func newReader(content []byte, comma rune) *csv.Reader {
	r := csv.NewReader(bytes.NewReader(content))
	r.Comma = comma
	r.FieldsPerRecord = -1
	return r
}

func trim(cells []string) []string {
	for i, c := range cells {
		cells[i] = strings.TrimSpace(c)
	}

	return cells
}

func (f file) lines() iter.Seq2[line, error] {
	return func(yield func(line, error) bool) {
		r := newReader(f.content, f.comma)
		number := 0
		for isHeader := true; ; isHeader = false {
			number += 1 + emptyLines(f.content[r.InputOffset():])
			cells, err := r.Read()
			if errors.Is(err, io.EOF) {
				return
			}

			if err != nil {
				yield(line{}, readError(err))
				return
			}

			cells = trim(cells)
			if isHeader || isBlank(cells) {
				continue
			}

			if missing := len(f.header) - len(cells); missing > 0 {
				cells = append(cells, make([]string, missing)...)
			}

			if !yield(line{number: number, cells: cells}, nil) {
				return
			}
		}
	}
}

func emptyLines(content []byte) int {
	for count := 0; ; count++ {
		line, rest, found := bytes.Cut(content, []byte("\n"))
		if !found || len(bytes.TrimSuffix(line, []byte("\r"))) > 0 {
			return count
		}

		content = rest
	}
}

func readError(err error) error {
	if broken, ok := errors.AsType[*csv.ParseError](err); ok {
		return huma.Error422UnprocessableEntity("line " + strconv.Itoa(broken.Line) + " cannot be read: " + broken.Err.Error())
	}

	return err
}

func isBlank(cells []string) bool { return strings.Join(cells, "") == "" }

func (f file) inspect() ([]Column, int, error) {
	columns := newColumns(f.header)
	total := 0
	for l, err := range f.lines() {
		if err != nil {
			return nil, 0, err
		}

		total++
		for i := range columns {
			columns[i].observe(l.cells[i])
		}
	}

	if total == 0 {
		return nil, 0, errEmpty
	}

	for i := range columns {
		if columns[i].Detected == "" {
			columns[i].Detected = typeText
		}

		columns[i].Type = columns[i].Detected
	}

	return columns, total, nil
}
