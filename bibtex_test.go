package peek_test

import (
	"bytes"
	"testing"

	"github.com/git-pkgs/peek"
)

const miscHeader = "@misc{k,"

func TestBibTeXHeaderCuts(t *testing.T) {
	for _, tc := range []struct{ before, header, key, after string }{
		{"", "@article{Doe:2026,", "Doe:2026", ""},
		{"\xef\xbb\xbf", "@software{Müller,", "Müller", "\r\n"},
		{"See:\n```bibtex\n", miscHeader, "k", " title = {Example}}\n```\n"},
		{"> > ", "@Book { ref-1 ,", "ref-1", "\n> title={Test}\n> }"},
		{"    ", miscHeader, "k", "\n"},
		{"- `", miscHeader, "k", "}`"},
	} {
		data := []byte(tc.before + tc.header + tc.after)
		start := len(tc.before)
		end := start + len(tc.header)
		key := bytes.Index(data[start:end], []byte(tc.key)) + start
		want := peek.Claim{
			Kind:     peek.BibTeXCandidate,
			Rule:     "bibtex-header",
			Evidence: peek.Span{Start: start, End: end},
			Value:    peek.Span{Start: key, End: key + len(tc.key)},
		}
		assertEveryCut(t, data)
		for cut := range len(data) + 1 {
			for _, complete := range []bool{false, true} {
				checkBibTeXCut(t, data[:cut], complete, want)
			}
		}
	}
}

func checkBibTeXCut(t *testing.T, data []byte, complete bool, want peek.Claim) {
	t.Helper()
	r := peek.Inspect(peek.Input{Bytes: data, Complete: complete})
	found := false
	for _, c := range r.Claims {
		if c.Kind != peek.BibTeXCandidate {
			continue
		}
		if found || c != want {
			t.Fatalf("%q (complete=%t): unexpected candidate %+v, want %+v", data, complete, c, want)
		}
		found = true
	}
	if found != (len(data) >= want.Evidence.End) {
		t.Fatalf("%q (complete=%t): candidate present=%t", data, complete, found)
	}
}

func TestNotBibTeXHeaders(t *testing.T) {
	for _, line := range []string{
		"@dataclass(frozen=True)", "@variable(model, x >= 0)", "x@book{k,",
		"@misc{,", "@{key,", "@misc{no key,", "@string{a,",
		"@Comment{not,a citation}", "@PREAMBLE{foo,", "@misc{title=value,",
		"@misc{key}", "@article{key\n,", "@article{key\x00,",
	} {
		assertEveryCut(t, []byte(line))
		for cut := range len(line) + 1 {
			if r := peek.Inspect(peek.Input{Bytes: []byte(line[:cut]), Complete: true}); len(r.Claims) != 0 {
				t.Fatalf("unexpected claim for %q: %+v", line[:cut], r)
			}
		}
	}
}

func TestBibTeXLimits(t *testing.T) {
	data := bytes.Repeat([]byte(miscHeader+"\n"), peek.MaxClaims+1)
	r := peek.Inspect(peek.Input{Bytes: data, Complete: true})
	if !r.ClaimsLimited || len(r.Claims) != peek.MaxClaims {
		t.Fatalf("got %d claims, limited=%t", len(r.Claims), r.ClaimsLimited)
	}
	seen := make(map[int]bool)
	for _, c := range r.Claims {
		if c.Kind != peek.BibTeXCandidate || seen[c.Evidence.Start] || c.Evidence.Start%(len(miscHeader)+1) != 0 {
			t.Fatalf("unexpected or repeated offset: %+v", c)
		}
		seen[c.Evidence.Start] = true
	}

	// Move the comma across the inspection boundary, one byte at a time.
	for i := range 2 {
		data := bytes.Repeat([]byte(" "), peek.MaxBytes-len(miscHeader)+i)
		r := peek.Inspect(peek.Input{Bytes: append(data, miscHeader+"}"...), Complete: true})
		if !r.InputComplete || !r.BytesLimited || len(r.Claims) != 1-i {
			t.Fatalf("offset %d: %+v", i, r)
		}
	}
}
