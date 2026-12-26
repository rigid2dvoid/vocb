package tui

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rigid2dvoid/vocb/internal/keymap"
	"github.com/rigid2dvoid/vocb/internal/notebook"
	"github.com/rigid2dvoid/vocb/internal/store"
)

func newTestModel(t *testing.T) Model {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "vocb.db"))
	if err != nil {
		t.Fatalf("store.Open: %v", err)
	}
	t.Cleanup(func() {
		if err := st.Close(); err != nil {
			t.Errorf("store.Close: %v", err)
		}
	})
	m, err := New(context.Background(), notebook.New(st), keymap.Default(), nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	m, _ = resize(m, defaultWidth, defaultHeight)
	return m
}

func resize(m Model, width, height int) (Model, tea.Cmd) {
	next, cmd := m.Update(tea.WindowSizeMsg{Width: width, Height: height})
	return next.(Model), cmd
}

func keyMsg(key string) tea.KeyPressMsg {
	switch key {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEsc}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	default:
		r, _ := utf8.DecodeRuneInString(key)
		return tea.KeyPressMsg{Code: r, Text: key}
	}
}

func press(m Model, key string) (Model, tea.Cmd) {
	next, cmd := m.Update(keyMsg(key))
	return next.(Model), cmd
}

func typeText(m Model, text string) Model {
	for _, r := range text {
		m, _ = press(m, string(r))
	}
	return m
}

func pressSequence(m Model, keys ...string) Model {
	for _, key := range keys {
		m, _ = press(m, key)
	}
	return m
}

func viewOf(m Model) string {
	return m.View().Content
}

func mustContain(t *testing.T, text, want string) {
	t.Helper()
	plain := ansi.Strip(text)
	if !strings.Contains(plain, want) {
		t.Fatalf("view does not contain %q\n---\n%s\n---", want, plain)
	}
}

func mustNotContain(t *testing.T, text, unwanted string) {
	t.Helper()
	plain := ansi.Strip(text)
	if strings.Contains(plain, unwanted) {
		t.Fatalf("view unexpectedly contains %q\n---\n%s\n---", unwanted, plain)
	}
}

func TestInitialViewIsVocabCapture(t *testing.T) {
	m := newTestModel(t)
	view := viewOf(m)
	mustContain(t, view, "-- VOCAB MODE --")
	mustContain(t, view, "0 words")
	mustContain(t, view, "english = meaning")
	mustNotContain(t, view, "-- IDIOM MODE --")
	if m.ctx != ctxCapture || m.mode != ModeVocab {
		t.Fatalf("initial state = ctx %v mode %v, want capture/vocab", m.ctx, m.mode)
	}
}

func TestCaptureVocabAndRejectMalformedInput(t *testing.T) {
	m := newTestModel(t)

	m = typeText(m, "run = lari")
	m, _ = press(m, "enter")
	if m.vocabCount != 1 {
		t.Fatalf("vocabCount = %d, want 1", m.vocabCount)
	}
	if got := m.vocabInput.Value(); got != "" {
		t.Fatalf("input should be cleared after save, got %q", got)
	}
	mustContain(t, viewOf(m), "Saved run = lari")
	mustContain(t, viewOf(m), "1 word")

	bad := typeText(m, "run lari")
	bad, _ = press(bad, "enter")
	if bad.vocabCount != 1 {
		t.Fatalf("malformed input must not save, count = %d", bad.vocabCount)
	}
	if got := bad.vocabInput.Value(); got != "run lari" {
		t.Fatalf("draft should be preserved after error, got %q", got)
	}
	mustContain(t, viewOf(bad), "Use \"english = meaning\"")
	if bad.ctx != ctxCapture {
		t.Fatalf("context = %v, want capture", bad.ctx)
	}
}

