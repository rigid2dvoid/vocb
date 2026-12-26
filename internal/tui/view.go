package tui

import (
	"fmt"
	"image/color"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/rigid2dvoid/vocb/internal/keymap"
)

const idiomChromeLines = 8

var (
	colorAccent  = lipgloss.Color("5")
	colorMuted   = lipgloss.Color("8")
	colorSuccess = lipgloss.Color("2")
	colorError   = lipgloss.Color("1")
	colorWarning = lipgloss.Color("3")

	styleMode       = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleAccent     = lipgloss.NewStyle().Foreground(colorAccent)
	styleAccentBold = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleMuted      = lipgloss.NewStyle().Foreground(colorMuted)
	styleSuccess    = lipgloss.NewStyle().Foreground(colorSuccess).Bold(true)
	styleError      = lipgloss.NewStyle().Foreground(colorError).Bold(true)
	styleWarning    = lipgloss.NewStyle().Foreground(colorWarning).Bold(true)
	styleEnglish    = lipgloss.NewStyle().Bold(true)
	styleKey        = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleSection    = lipgloss.NewStyle().Foreground(colorAccent).Bold(true)
	styleRule       = lipgloss.NewStyle().Foreground(colorMuted)
)

func newTextInput(placeholder, prompt string) textinput.Model {
	ti := textinput.New()
	ti.Prompt = prompt
	ti.Placeholder = placeholder
	ti.ShowSuggestions = false
	styles := ti.Styles()
	styles.Focused.Text = lipgloss.NewStyle()
	styles.Focused.Placeholder = styleMuted
	styles.Focused.Prompt = styleAccent
	styles.Blurred.Text = lipgloss.NewStyle()
	styles.Blurred.Placeholder = styleMuted
	styles.Blurred.Prompt = styleMuted
	styles.Cursor.Color = colorAccent
	ti.SetStyles(styles)
	return ti
}

// View implements tea.Model.
func (m Model) View() tea.View {
	v := tea.NewView(m.render())
	v.AltScreen = true
	return v
}

func (m Model) render() string {
	w, h := m.dimensions()
	if w < minWidth || h < minHeight {
		message := fmt.Sprintf(
			"Terminal too small\n\nResize to at least %d × %d\nCurrent size: %d × %d\n\nCtrl+C quits",
			minWidth, minHeight, w, h,
		)
		return lipgloss.Place(max(w, 1), max(h, 1), lipgloss.Center, lipgloss.Center, styleWarning.Render(message))
	}

	pw := m.pageWidth()
	header := m.headerView(pw)
	footer := m.footerView(pw)
	bodyHeight := h - lipgloss.Height(header) - lipgloss.Height(footer)
	if bodyHeight < 1 {
		bodyHeight = 1
	}
	body := fitBlock(m.bodyView(pw, bodyHeight), pw, bodyHeight)
	page := lipgloss.JoinVertical(lipgloss.Left, header, body, footer)
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Top, page)
}

func (m Model) bodyHeight() int {
	_, h := m.dimensions()
	pw := m.pageWidth()
	chrome := lipgloss.Height(m.headerView(pw)) + lipgloss.Height(m.footerView(pw))
	return max(1, h-chrome)
}

func (m Model) idiomVisibleRows() int {
	return max(1, m.bodyHeight()-idiomChromeLines)
}

func fitBlock(content string, width, height int) string {
	if width < 1 {
		width = 1
	}
	if height < 1 {
		height = 1
	}
	lines := strings.Split(content, "\n")
	out := make([]string, height)
	for i := 0; i < height; i++ {
		line := ""
		if i < len(lines) {
			line = clampANSI(lines[i], width)
		}
		if pad := width - ansi.StringWidth(line); pad > 0 {
			line += strings.Repeat(" ", pad)
		}
		out[i] = line
	}
	return strings.Join(out, "\n")
}

func joinLR(left, right string, width int) string {
	gap := width - ansi.StringWidth(left) - ansi.StringWidth(right)
	if gap < 1 {
		return clampANSI(left+" "+right, width)
	}
	return left + strings.Repeat(" ", gap) + right
}

