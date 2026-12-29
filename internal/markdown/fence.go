package markdown

import "strings"

// FencedCode marks the lines of fenced code blocks, fences included. A fence
// closes at a run of its character at least as long, or at the end of file.
func FencedCode(lines []string) []bool {
	in := make([]bool, len(lines))
	var f fence
	for i, line := range lines {
		in[i] = f.step(trimmed(line))
	}
	return in
}

type fence struct {
	open string
}

// step reports whether the next trimmed line is part of a fenced code block.
func (f *fence) step(line string) bool {
	run := fenceRun(line)
	if f.open == "" {
		f.open = run
		return run != ""
	}
	if strings.HasPrefix(run, f.open) && run == line {
		f.open = ""
	}
	return true
}

func fenceRun(line string) string {
	if len(line) < 3 || line[0] != '`' && line[0] != '~' {
		return ""
	}
	for _, c := range "`~" {
		run := line[:len(line)-len(strings.TrimLeft(line, string(c)))]
		// With another backtick after the run, it is a code span.
		if c == '`' && strings.Contains(line[len(run):], "`") {
			continue
		}
		if len(run) >= 3 {
			return run
		}
	}
	return ""
}