func TestVocabDuplicateFlowEditAndNo(t *testing.T) {
	m := newTestModel(t)
	m = typeText(m, "run = lari")
	m, _ = press(m, "enter")

	m = typeText(m, "run = berlari")
	m, _ = press(m, "enter")
	if m.ctx != ctxDuplicate {
		t.Fatalf("context = %v, want duplicate", m.ctx)
	}
	view := viewOf(m)
	mustContain(t, view, "DUPLICATE IN VOCAB MODE")
	mustContain(t, view, "lari")
	mustContain(t, view, "berlari")

	// No keeps the draft and returns to capture.
	m, _ = press(m, "n")
	if m.ctx != ctxCapture {
		t.Fatalf("context after No = %v, want capture", m.ctx)
	}
	if got := m.vocabInput.Value(); got != "run = berlari" {
		t.Fatalf("draft after No = %q, want run = berlari", got)
	}
	mustContain(t, viewOf(m), "Existing entry kept")

	// Submitting the same draft again reopens the duplicate prompt; Edit
	// changes only the existing meaning.
	m, _ = press(m, "enter")
	if m.ctx != ctxDuplicate {
		t.Fatalf("context = %v, want duplicate", m.ctx)
	}
	m, _ = press(m, "e")
	if m.ctx != ctxEditVocab {
		t.Fatalf("context after Edit = %v, want edit vocab", m.ctx)
	}
	if got := m.editInput.Value(); got != "lari" {
		t.Fatalf("edit input = %q, want old meaning lari", got)
	}
	m.editInput.SetValue("berlari kencang")
	m, _ = press(m, "enter")
	if m.ctx != ctxCapture {
		t.Fatalf("context after save = %v, want capture", m.ctx)
	}
	if got := m.vocabInput.Value(); got != "" {
		t.Fatalf("draft should clear after edit save, got %q", got)
	}
	if m.vocabCount != 1 {
		t.Fatalf("duplicate edit must not change count, got %d", m.vocabCount)
	}
	result, err := m.nb.CaptureVocab(context.Background(), "run = apa saja")
	if err != nil {
		t.Fatalf("CaptureVocab: %v", err)
	}
	if !result.Duplicate || result.Entry.Meaning != "berlari kencang" {
		t.Fatalf("stored entry after edit = %#v duplicate=%v", result.Entry, result.Duplicate)
	}
	mustContain(t, viewOf(m), "Updated meaning for run")
}

func TestVocabEditCancelReturnsToDuplicateAndEscKeepsDraft(t *testing.T) {
	m := newTestModel(t)
	m = typeText(m, "run = lari")
	m, _ = press(m, "enter")
	m = typeText(m, "run = lari lagi")
	m, _ = press(m, "enter")
	m, _ = press(m, "e")
	m.editInput.SetValue("tidak dipakai")
	m, _ = press(m, "esc")
	if m.ctx != ctxDuplicate {
		t.Fatalf("Esc in edit should return to duplicate, got %v", m.ctx)
	}
	m, _ = press(m, "esc")
	if m.ctx != ctxCapture {
		t.Fatalf("Esc in duplicate should return to capture, got %v", m.ctx)
	}
	if got := m.vocabInput.Value(); got != "run = lari lagi" {
		t.Fatalf("draft after cancel = %q", got)
	}
	result, err := m.nb.CaptureVocab(context.Background(), "run = x")
	if err != nil {
		t.Fatal(err)
	}
	if result.Entry.Meaning != "lari" {
		t.Fatalf("canceled edit changed meaning to %q", result.Entry.Meaning)
	}
}

func TestModeSwitchAndVocabHasNoSearch(t *testing.T) {
	m := newTestModel(t)
	m, _ = press(m, "esc") // normal
	if m.ctx != ctxNormal {
		t.Fatalf("context = %v, want normal", m.ctx)
	}
	m, _ = press(m, "/")
	if m.ctx != ctxNormal {
		t.Fatalf("/ in vocab must not open search, got %v", m.ctx)
	}
	mustContain(t, viewOf(m), "Search is not available in VOCAB MODE")

	m, _ = press(m, "L")
	if m.mode != ModeIdiom || m.ctx != ctxCapture {
		t.Fatalf("L should switch to idiom capture, got mode=%v ctx=%v", m.mode, m.ctx)
	}
	view := viewOf(m)
	mustContain(t, view, "-- IDIOM MODE --")
	mustContain(t, view, "No idioms yet")

	m, _ = press(m, "esc")
	m, _ = press(m, "H")
	if m.mode != ModeVocab || m.ctx != ctxCapture {
		t.Fatalf("H should switch back to vocab capture, got mode=%v ctx=%v", m.mode, m.ctx)
	}
	mustContain(t, viewOf(m), "-- VOCAB MODE --")
}

