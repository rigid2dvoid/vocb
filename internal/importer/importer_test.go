package importer

import (
	"errors"
	"strings"
	"testing"
)

func parseErrors(t *testing.T, errs []error) []*ParseError {
	t.Helper()
	out := make([]*ParseError, 0, len(errs))
	for _, err := range errs {
		var parseErr *ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("error %v is not a ParseError", err)
		}
		out = append(out, parseErr)
	}
	return out
}

func TestParseValidDocument(t *testing.T) {
	input := "\ufeff[vocab]\r\n" +
		"serendipity = kebetulan\r\n" +
		"run = berlari\r\n" +
		"a=b = arti dengan = di English\r\n" +
		"\r\n" +
		"[idiom]\r\n" +
		"break the ice = mencairkan suasana\r\n" +
		"break the ice = membuka pembicaraan\r\n" +
		"\r\n" +
		"[VOCAB]\r\n" +
		"Run = lari\r\n"

	doc, errs := Parse(strings.NewReader(input))
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(doc.Vocab) != 4 {
		t.Fatalf("vocab count = %d, want 4: %#v", len(doc.Vocab), doc.Vocab)
	}
	if len(doc.Idioms) != 2 {
		t.Fatalf("idiom count = %d, want 2: %#v", len(doc.Idioms), doc.Idioms)
	}
	if doc.Vocab[0].English != "serendipity" || doc.Vocab[0].Meaning != "kebetulan" {
		t.Fatalf("first vocab = %#v", doc.Vocab[0])
	}
	if doc.Vocab[2].English != "a=b" || doc.Vocab[2].Meaning != "arti dengan = di English" {
		t.Fatalf("equals handling = %#v", doc.Vocab[2])
	}
	// Case and repetition are preserved; the importer does not deduplicate.
	if doc.Vocab[3].English != "Run" || doc.Idioms[0].English != doc.Idioms[1].English {
		t.Fatalf("case/repetition not preserved: %#v %#v", doc.Vocab[3], doc.Idioms)
	}
}

func TestParseBracketedEntryIsNotAHeader(t *testing.T) {
	input := "[vocab]\n[foo] = [bar]\n"
	doc, errs := Parse(strings.NewReader(input))
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(doc.Vocab) != 1 || doc.Vocab[0].English != "[foo]" || doc.Vocab[0].Meaning != "[bar]" {
		t.Fatalf("doc = %#v", doc.Vocab)
	}
}

func TestParseRejectsInvalidDocument(t *testing.T) {
	input := `entry before section = arti

[vocab]
valid = valid
no separator here
= missing english
missing meaning =
[needs-review]
ignored = ignored

[idiom]
ok = ok
`
	doc, errs := Parse(strings.NewReader(input))
	parsed := parseErrors(t, errs)
	if len(parsed) < 4 {
		t.Fatalf("errors = %d, want at least 4: %v", len(parsed), errs)
	}

	wants := []struct {
		line int
		msg  string
	}{
		{1, "before a section header"},
		{5, "expected"},
		{6, "expected"},
		{7, "expected"},
		{8, `unknown section "[needs-review]"`},
		{9, "before a section header"},
	}
	for _, want := range wants {
		found := false
		for _, parseErr := range parsed {
			if parseErr.Line == want.line && strings.Contains(parseErr.Message, want.msg) {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("missing error at line %d containing %q; got %v", want.line, want.msg, errs)
		}
	}
	// Valid entries after an unknown section are not silently accepted.
	for _, entry := range doc.Idioms {
		if entry.English == "ignored" {
			t.Fatalf("[needs-review] entry was accepted: %#v", entry)
		}
	}
	// The valid idiom after the next proper section is still parsed for error
	// reporting; nothing is imported while errors exist.
	if len(doc.Idioms) != 1 || doc.Idioms[0].English != "ok" {
		t.Fatalf("idioms = %#v, want only ok", doc.Idioms)
	}
}

func TestParseRequiresSpacesAroundSeparator(t *testing.T) {
	doc, errs := Parse(strings.NewReader("[vocab]\nrun=lari\n"))
	if len(errs) != 1 {
		t.Fatalf("errors = %v, want one", errs)
	}
	if len(doc.Vocab) != 0 {
		t.Fatalf("vocab = %#v, want empty", doc.Vocab)
	}
	if !strings.Contains(errs[0].Error(), `"english = meaning"`) {
		t.Fatalf("error = %v", errs[0])
	}
}

func TestParseEmptyDocument(t *testing.T) {
	doc, errs := Parse(strings.NewReader("\n[vocab]\n\n[idiom]\n"))
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if len(doc.Vocab) != 0 || len(doc.Idioms) != 0 {
		t.Fatalf("doc = %#v, want empty", doc)
	}
}
