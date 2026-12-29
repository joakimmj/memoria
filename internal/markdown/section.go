package markdown

import "slices"

func markers(name string) (open, close string) {
	return "<!-- " + name + " -->", "<!-- /" + name + " -->"
}

// SectionBounds returns the indexes of section name's marker lines outside
// frontmatter and fenced code.
func SectionBounds(lines []string, name string) (open, close int, ok bool) {
	openMarker, closeMarker := markers(name)
	open = -1
	var f fence
	for i := FrontmatterEnd(lines); i < len(lines); i++ {
		line := trimmed(lines[i])
		if f.step(line) {
			continue
		}
		switch {
		case open < 0 && line == openMarker:
			open = i
		case open >= 0 && line == closeMarker:
			return open, i, true
		}
	}
	return 0, 0, false
}

// Section returns a copy of the body of section name.
func Section(lines []string, name string) ([]string, bool) {
	open, close, ok := SectionBounds(lines, name)
	if !ok {
		return nil, false
	}
	return slices.Clone(lines[open+1 : close]), true
}

// RemoveSection returns lines without section name, markers included.
func RemoveSection(lines []string, name string) []string {
	open, close, ok := SectionBounds(lines, name)
	if !ok {
		return lines
	}
	return slices.Concat(lines[:open], lines[close+1:])
}

// SetSection returns lines with section name's body set to body. A missing
// section is inserted before index at, or at the end when at is out of range.
func SetSection(lines []string, name string, body []string, at int) []string {
	if open, close, ok := SectionBounds(lines, name); ok {
		return slices.Concat(lines[:open+1], body, lines[close:])
	}
	if at < 0 || at >= len(lines) {
		at = len(lines)
		if at > 0 && lines[at-1] == "" {
			at--
		}
	}
	openMarker, closeMarker := markers(name)
	return slices.Concat(lines[:at], []string{openMarker}, body, []string{closeMarker}, lines[at:])
}