func switchToIdiom(t *testing.T, m Model) Model {
	t.Helper()
	m, _ = press(m, "esc")
	m, _ = press(m, "L")
	if m.mode != ModeIdiom || m.ctx != ctxCapture {
		t.Fatalf("failed to switch to idiom: mode=%v ctx=%v", m.mode, m.ctx)
	}
	return m
}

func addIdioms(t *testing.T, m Model, lines ...string) Model {
	t.Helper()
	for _, line := range lines {
		m = typeText(m, line)
		m, _ = press(m, "enter")
		if m.ctx != ctxCapture {
			t.Fatalf("capturing %q left context %v, notice=%q", line, m.ctx, m.notice.text)
		}
	}
	return m
}

func TestIdiomAllowsDuplicatesAndNewestIsSelected(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m,
		"break the ice = mencairkan suasana",
		"break the ice = membuka pembicaraan",
	)
	if len(m.idioms) != 2 {
		t.Fatalf("idioms = %d, want 2 duplicates", len(m.idioms))
	}
	if m.selected != 0 || m.idioms[m.selected].Meaning != "membuka pembicaraan" {
		t.Fatalf("newest idiom should be selected, selected=%d entry=%#v", m.selected, m.idioms[m.selected])
	}
	view := viewOf(m)
	mustContain(t, view, "2 idioms")
	mustContain(t, view, "membuka pembicaraan")
	mustContain(t, view, "mencairkan suasana")
}

func TestIdiomSearchEnglishOnlyAndClear(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m,
		"break the ice = mencairkan suasana",
		"once in a blue moon = jarang sekali",
	)
	m, _ = press(m, "esc")

	// Case-insensitive substring on English.
	m, _ = press(m, "/")
	if m.ctx != ctxSearch {
		t.Fatalf("context = %v, want search", m.ctx)
	}
	m = typeText(m, "BLUE")
	if got := len(m.filteredIdioms()); got != 1 {
		t.Fatalf("filtered idioms = %d, want 1", got)
	}
	view := viewOf(m)
	mustContain(t, view, "1 of 2 idioms")
	mustContain(t, view, "once in a blue moon")

	// Enter keeps the filter but returns to normal navigation.
	m, _ = press(m, "enter")
	if m.ctx != ctxNormal || m.activeQuery() != "BLUE" {
		t.Fatalf("after Enter: ctx=%v query=%q", m.ctx, m.activeQuery())
	}
	mustContain(t, viewOf(m), "1 of 2 idioms")

	// A meaning is not searchable.
	m, _ = press(m, "/")
	m, _ = press(m, "esc") // clear BLUE
	m, _ = press(m, "/")
	m = typeText(m, "jarang")
	if got := len(m.filteredIdioms()); got != 0 {
		t.Fatalf("meaning search should not match, got %d", got)
	}
	mustContain(t, viewOf(m), "No English idioms match this search")
	m, _ = press(m, "enter")
	if m.ctx != ctxNormal || m.activeQuery() != "jarang" {
		t.Fatalf("filter should remain after Enter, ctx=%v query=%q", m.ctx, m.activeQuery())
	}

	// Esc inside search clears it.
	m, _ = press(m, "/")
	m, _ = press(m, "esc")
	if m.ctx != ctxNormal || m.activeQuery() != "" {
		t.Fatalf("search should be cleared, ctx=%v query=%q", m.ctx, m.activeQuery())
	}
	if got := len(m.filteredIdioms()); got != 2 {
		t.Fatalf("idioms after clear = %d, want 2", got)
	}
	mustContain(t, viewOf(m), "Search cleared")
}