func rule(width int) string {
	if width < 1 {
		return ""
	}
	return styleRule.Render(strings.Repeat("─", width))
}

func (m Model) headerView(width int) string {
	label := "-- VOCAB MODE --"
	if m.mode == ModeIdiom {
		label = "-- IDIOM MODE --"
	}
	left := styleMode.Render(label)
	right := styleMuted.Render(m.headerCount())
	return joinLR(left, right, width) + "\n" + rule(width)
}

func (m Model) headerCount() string {
	if m.mode == ModeVocab {
		return fmt.Sprintf("%d %s", m.vocabCount, plural(m.vocabCount, "word", "words"))
	}
	total := len(m.idioms)
	if m.activeQuery() != "" {
		return fmt.Sprintf("%d of %d %s", len(m.filteredIdioms()), total, plural(total, "idiom", "idioms"))
	}
	return fmt.Sprintf("%d %s", total, plural(total, "idiom", "idioms"))
}

type hint struct {
	key   string
	label string
}

func (m Model) footerView(width int) string {
	var blocks []string
	if len(m.warnings) > 0 {
		text := "! Config ignored (using defaults): " + strings.Join(m.warnings, " · ")
		blocks = append(blocks, lipgloss.NewStyle().Foreground(colorWarning).Width(width).Render(text))
	}
	hints := m.hints()
	if len(hints) > 0 {
		parts := make([]string, 0, len(hints))
		for _, item := range hints {
			parts = append(parts, styleKey.Render(item.key)+" "+styleMuted.Render(item.label))
		}
		line := strings.Join(parts, styleMuted.Render(" · "))
		blocks = append(blocks, lipgloss.NewStyle().Width(width).Render(line))
	}
	return strings.Join(blocks, "\n")
}

func (m Model) hints() []hint {
	key := func(ctx keymap.Context, action keymap.Action) string {
		return m.keys.Display(ctx, action)
	}
	normal := func(action keymap.Action) string {
		return key(keymap.Normal, action)
	}
	duplicate := func(action keymap.Action) string {
		return key(keymap.Duplicate, action)
	}
	del := func(action keymap.Action) string {
		return key(keymap.Delete, action)
	}

	switch m.ctx {
	case ctxCapture:
		return []hint{
			{"Enter", "save"},
			{"Esc", "commands"},
		}

	case ctxNormal:
		hints := []hint{{normal(keymap.ActionInput), "capture"}}
		if m.mode == ModeIdiom {
			hints = append(hints,
				hint{normal(keymap.ActionSearch), "search"},
				hint{normal(keymap.ActionNext) + "/" + normal(keymap.ActionPrevious), "move"},
				hint{normal(keymap.ActionEdit), "edit"},
				hint{normal(keymap.ActionDelete), "delete"},
			)
		}
		hints = append(hints,
			hint{normal(keymap.ActionModePrevious) + "/" + normal(keymap.ActionModeNext), "mode"},
			hint{normal(keymap.ActionHelp), "help"},
			hint{normal(keymap.ActionQuit), "quit"},
		)
		return hints

	case ctxSearch:
		return []hint{
			{"Enter", "keep filter"},
			{"Esc", "clear search"},
		}

	case ctxDuplicate:
		return []hint{
			{duplicate(keymap.ActionEdit), "edit existing meaning"},
			{duplicate(keymap.ActionCancel) + " / Esc", "no, keep draft"},
		}

	case ctxEditVocab:
		return []hint{
			{"Enter", "update meaning"},
			{"Esc", "back"},
		}

	case ctxEditIdiom:
		return []hint{
			{"Enter", "save changes"},
			{"Esc", "cancel"},
		}

	case ctxDeleteIdiom:
		return []hint{
			{del(keymap.ActionConfirm), "delete"},
			{del(keymap.ActionCancel) + " / Esc", "cancel"},
		}

	case ctxHelp:
		return []hint{
			{"? / q / Esc", "close help"},
			{"Ctrl+C", "quit"},
		}
	}
	return nil
}

