// Package tui implements the Bubble Tea interface for vocb.
package tui

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rigid2dvoid/vocb/internal/keymap"
	"github.com/rigid2dvoid/vocb/internal/notebook"
)

const (
	defaultWidth  = 100
	defaultHeight = 30
	maxPageWidth  = 92
	minWidth      = 76
	minHeight     = 24
)

// Mode is the capture domain currently shown in the header.
type Mode int

const (
	ModeVocab Mode = iota
	ModeIdiom
)

type uiContext int

const (
	ctxNormal uiContext = iota
	ctxCapture
	ctxSearch
	ctxDuplicate
	ctxEditVocab
	ctxEditIdiom
	ctxDeleteIdiom
	ctxHelp
)

type noticeKind int

const (
	noticeInfo noticeKind = iota
	noticeSuccess
	noticeError
)

type notice struct {
	kind noticeKind
	text string
}

// Model is the root Bubble Tea model. It owns the small amount of screen
// state and keeps all persistence behind notebook.Notebook.
type Model struct {
	nb     *notebook.Notebook
	keys   keymap.Keymap
	width  int
	height int

	mode Mode
	ctx  uiContext

	vocabInput  textinput.Model
	idiomInput  textinput.Model
	searchInput textinput.Model
	editInput   textinput.Model

	vocabCount int
	idioms     []notebook.IdiomEntry
	selected   int
	offset     int

	// Vocab duplicate flow.
	duplicate        notebook.VocabEntry
	attemptedMeaning string

	// Idiom editing and deletion flow.
	editingIdiom  notebook.IdiomEntry
	editingIndex  int
	pendingDelete notebook.IdiomEntry
	deleteIndex   int

	notice   notice
	warnings []string
	initCmd  tea.Cmd
}

// New loads the initial counts and idiom list and returns a model ready to
// capture in Vocab Mode.
func New(ctx context.Context, nb *notebook.Notebook, keys keymap.Keymap, warnings []string) (Model, error) {
	count, err := nb.CountVocab(ctx)
	if err != nil {
		return Model{}, fmt.Errorf("load vocab count: %w", err)
	}
	idioms, err := nb.ListIdioms(ctx)
	if err != nil {
		return Model{}, fmt.Errorf("load idioms: %w", err)
	}

	m := Model{
		nb:          nb,
		keys:        keys,
		width:       defaultWidth,
		height:      defaultHeight,
		mode:        ModeVocab,
		ctx:         ctxCapture,
		vocabInput:  newTextInput("english = meaning", "> "),
		idiomInput:  newTextInput("english = meaning", "> "),
		searchInput: newTextInput("search English idioms", ""),
		editInput:   newTextInput("", "> "),
		vocabCount:  count,
		idioms:      idioms,
		warnings:    append([]string(nil), warnings...),
	}
	m.setInputWidths()
	m.initCmd = m.vocabInput.Focus()
	return m, nil
}

// Init starts the initial cursor blink.
func (m Model) Init() tea.Cmd {
	return m.initCmd
}

func (m Model) dimensions() (int, int) {
	w, h := m.width, m.height
	if w <= 0 {
		w = defaultWidth
	}
	if h <= 0 {
		h = defaultHeight
	}
	return w, h
}

func (m Model) pageWidth() int {
	w, _ := m.dimensions()
	if w > maxPageWidth {
		return maxPageWidth
	}
	return w
}

func (m *Model) setInputWidths() {
	pw := m.pageWidth()
	// Reserve one extra cell for the textinput cursor next to the box's
	// border, padding, and prompt.
	captureWidth := max(12, pw-7) // border + padding + "> " prompt + cursor
	editWidth := max(12, min(pw, 78)-7)
	searchWidth := max(8, pw-11) // "Search  " prefix + cursor
	m.vocabInput.SetWidth(captureWidth)
	m.idiomInput.SetWidth(captureWidth)
	m.editInput.SetWidth(editWidth)
	m.searchInput.SetWidth(searchWidth)
}

func (m *Model) setNotice(kind noticeKind, format string, args ...any) {
	m.notice = notice{kind: kind, text: fmt.Sprintf(format, args...)}
}

func (m *Model) clearNotice() {
	m.notice = notice{}
}

func (m *Model) blurInputs() {
	m.vocabInput.Blur()
	m.idiomInput.Blur()
	m.searchInput.Blur()
	m.editInput.Blur()
}

