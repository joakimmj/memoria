package markdown

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

const frontmatterDelimiter = "---"

// Frontmatter is the fields of a document's frontmatter, in file order.
type Frontmatter struct {
	Fields []Field
}

// Field is one frontmatter field.
type Field struct {
	Name  string
	Value Value

	first, last int // rows it spans, as indexes into the document
	block       bool
	indent      int  // of a block list's items
	opaque      bool // followed by lines that are not modelled
}

// Value is a string, or a list of strings.
type Value struct {
	IsList bool
	Text   string
	Items  []string
}

// Text returns a string value.
func Text(s string) Value { return Value{Text: s} }

// List returns a list value.
func List(items ...string) Value { return Value{IsList: true, Items: items} }

// Strings returns v as a list: an empty string is none, any other is one item.
func (v Value) Strings() []string {
	switch {
	case v.IsList:
		return v.Items
	case v.Text == "":
		return nil
	}
	return []string{v.Text}
}

// Get returns the value of the field named name.
func (f Frontmatter) Get(name string) (Value, bool) {
	for _, field := range slices.Backward(f.Fields) {
		if field.Name == name {
			return field.Value, true
		}
	}
	return Value{}, false
}

// FrontmatterEnd returns the index after the closing "---", or 0 if none.
func FrontmatterEnd(lines []string) int {
	if len(lines) == 0 || trimmed(lines[0]) != frontmatterDelimiter {
		return 0
	}
	for i := 1; i < len(lines); i++ {
		if trimmed(lines[i]) == frontmatterDelimiter {
			return i + 1
		}
	}
	return 0
}

var (
	fieldLine = regexp.MustCompile(`^([^\s:#-][^:]*):(?:\s+(.*))?$`)
	itemLine  = regexp.MustCompile(`^(\s*)-(?:\s+(.*))?$`)
)

// ParseFrontmatter reads a document's frontmatter; without one it has no
// fields.
func ParseFrontmatter(lines []string) (Frontmatter, error) {
	var fm Frontmatter
	for i := 1; i < FrontmatterEnd(lines)-1; i++ {
		line := strings.TrimRight(lines[i], " \t\r")
		if line == "" || isComment(line) {
			continue
		}
		if err := fm.readLine(i, line); err != nil {
			return Frontmatter{}, fmt.Errorf("frontmatter: line %d: %w", i+1, err)
		}
	}
	return fm, nil
}

func (f *Frontmatter) readLine(row int, line string) error {
	if m := fieldLine.FindStringSubmatch(line); m != nil {
		v, err := readValue(m[2])
		if err != nil {
			return fmt.Errorf("%s: %w", m[1], err)
		}
		f.Fields = append(f.Fields, Field{Name: strings.TrimSpace(m[1]), Value: v, first: row, last: row})
		return nil
	}
	if len(f.Fields) == 0 {
		return errors.New("not a field")
	}
	field := &f.Fields[len(f.Fields)-1]
	if m := itemLine.FindStringSubmatch(line); m != nil {
		if err := field.addItem(row, len(m[1]), m[2]); err != nil {
			return fmt.Errorf("%s: %w", field.Name, err)
		}
		return nil
	}
	if !isIndented(line) {
		return errors.New("not a field")
	}
	field.opaque = true
	return nil
}

// addItem reads one "- item" line. An indented one that does not fit, such as
// a nested list, makes the field opaque instead of failing the document.
func (f *Field) addItem(row, indent int, text string) error {
	isFirst := !f.block && !f.Value.IsList && f.Value.Text == ""
	fits := isFirst || (f.block && indent == f.indent)
	if f.opaque || !fits || itemLine.MatchString(text) {
		if indent == 0 && !fits {
			return errors.New("list item under a value")
		}
		f.opaque = true
		return nil
	}
	item, err := readString(text)
	if err != nil {
		return err
	}
	f.block, f.indent, f.last = true, indent, row
	f.Value = List(append(f.Value.Items, item)...)
	return nil
}

func readValue(text string) (Value, error) {
	if strings.HasPrefix(text, "[") {
		items, err := readFlowList(text)
		return List(items...), err
	}
	s, err := readString(text)
	return Text(s), err
}

// TODO(human): read a flow list on one line: `[java, "Smith, Alice"]`.
//
// text starts with "[". Return the items in order; `[]` is an empty list, not
// nil, so it stays a list of none.
//
//   - An item is plain up to the next "," or "]", trimmed, or quoted: call
//     readQuoted when it starts with `"` or `'`.
//   - Only blanks or a comment may follow the closing "]": see onlyComment.
//   - These are errors: no closing "]", an empty item (`[a,,b]`, `[,a]`), text
//     after a quoted item (`["a" b]`), a nested list (`[[a]]`). A comma before
//     the "]" (`[a, ]`) is fine.
//
// Hint: keep one index i into text and loop: skip blanks, look at text[i],
// read one item, then expect "," or "]". strings.IndexAny finds the next of
// several characters.
func readFlowList(text string) ([]string, error) {
	return nil, errors.New("flow lists are not read yet")
}

