// Package importer parses the plain-text document produced by the capsules
// prompt into entries that vocb can import.
package importer

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"github.com/rigid2dvoid/vocb/internal/notebook"
)

// ParseError points at a malformed line in an import document.
type ParseError struct {
	Line    int
	Message string
}

func (e *ParseError) Error() string {
	return fmt.Sprintf("line %d: %s", e.Line, e.Message)
}

// Document is a parsed import file. Entries stay in their source order within
// each section.
type Document struct {
	Vocab  []notebook.EntryInput
	Idioms []notebook.EntryInput
}

// Parse reads an import document. The only allowed sections are [vocab] and
// [idiom]; each entry uses "english = meaning". Blank lines are ignored. Any
// other content is reported as an error, and all errors found are returned so
// the caller can abort the import without writing partial data.
func Parse(r io.Reader) (Document, []error) {
	var (
		doc     Document
		errs    []error
		section string
	)

	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	lineNo := 0
	for scanner.Scan() {
		lineNo++
		line := scanner.Text()
		if lineNo == 1 {
			line = strings.TrimPrefix(line, "\ufeff")
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// Entry lines contain the separator, so check them before headers to
		// avoid mistaking an entry such as "[a] = [b]" for a section header.
		if strings.Contains(line, " = ") {
			if section == "" {
				errs = append(errs, &ParseError{
					Line:    lineNo,
					Message: `entry appears before a section header ([vocab] or [idiom])`,
				})
				continue
			}
			entry, err := parseEntry(line)
			if err != nil {
				errs = append(errs, &ParseError{Line: lineNo, Message: err.Error()})
				continue
			}
			if section == "vocab" {
				doc.Vocab = append(doc.Vocab, entry)
			} else {
				doc.Idioms = append(doc.Idioms, entry)
			}
			continue
		}

		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			switch strings.ToLower(line) {
			case "[vocab]":
				section = "vocab"
			case "[idiom]":
				section = "idiom"
			default:
				section = ""
				errs = append(errs, &ParseError{
					Line:    lineNo,
					Message: fmt.Sprintf("unknown section %q (only [vocab] and [idiom] are allowed)", line),
				})
			}
			continue
		}

		errs = append(errs, &ParseError{
			Line:    lineNo,
			Message: `expected "[vocab]", "[idiom]", or an entry in the form "english = meaning"`,
		})
	}
	if err := scanner.Err(); err != nil {
		errs = append(errs, fmt.Errorf("read import document: %w", err))
	}
	return doc, errs
}

func parseEntry(line string) (notebook.EntryInput, error) {
	sep := strings.Index(line, " = ")
	if sep < 0 {
		return notebook.EntryInput{}, fmt.Errorf(`use "english = meaning" with spaces around =`)
	}
	english := strings.TrimSpace(line[:sep])
	meaning := strings.TrimSpace(line[sep+3:])
	if english == "" {
		return notebook.EntryInput{}, fmt.Errorf("English side is empty")
	}
	if meaning == "" {
		return notebook.EntryInput{}, fmt.Errorf("meaning side is empty")
	}
	return notebook.EntryInput{English: english, Meaning: meaning}, nil
}
