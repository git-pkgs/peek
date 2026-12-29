package peek

import "bytes"

// bibtex recognizes a line-leading @type{key, after common Markdown
// prefixes. The comma fixes the key even when the line ends mid-entry.
func (s *scanner) bibtex(line Span) {
	start := line.Start
	for start < line.End && bibPrefix(s.data[start]) {
		start++
	}
	if start == line.End || s.data[start] != '@' {
		return
	}

	open := bytes.IndexByte(s.data[start:line.End], '{')
	if open < 0 {
		return
	}
	open += start
	name := s.trim(Span{start + 1, open})
	if !bibEntryType(s.data[name.Start:name.End]) {
		return
	}

	comma := bytes.IndexByte(s.data[open:line.End], ',')
	if comma < 0 {
		return
	}
	comma += open
	key := s.trim(Span{open + 1, comma})
	if key.Start == key.End || bytes.ContainsAny(s.data[key.Start:key.End], " \t\r\f{}()\"'#%=\\") {
		return
	}
	s.emit(BibTeXCandidate, "bibtex-header", Span{start, comma + 1}, key, "")
}

func bibPrefix(c byte) bool {
	switch c {
	case ' ', '\t', '>', '`', '*', '-', '+':
		return true
	}
	return false
}

func bibEntryType(name []byte) bool {
	for _, c := range name {
		letter := c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z'
		if !letter {
			return false
		}
	}
	// Directives don't introduce citations.
	return len(name) != 0 && !bytes.EqualFold(name, []byte("comment")) &&
		!bytes.EqualFold(name, []byte("string")) && !bytes.EqualFold(name, []byte("preamble"))
}
