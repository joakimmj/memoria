package markdown

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func TestReadFlowList(t *testing.T) {
	tests := []struct {
		text    string
		want    []string
		wantErr bool
	}{
		{text: "[]", want: []string{}},
		{text: "[ ]", want: []string{}},
		{text: "[java]", want: []string{"java"}},
		{text: "[java, proj_web]", want: []string{"java", "proj_web"}},
		{text: "[ java ,proj_web ]", want: []string{"java", "proj_web"}},
		{text: "[Alice Smith, Pål]", want: []string{"Alice Smith", "Pål"}},
		{text: `["Smith, Alice", bob]`, want: []string{"Smith, Alice", "bob"}},
		{text: `['Smith, Alice' , "a]b"]`, want: []string{"Smith, Alice", "a]b"}},
		{text: `["", a]`, want: []string{"", "a"}},
		{text: "[a, ]", want: []string{"a"}},
		{text: "[a] # why", want: []string{"a"}},
		{text: "[a", wantErr: true},
		{text: "[", wantErr: true},
		{text: "[a,", wantErr: true},
		{text: "[a,,b]", wantErr: true},
		{text: "[,a]", wantErr: true},
		{text: `["a]`, wantErr: true},
		{text: `["a" b]`, wantErr: true},
		{text: "[[a]]", wantErr: true},
		{text: "[a] b", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.text, func(t *testing.T) {
			got, err := readFlowList(tt.text)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, want error %v", err, tt.wantErr)
			}
			if err == nil && !reflect.DeepEqual(got, tt.want) {
				t.Errorf("readFlowList = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseFrontmatter(t *testing.T) {
	type fields map[string]Value
	tests := []struct {
		name, content string
		want          fields
		wantErr       string
	}{
		{name: "none", content: "# A\n", want: fields{}},
		{name: "never closed", content: "---\na: b\n", want: fields{}},
		{name: "empty", content: "---\n---\n", want: fields{}},
		{name: "strings", content: "---\na: b c\nd:\ne: \"f: g\"\nh: 'it''s'\n---\n", want: fields{"a": Text("b c"), "d": Text(""), "e": Text("f: g"), "h": Text("it's")}},
		{name: "escapes", content: "---\na: \"x\\n\\\"y\\\" \\\\\"\n---\n", want: fields{"a": Text("x\n\"y\" \\")}},
		{name: "colon in a value", content: "---\na: http://x.y\n---\n", want: fields{"a": Text("http://x.y")}},
		{name: "block list", content: "---\na:\n  - b\n  - \"c, d\"\ne: f\n---\n", want: fields{"a": List("b", "c, d"), "e": Text("f")}},
		{name: "block list, not indented", content: "---\na:\n- b\n- c\n---\n", want: fields{"a": List("b", "c")}},
		{name: "comments and blank lines", content: "---\n# x: y\n\na: b # why\nc: C#\nd:\n  # in a list\n  - e\n---\n", want: fields{"a": Text("b"), "c": Text("C#"), "d": List("e")}},
		{name: "written twice, last wins", content: "---\na: b\na: c\n---\n", want: fields{"a": Text("c")}},
		{name: "CRLF", content: "---\r\na: b\r\nc:\r\n  - d\r\n---\r\n", want: fields{"a": Text("b"), "c": List("d")}},
		{name: "nested mapping hides its field alone", content: "---\na:\n  b: c\n  d:\n    - e\nf: g\n---\n", want: fields{"a": Text(""), "f": Text("g")}},
		{name: "block scalar hides its field alone", content: "---\na: |\n  text\n  - text\nf: g\n---\n", want: fields{"a": Text("|"), "f": Text("g")}},
		{name: "unclosed quote", content: "---\na: \"b\n---\n", wantErr: "line 2: a: unclosed quote"},
		{name: "text after a quote", content: "---\na: \"b\" c\n---\n", wantErr: "line 2: a:"},
		{name: "list item under a value", content: "---\na: b\n- c\n---\n", wantErr: "line 3: a: list item"},
		{name: "list item first", content: "---\n- c\n---\n", wantErr: "line 2: not a field"},
		{name: "not a field", content: "---\na: b\nhello\n---\n", wantErr: "line 3: not a field"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fm, err := ParseFrontmatter(Lines(tt.content))
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to hold %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got := fields{}
			for _, f := range fm.Fields {
				got[f.Name], _ = fm.Get(f.Name)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("fields = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestParseFrontmatterFlowList(t *testing.T) {
	fm, err := ParseFrontmatter(Lines("---\ntags: [java, \"a, b\"]\nnone: []\n---\n"))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string][]string{"tags": {"java", "a, b"}, "none": {}} {
		if v, ok := fm.Get(name); !ok || !v.IsList || !slices.Equal(v.Strings(), want) {
			t.Errorf("%s = %+v, %v; want the list %q", name, v, ok, want)
		}
	}
	if _, err := ParseFrontmatter(Lines("---\na: b\ntags: [java\n---\n")); err == nil || !strings.Contains(err.Error(), "line 3: tags:") {
		t.Errorf("err = %v, want it to name line 3 and tags", err)
	}
}

func TestValueStrings(t *testing.T) {
	for _, tt := range []struct {
		v    Value
		want []string
	}{
		{Text(""), nil},
		{Text("a"), []string{"a"}},
		{List(), nil},
		{List("a", "b"), []string{"a", "b"}},
	} {
		if got := tt.v.Strings(); !slices.Equal(got, tt.want) {
			t.Errorf("%+v.Strings() = %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestNeedsQuotes(t *testing.T) {
	plain := []string{"java", "Alice Smith", "2026-08-01", "a-b", "what?", "a|b", `a\b`, "Østers", "50%"}
	quoted := []string{
		"", " a", "a ", "a, b", "[a", "a]", "{a", "a}", "a: b", "12:30", "C#", "#a", `say "hi"`, "it's",
		"a\nb", "a\rb", "a\tb", "-a", "?a", "!a", "&a", "*a", "|a", ">a", "%a", "@a", "`a",
	}
	for _, s := range plain {
		if needsQuotes(s) {
			t.Errorf("needsQuotes(%q) = true, want false", s)
		}
	}
	for _, s := range quoted {
		if !needsQuotes(s) {
			t.Errorf("needsQuotes(%q) = false, want true", s)
		}
	}
}

func TestFormatValueRoundTrip(t *testing.T) {
	for _, v := range []Value{
		Text("java"), Text("a: b"), Text(`say "hi" \ 'yo'`), Text("a\nb\tc\rd"), Text(" x "), Text("# x"),
		List(), List("java", "Smith, Alice", "", "]"),
	} {
		fm, err := ParseFrontmatter([]string{"---", "k: " + FormatValue(v), "---"})
		if err != nil {
			t.Errorf("%s: %v", FormatValue(v), err)
			continue
		}
		if got, _ := fm.Get("k"); got.IsList != v.IsList || got.Text != v.Text || !slices.Equal(got.Items, v.Items) {
			t.Errorf("%s reads back as %+v, want %+v", FormatValue(v), got, v)
		}
	}
}

func TestSetField(t *testing.T) {
	tests := []struct {
		name, content string
		field         string
		value         Value
		want          string
		wantErr       string
	}{
		{name: "replace", content: "---\na: b\nc: d\n---\n# T\n", field: "a", value: Text("x"), want: "---\na: x\nc: d\n---\n# T\n"},
		{name: "bare key", content: "---\na: b\n---\n", field: "a", value: Text(""), want: "---\na:\n---\n"},
		{name: "new field goes last", content: "---\na: b\n---\n# T\n", field: "c", value: List("d", "e, f"), want: "---\na: b\nc: [d, \"e, f\"]\n---\n# T\n"},
		{name: "no frontmatter", content: "# T\n", field: "a", value: Text("b"), want: "---\na: b\n---\n# T\n"},
		{name: "block list becomes flow", content: "---\na:\n  - b\n  - c\nd: e\n---\n", field: "a", value: List("b", "x"), want: "---\na: [b, x]\nd: e\n---\n"},
		{name: "comments in the list kept", content: "---\na:\n  # why\n  - b\n---\n", field: "a", value: List("x"), want: "---\na: [x]\n  # why\n---\n"},
		{name: "other lines untouched", content: "---\n# c\na:   b\nz: |\n  text\n---\n", field: "a", value: Text("x"), want: "---\n# c\na: x\nz: |\n  text\n---\n"},
		{name: "written twice", content: "---\na: b\na: c\n---\n", field: "a", value: Text("x"), wantErr: "more than once"},
		{name: "nested mapping", content: "---\na:\n  b: c\n---\n", field: "a", value: Text("x"), wantErr: "a: holds more"},
		{name: "unreadable", content: "---\na: \"b\n---\n", field: "c", value: Text("x"), wantErr: "line 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines := Lines(tt.content)
			before := slices.Clone(lines)
			got, err := SetField(lines, tt.field, tt.value)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want it to hold %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if Join(got) != tt.want {
				t.Errorf("SetField =\n%s\nwant\n%s", Join(got), tt.want)
			}
			if !slices.Equal(lines, before) {
				t.Errorf("lines modified: %q", lines)
			}
		})
	}
}