func TestIdiomEditSavesAndValidates(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m, "break the ice = mencairkan suasana")
	m, _ = press(m, "esc")

	m, _ = press(m, "e")
	if m.ctx != ctxEditIdiom {
		t.Fatalf("context = %v, want edit idiom", m.ctx)
	}
	if got := m.editInput.Value(); got != "break the ice = mencairkan suasana" {
		t.Fatalf("prefilled edit = %q", got)
	}

	// Invalid edit stays in the editor.
	m.editInput.SetValue("break the ice =")
	m, _ = press(m, "enter")
	if m.ctx != ctxEditIdiom {
		t.Fatalf("invalid edit should stay in editor, got %v", m.ctx)
	}
	mustContain(t, viewOf(m), "The meaning cannot be empty")

	// A valid edit changes both sides and returns to the list.
	m.editInput.SetValue("break the ice = mencairkan kebekuan")
	m, _ = press(m, "enter")
	if m.ctx != ctxNormal {
		t.Fatalf("context after edit = %v, want normal", m.ctx)
	}
	if len(m.idioms) != 1 || m.idioms[0].Meaning != "mencairkan kebekuan" {
		t.Fatalf("updated idioms = %#v", m.idioms)
	}
	mustContain(t, viewOf(m), "Idiom updated")
	mustContain(t, viewOf(m), "mencairkan kebekuan")

	// Esc in the editor cancels the change.
	m, _ = press(m, "e")
	m.editInput.SetValue("break the ice = tidak disimpan")
	m, _ = press(m, "esc")
	if m.ctx != ctxNormal {
		t.Fatalf("Esc should return to list, got %v", m.ctx)
	}
	if m.idioms[0].Meaning != "mencairkan kebekuan" {
		t.Fatalf("canceled edit changed data: %#v", m.idioms[0])
	}
}

func TestIdiomEditHiddenByActiveSearch(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m,
		"break the ice = mencairkan suasana",
		"once in a blue moon = jarang sekali",
	)
	m, _ = press(m, "esc")
	m, _ = press(m, "/")
	m = typeText(m, "blue")
	m, _ = press(m, "enter")

	m, _ = press(m, "e")
	m.editInput.SetValue("once in a while = kadang-kadang")
	m, _ = press(m, "enter")
	if m.ctx != ctxNormal {
		t.Fatalf("context = %v, want normal", m.ctx)
	}
	if len(m.filteredIdioms()) != 0 {
		t.Fatalf("edited idiom should no longer match BLUE, got %#v", m.filteredIdioms())
	}
	mustContain(t, viewOf(m), "hidden by the current search")
	mustContain(t, viewOf(m), "0 of 2 idioms")

	m, _ = press(m, "/")
	m, _ = press(m, "esc")
	if got := len(m.filteredIdioms()); got != 2 {
		t.Fatalf("clearing search should reveal both idioms, got %d", got)
	}
	mustContain(t, viewOf(m), "once in a while")
}

func TestIdiomDeleteNeedsConfirmation(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m,
		"break the ice = mencairkan suasana",
		"hit the books = belajar giat",
	)
	m, _ = press(m, "esc")

	// j moves from the newest idiom to the older one.
	m, _ = press(m, "j")
	if m.selected != 1 {
		t.Fatalf("selected = %d, want 1", m.selected)
	}
	m, _ = press(m, "d")
	if m.ctx != ctxDeleteIdiom {
		t.Fatalf("context = %v, want delete", m.ctx)
	}
	mustContain(t, viewOf(m), "DELETE THIS IDIOM?")
	mustContain(t, viewOf(m), "break the ice")

	// No cancels.
	m, _ = press(m, "n")
	if m.ctx != ctxNormal || len(m.idioms) != 2 {
		t.Fatalf("cancel delete: ctx=%v count=%d", m.ctx, len(m.idioms))
	}
	mustContain(t, viewOf(m), "Deletion cancelled")

	// y deletes permanently.
	m, _ = press(m, "d")
	m, _ = press(m, "y")
	if m.ctx != ctxNormal {
		t.Fatalf("context after delete = %v, want normal", m.ctx)
	}
	if len(m.idioms) != 1 || m.idioms[0].English != "hit the books" {
		t.Fatalf("idioms after delete = %#v", m.idioms)
	}
	mustContain(t, viewOf(m), "Idiom deleted")
	// Selection stays in range after the selected row disappears.
	if m.selected != 0 {
		t.Fatalf("selected = %d, want 0 after delete", m.selected)
	}
}

func TestIdiomDeleteInsideSearch(t *testing.T) {
	m := switchToIdiom(t, newTestModel(t))
	m = addIdioms(t, m,
		"break the ice = mencairkan suasana",
		"once in a blue moon = jarang sekali",
	)
	m, _ = press(m, "esc")
	m, _ = press(m, "/")
	m = typeText(m, "blue")
	m, _ = press(m, "enter")
	m, _ = press(m, "d")
	m, _ = press(m, "y")
	if m.ctx != ctxNormal || m.activeQuery() != "blue" {
		t.Fatalf("after delete: ctx=%v query=%q", m.ctx, m.activeQuery())
	}
	if len(m.filteredIdioms()) != 0 || len(m.idioms) != 1 {
		t.Fatalf("filtered=%d total=%d, want 0/1", len(m.filteredIdioms()), len(m.idioms))
	}
	mustContain(t, viewOf(m), "0 of 1 idiom")
	mustContain(t, viewOf(m), "No English idioms match this search")
}