func readString(text string) (string, error) {
	if text == "" || !isQuote(text[0]) {
		return strings.TrimSpace(withoutComment(text)), nil
	}
	s, end, err := readQuoted(text, 0)
	if err != nil {
		return "", err
	}
	if !onlyComment(text[end:]) {
		return "", errors.New("text after a quoted value")
	}
	return s, nil
}

// readQuoted reads the quoted string opening at text[start]; end is the index
// after its closing quote.
func readQuoted(text string, start int) (s string, end int, err error) {
	quote := text[start]
	var out strings.Builder
	for i := start + 1; i < len(text); i++ {
		c := text[i]
		next := i + 1
		switch {
		case c == '\\' && quote == '"' && next < len(text):
			out.WriteString(unescape(text[next]))
			i++
		case c == quote && quote == '\'' && next < len(text) && text[next] == quote:
			out.WriteByte(quote)
			i++
		case c == quote:
			return out.String(), next, nil
		default:
			out.WriteByte(c)
		}
	}
	return "", 0, errors.New("unclosed quote")
}

func unescape(c byte) string {
	switch c {
	case 'n':
		return "\n"
	case 'r':
		return "\r"
	case 't':
		return "\t"
	}
	return string([]byte{c})
}

// FormatValue writes v so that ParseFrontmatter reads it back: a list in flow
// style, a string plain when it can be.
func FormatValue(v Value) string {
	if !v.IsList {
		return formatString(v.Text)
	}
	items := make([]string, len(v.Items))
	for i, item := range v.Items {
		items[i] = formatString(item)
	}
	return "[" + strings.Join(items, ", ") + "]"
}

var escaper = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`)

func formatString(s string) string {
	if needsQuotes(s) {
		return `"` + escaper.Replace(s) + `"`
	}
	return s
}

// TODO(human): report whether s must be quoted to read back as itself, here
// and in any YAML reader.
//
// True for: the empty string; blanks at either end; any of [ ] { } , : # " '
// or a line break or tab anywhere; a first character YAML gives a meaning:
// - ? ! & * | > % @ `
//
// Hint: strings.ContainsAny and strings.TrimSpace cover it without a loop. A
// Go raw string (`…`) cannot hold a backtick, so that set needs "…".
func needsQuotes(s string) bool {
	return true
}

// SetField returns lines with the field named name set to v, on one line. A
// new field goes last, in a new frontmatter when there is none.
func SetField(lines []string, name string, v Value) ([]string, error) {
	fm, err := ParseFrontmatter(lines)
	if err != nil {
		return nil, err
	}
	line := FieldLine(name, v)
	end := FrontmatterEnd(lines)
	if end == 0 {
		return slices.Concat([]string{frontmatterDelimiter, line, frontmatterDelimiter}, lines), nil
	}
	i := slices.IndexFunc(fm.Fields, func(f Field) bool { return f.Name == name })
	if i < 0 {
		return slices.Concat(lines[:end-1], []string{line}, lines[end-1:]), nil
	}
	field := fm.Fields[i]
	if slices.ContainsFunc(fm.Fields[i+1:], func(f Field) bool { return f.Name == name }) {
		return nil, fmt.Errorf("frontmatter: %s: written more than once", name)
	}
	if field.opaque {
		return nil, fmt.Errorf("frontmatter: %s: holds more than a value or a list", name)
	}
	written := []string{line}
	for _, l := range lines[field.first : field.last+1] {
		if isComment(l) {
			written = append(written, l)
		}
	}
	return slices.Concat(lines[:field.first], written, lines[field.last+1:]), nil
}

// FieldLine returns the line of one field; an empty string is the bare key.
func FieldLine(name string, v Value) string {
	if !v.IsList && v.Text == "" {
		return name + ":"
	}
	return name + ": " + FormatValue(v)
}

func isComment(line string) bool {
	return strings.HasPrefix(trimmed(line), "#")
}

// A "#" inside a word is text: "C#" holds no comment.
func withoutComment(text string) string {
	for i := range len(text) {
		if text[i] == '#' && (i == 0 || text[i-1] == ' ' || text[i-1] == '\t') {
			return text[:i]
		}
	}
	return text
}

func onlyComment(text string) bool {
	return trimmed(withoutComment(text)) == ""
}

func isQuote(c byte) bool {
	return c == '"' || c == '\''
}

func isIndented(line string) bool {
	return line[0] == ' ' || line[0] == '\t'
}