func (m Model) bodyView(width, height int) string {
	switch m.ctx {
	case ctxDuplicate:
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, m.duplicateModal(width))
	case ctxHelp:
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, m.helpModal(width))
	case ctxDeleteIdiom:
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, m.deleteModal(width))
	case ctxEditVocab:
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, m.editVocabBlock(width))
	case ctxEditIdiom:
		return lipgloss.Place(width, height, lipgloss.Center, lipgloss.Center, m.editIdiomBlock(width))
	default:
		if m.mode == ModeVocab {
			return m.vocabBody(width)
		}
		return m.idiomBody(width, height)
	}
}

func (m Model) focusInputBox() bool {
	switch m.ctx {
	case ctxCapture, ctxSearch, ctxEditVocab, ctxEditIdiom:
		return true
	default:
		return false
	}
}

func inputBox(width int, content string, focused bool) string {
	border := colorMuted
	if focused {
		border = colorAccent
	}
	style := lipgloss.NewStyle().
		Width(width).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(0, 1)
	return style.Render(clampANSI(content, width-4))
}

func (m Model) noticeOrInfo(defaultInfo string) string {
	if m.notice.text == "" {
		return styleMuted.Render(defaultInfo)
	}
	switch m.notice.kind {
	case noticeSuccess:
		return styleSuccess.Render(m.notice.text)
	case noticeError:
		return styleError.Render(m.notice.text)
	default:
		return styleAccent.Render(m.notice.text)
	}
}

func (m Model) vocabBody(width int) string {
	captureFocused := m.ctx == ctxCapture
	defaultInfo := "Press i to capture. English is the only side checked for duplicates."
	if captureFocused {
		defaultInfo = "Enter saves and keeps the cursor here. Esc opens command mode."
	}

	lines := []string{
		inputBox(width, m.vocabInput.View(), captureFocused),
		m.noticeOrInfo(defaultInfo),
		"",
		styleSection.Render("HOW VOCAB MODE WORKS"),
		styleMuted.Render("  No list and no search: recalling a word is part of the practice."),
		styleMuted.Render("  Duplicate checks use English only; matching is exact and case-sensitive."),
		styleMuted.Render("  If a word already exists, edit its meaning or return to your draft."),
	}
	return strings.Join(lines, "\n")
}

func (m Model) idiomBody(width, height int) string {
	captureFocused := m.ctx == ctxCapture
	defaultInfo := "Search and editing stay anchored to the English side."
	switch m.ctx {
	case ctxCapture:
		defaultInfo = "Enter saves and stays ready for the next idiom. Esc opens command mode."
	case ctxSearch:
		defaultInfo = "Typing filters English only. Enter keeps the filter; Esc clears it."
	}

	lines := []string{
		inputBox(width, m.idiomInput.View(), captureFocused),
		m.noticeOrInfo(defaultInfo),
		"",
		m.idiomHeaderLine(width),
		m.searchLine(width),
		rule(width),
	}
	rows := height - idiomChromeLines
	if rows > 0 {
		lines = append(lines, m.idiomRows(rows)...)
	}
	return strings.Join(lines, "\n")
}

func (m Model) idiomHeaderLine(width int) string {
	total := len(m.idioms)
	count := fmt.Sprintf("%d %s", total, plural(total, "idiom", "idioms"))
	if m.activeQuery() != "" {
		count = fmt.Sprintf("%d of %d %s", len(m.filteredIdioms()), total, plural(total, "idiom", "idioms"))
	}
	return joinLR(styleEnglish.Render("Idioms"), styleMuted.Render(count), width)
}

func (m Model) searchLine(width int) string {
	const prefix = "Search  "
	if m.ctx == ctxSearch {
		return styleAccent.Bold(true).Render(prefix) + clampANSI(m.searchInput.View(), width-len(prefix))
	}
	if m.activeQuery() != "" {
		return styleAccent.Bold(true).Render(prefix) + clampANSI(m.searchInput.Value(), width-len(prefix))
	}
	return styleMuted.Render(prefix + "press / to search English")
}