// setContext blurs every input, switches context, and focuses the input that
// belongs to the new context. The returned command keeps the cursor blinking.
func (m *Model) setContext(ctx uiContext) tea.Cmd {
	m.blurInputs()
	m.ctx = ctx
	switch ctx {
	case ctxCapture:
		if m.mode == ModeIdiom {
			m.idiomInput.CursorEnd()
			return m.idiomInput.Focus()
		}
		m.vocabInput.CursorEnd()
		return m.vocabInput.Focus()
	case ctxSearch:
		m.searchInput.CursorEnd()
		return m.searchInput.Focus()
	case ctxEditVocab, ctxEditIdiom:
		m.editInput.CursorEnd()
		return m.editInput.Focus()
	default:
		return nil
	}
}

func (m *Model) activeQuery() string {
	return strings.TrimSpace(m.searchInput.Value())
}

func (m Model) filteredIdioms() []notebook.IdiomEntry {
	return notebook.FilterIdioms(m.idioms, m.searchInput.Value())
}

func (m Model) selectedIdiom() (notebook.IdiomEntry, bool) {
	filtered := m.filteredIdioms()
	if m.selected < 0 || m.selected >= len(filtered) {
		return notebook.IdiomEntry{}, false
	}
	return filtered[m.selected], true
}

func (m Model) selectedIdiomID() int64 {
	entry, ok := m.selectedIdiom()
	if !ok {
		return 0
	}
	return entry.ID
}

func (m *Model) clampSelection() {
	count := len(m.filteredIdioms())
	if count == 0 {
		m.selected = 0
		m.offset = 0
		return
	}
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= count {
		m.selected = count - 1
	}
	m.ensureSelectionVisible()
}

func (m *Model) ensureSelectionVisible() {
	rows := m.idiomVisibleRows()
	if rows < 1 {
		rows = 1
	}
	count := len(m.filteredIdioms())
	if count == 0 {
		m.selected = 0
		m.offset = 0
		return
	}
	if m.selected < 0 {
		m.selected = 0
	}
	if m.selected >= count {
		m.selected = count - 1
	}
	if m.selected < m.offset {
		m.offset = m.selected
	}
	if m.selected >= m.offset+rows {
		m.offset = m.selected - rows + 1
	}
	maxOffset := max(0, count-rows)
	if m.offset > maxOffset {
		m.offset = maxOffset
	}
	if m.offset < 0 {
		m.offset = 0
	}
}

// reloadIdioms refreshes the in-memory list. Selection prefers preferredID;
// if that entry is missing (for example after deletion or filtering), it falls
// back to fallbackIndex and clamps to the available rows.
func (m *Model) reloadIdioms(preferredID int64, fallbackIndex int) error {
	entries, err := m.nb.ListIdioms(context.Background())
	if err != nil {
		return err
	}
	m.idioms = entries
	filtered := m.filteredIdioms()
	index := -1
	if preferredID != 0 {
		for i, entry := range filtered {
			if entry.ID == preferredID {
				index = i
				break
			}
		}
	}
	if index < 0 {
		if len(filtered) == 0 {
			index = 0
		} else {
			index = min(max(fallbackIndex, 0), len(filtered)-1)
		}
	}
	m.selected = index
	m.offset = 0
	m.ensureSelectionVisible()
	return nil
}

func (m *Model) moveSelection(delta int) {
	count := len(m.filteredIdioms())
	if count == 0 {
		return
	}
	m.selected = min(max(m.selected+delta, 0), count-1)
	m.ensureSelectionVisible()
}

func (m *Model) switchMode() tea.Cmd {
	if m.mode == ModeVocab {
		m.mode = ModeIdiom
	} else {
		m.mode = ModeVocab
	}
	return m.setContext(ctxCapture)
}

func captureErrorMessage(err error) string {
	switch {
	case errors.Is(err, notebook.ErrMissingEquals):
		return `Use "english = meaning" with an = between both sides.`
	case errors.Is(err, notebook.ErrEmptyEnglish):
		return "The English side cannot be empty."
	case errors.Is(err, notebook.ErrEmptyMeaning):
		return "The meaning cannot be empty."
	default:
		return err.Error()
	}
}

func plural(n int, singular, pluralForm string) string {
	if n == 1 {
		return singular
	}
	return pluralForm
}

func clampANSI(s string, width int) string {
	if width <= 0 {
		return ""
	}
	return ansi.Truncate(s, width, "…")
}
