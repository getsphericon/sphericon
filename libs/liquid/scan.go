package liquid

import "strings"

// End is where the Liquid tag or output that opens at open in text ends (the index after its
// closing `}}` or `%}`), or -1 when none opens there or it is never closed. It is a scan, not a
// pattern: a string literal of Liquid, in single or double quotes, has no escapes and may hold the
// closing delimiter, a `>` or a `{` inside a tag does not end it, and a tag may span lines. The
// frontend's splitter (libs/liquid/liquid.ts) is the same scan, and both agree on testdata/scan.json.
func End(text string, open int) int {
	closing := "}}"
	switch {
	case strings.HasPrefix(text[open:], "{%"):
		closing = "%}"
	case !strings.HasPrefix(text[open:], "{{"):
		return -1
	}
	var quote byte
	for at := open + 2; at < len(text); at++ {
		switch c := text[at]; {
		case quote != 0:
			if c == quote {
				quote = 0
			}
		case c == '"' || c == '\'':
			quote = c
		case strings.HasPrefix(text[at:], closing):
			return at + 2
		}
	}
	return -1
}

// Spans are the [start, end) byte offsets of the tags and outputs of text, in order. A tag that is
// never closed is text.
func Spans(text string) [][2]int {
	var out [][2]int
	for at := 0; at < len(text); {
		if text[at] == '{' {
			if end := End(text, at); end != -1 {
				out = append(out, [2]int{at, end})
				at = end
				continue
			}
		}
		at++
	}
	return out
}

// MergeTag formats the direct output of a variable in a template.
func MergeTag(name string) string { return "{{ " + name + " }}" }

// HasOutput reports whether text directly outputs name outside raw and comment blocks.
// It scans the source without evaluating conditions or counting filtered expressions.
func HasOutput(text, name string) bool {
	var closing string
	for _, span := range Spans(text) {
		tag := text[span[0]:span[1]]
		expression := strings.TrimSpace(strings.Trim(strings.TrimSpace(tag[2:len(tag)-2]), "-"))
		if strings.HasPrefix(tag, "{%") {
			// Like the renderer, match the block name independently of any arguments.
			fields := strings.Fields(expression)
			if len(fields) == 0 {
				continue
			}
			block := fields[0]
			switch {
			case closing != "" && block == closing:
				closing = ""
			case closing == "" && (block == "raw" || block == "comment"):
				closing = "end" + block
			}
			continue
		}
		if closing == "" && expression == name {
			return true
		}
	}
	return false
}