func (m Model) idiomRows(rows int) []string {
	filtered := m.filteredIdioms()
	if len(filtered) == 0 {
		if m.activeQuery() != "" {
			return []string{
				styleMuted.Render("No English idioms match this search."),
				styleMuted.Render("Press / to edit the search, or Esc while searching to clear it."),
			}
		}
		return []string{
			styleMuted.Render("No idioms yet."),
			styleMuted.Render("Type english = meaning above and press Enter."),
		}
	}

	offset := m.offset
	if m.selected < offset {
		offset = m.selected
	}
	if m.selected >= offset+rows {
		offset = m.selected - rows + 1
	}
	maxOffset := max(0, len(filtered)-rows)
	if offset > maxOffset {
		offset = maxOffset
	}
	if offset < 0 {
		offset = 0
	}

	end := min(len(filtered), offset+rows)
	lines := make([]string, 0, end-offset)
	for i := offset; i < end; i++ {
		entry := filtered[i]
		if i == m.selected {
			lines = append(lines,
				styleAccentBold.Render("> ")+styleAccentBold.Render(entry.English)+
					styleMuted.Render(" = ")+entry.Meaning,
			)
			continue
		}
		lines = append(lines,
			"  "+styleEnglish.Render(entry.English)+styleMuted.Render(" = ")+entry.Meaning,
		)
	}
	return lines
}

func modalBox(width int, lines []string, border color.Color) string {
	contentWidth := max(1, width-6)
	clamped := make([]string, len(lines))
	for i, line := range lines {
		clamped[i] = clampANSI(line, contentWidth)
	}
	return lipgloss.NewStyle().
		Width(width).
		Border(lipgloss.RoundedBorder()).
		BorderForeground(border).
		Padding(1, 2).
		Render(strings.Join(clamped, "\n"))
}

func keyLabel(key, label string) string {
	return styleKey.Render("["+key+"]") + " " + label
}

func (m Model) duplicateModal(width int) string {
	modalWidth := min(width, 78)
	editKey := m.keys.Display(keymap.Duplicate, keymap.ActionEdit)
	cancelKey := m.keys.Display(keymap.Duplicate, keymap.ActionCancel)
	lines := []string{
		styleWarning.Render("DUPLICATE IN VOCAB MODE"),
		styleMuted.Render("Already recorded  ") + styleEnglish.Render(m.duplicate.English) + " = " + m.duplicate.Meaning,
		styleMuted.Render("Your draft        ") + styleEnglish.Render(m.duplicate.English) + " = " + m.attemptedMeaning,
		"",
		keyLabel(editKey, "edit existing meaning") + "    " + keyLabel(cancelKey, "no, keep draft"),
		styleMuted.Render("Esc also chooses No. English stays fixed when editing."),
	}
	return modalBox(modalWidth, lines, colorWarning)
}

func (m Model) deleteModal(width int) string {
	modalWidth := min(width, 78)
	confirmKey := m.keys.Display(keymap.Delete, keymap.ActionConfirm)
	cancelKey := m.keys.Display(keymap.Delete, keymap.ActionCancel)
	lines := []string{
		styleError.Render("DELETE THIS IDIOM?"),
		styleEnglish.Render(m.pendingDelete.English) + styleMuted.Render(" = ") + m.pendingDelete.Meaning,
		"",
		styleMuted.Render("This cannot be undone."),
		keyLabel(confirmKey, "delete") + "    " + keyLabel(cancelKey+" / Esc", "cancel"),
	}
	return modalBox(modalWidth, lines, colorError)
}