func TestHelpOverlayAndCustomHelpKey(t *testing.T) {
	m := newTestModel(t)
	m, _ = press(m, "esc")
	m, _ = press(m, "?")
	if m.ctx != ctxHelp {
		t.Fatalf("context = %v, want help", m.ctx)
	}
	view := viewOf(m)
	mustContain(t, view, "HELP")
	mustContain(t, view, "VOCAB MODE")
	mustContain(t, view, "IDIOM MODE")
	mustContain(t, view, "Duplicates are exact and case-sensitive")
	mustContain(t, view, "Search matches English only")
	m, _ = press(m, "?")
	if m.ctx != ctxNormal {
		t.Fatalf("? should close help, got %v", m.ctx)
	}

	keys, errs := keymap.Apply(map[string]map[string]string{
		"normal": {"help": "h"},
	})
	if len(errs) > 0 {
		t.Fatalf("keymap.Apply: %v", errs)
	}
	custom := newTestModel(t)
	custom.keys = keys
	custom, _ = press(custom, "esc")
	custom, _ = press(custom, "h")
	if custom.ctx != ctxHelp {
		t.Fatalf("custom h should open help, got %v", custom.ctx)
	}
	mustContain(t, viewOf(custom), "[h]")
	custom, _ = press(custom, "h")
	if custom.ctx != ctxNormal {
		t.Fatalf("custom h should close help, got %v", custom.ctx)
	}
}

func TestTypingQuestionMarkInCaptureIsText(t *testing.T) {
	m := newTestModel(t)
	m = typeText(m, "why? = mengapa")
	if m.ctx != ctxCapture {
		t.Fatalf("typing ? must stay in capture, got %v", m.ctx)
	}
	if got := m.vocabInput.Value(); got != "why? = mengapa" {
		t.Fatalf("input = %q, want question mark preserved", got)
	}
}

func TestConfigWarningIsVisible(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "vocb.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	m, err := New(context.Background(), notebook.New(st), keymap.Default(), []string{"keys.normal: bad binding"})
	if err != nil {
		t.Fatal(err)
	}
	mustContain(t, viewOf(m), "Config ignored")
	mustContain(t, viewOf(m), "bad binding")
}

func TestViewFitsStandardTerminalAndHelp(t *testing.T) {
	m := newTestModel(t)
	m = switchToIdiom(t, m)
	m = addIdioms(t, m, "break the ice = mencairkan suasana")
	m, _ = press(m, "esc")
	m, _ = resize(m, 80, 24)

	checkFrame := func(label string, model Model) {
		t.Helper()
		view := viewOf(model)
		lines := strings.Split(view, "\n")
		if len(lines) != 24 {
			t.Fatalf("%s: view height = %d lines, want 24\n%s", label, len(lines), ansi.Strip(view))
		}
		for i, line := range lines {
			if width := ansi.StringWidth(line); width > 80 {
				t.Fatalf("%s: line %d width = %d, want <= 80\n%s", label, i+1, width, ansi.Strip(view))
			}
		}
	}

	checkFrame("idiom normal", m)
	m, _ = press(m, "?")
	checkFrame("help", m)
	mustContain(t, viewOf(m), "Ctrl+C quits anywhere")
	mustContain(t, viewOf(m), "Esc also means No")
}

func TestTooSmallTerminalMessage(t *testing.T) {
	m := newTestModel(t)
	m, _ = resize(m, 40, 10)
	mustContain(t, viewOf(m), "Terminal too small")
	mustContain(t, viewOf(m), "Resize to at least")
}

func TestCtrlCQuitsFromAnywhere(t *testing.T) {
	m := newTestModel(t)
	m = typeText(m, "draft")
	_, cmd := press(m, "ctrl+c")
	if cmd == nil {
		t.Fatal("ctrl+c should return a command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c command = %T, want tea.QuitMsg", cmd())
	}
}