func (m Model) editVocabBlock(width int) string {
	boxWidth := min(width, 78)
	lines := []string{
		styleAccentBold.Render("EDIT EXISTING MEANING"),
		styleMuted.Render("English (fixed): ") + styleEnglish.Render(m.duplicate.English),
		inputBox(boxWidth, m.editInput.View(), true),
	}
	if m.notice.text != "" {
		lines = append(lines, m.noticeOrInfo(""))
	}
	lines = append(lines,
		keyLabel("Enter", "update meaning")+"    "+keyLabel("Esc", "back"),
		styleMuted.Render("Your original draft stays untouched until you save."),
	)
	return strings.Join(clampLines(lines, boxWidth), "\n")
}

func (m Model) editIdiomBlock(width int) string {
	boxWidth := min(width, 78)
	lines := []string{
		styleAccentBold.Render("EDIT IDIOM"),
		styleMuted.Render("Edit both sides. Duplicates are allowed in Idiom Mode."),
		styleMuted.Render("Format: english = meaning"),
		inputBox(boxWidth, m.editInput.View(), true),
	}
	if m.notice.text != "" {
		lines = append(lines, m.noticeOrInfo(""))
	}
	lines = append(lines,
		keyLabel("Enter", "save changes")+"    "+keyLabel("Esc", "cancel"),
	)
	return strings.Join(clampLines(lines, boxWidth), "\n")
}

// clampLines clamps every physical line, including lines inside multi-line
// blocks such as a bordered input box.
func clampLines(lines []string, width int) []string {
	out := make([]string, 0, len(lines))
	for _, block := range lines {
		for _, line := range strings.Split(block, "\n") {
			out = append(out, clampANSI(line, width))
		}
	}
	return out
}

func (m Model) helpModal(width int) string {
	modalWidth := min(width, 84)
	normal := func(action keymap.Action) string {
		return m.keys.Display(keymap.Normal, action)
	}
	duplicate := func(action keymap.Action) string {
		return m.keys.Display(keymap.Duplicate, action)
	}
	del := func(action keymap.Action) string {
		return m.keys.Display(keymap.Delete, action)
	}
	modeKeys := normal(keymap.ActionModePrevious) + "/" + normal(keymap.ActionModeNext)
	selectKeys := normal(keymap.ActionNext) + "/" + normal(keymap.ActionPrevious)

	lines := []string{
		styleAccentBold.Render("HELP"),
		"",
		styleSection.Render("VOCAB MODE"),
		"English is the anchor. Duplicates are exact and case-sensitive.",
		"No list or search. Edit a duplicate's meaning or keep your draft.",
		keyLabel(normal(keymap.ActionInput), "capture") + "  " +
			keyLabel(modeKeys, "mode") + "  " +
			keyLabel(normal(keymap.ActionHelp), "close help") + "  " +
			keyLabel(normal(keymap.ActionQuit), "quit"),

		styleSection.Render("IDIOM MODE"),
		"Duplicates allowed. Search matches English only, ignoring case.",
		"Edit or delete the selected entry; changes save immediately.",
		keyLabel(normal(keymap.ActionInput), "capture") + "  " +
			keyLabel(normal(keymap.ActionSearch), "search") + "  " +
			keyLabel(selectKeys, "select") + "  " +
			keyLabel(normal(keymap.ActionEdit), "edit") + "  " +
			keyLabel(normal(keymap.ActionDelete), "delete"),
		keyLabel(modeKeys, "mode") + "  " +
			keyLabel(normal(keymap.ActionHelp), "close help") + "  " +
			keyLabel(normal(keymap.ActionQuit), "quit"),

		styleSection.Render("PROMPTS AND FIXED KEYS"),
		keyLabel(duplicate(keymap.ActionEdit), "edit") + "  " +
			keyLabel(duplicate(keymap.ActionCancel), "no") + "    " +
			keyLabel(del(keymap.ActionConfirm), "delete") + "  " +
			keyLabel(del(keymap.ActionCancel), "cancel"),
		"Enter saves; Esc leaves or cancels. Search: Enter keeps, Esc clears.",
		"Ctrl+C quits anywhere. Esc also means No or cancels a delete.",
	}
	return modalBox(modalWidth, lines, colorAccent)
}
