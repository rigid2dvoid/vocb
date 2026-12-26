package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"

	"github.com/rigid2dvoid/vocb/internal/keymap"
	"github.com/rigid2dvoid/vocb/internal/notebook"
)

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.setInputWidths()
		m.ensureSelectionVisible()
		return m, nil

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		m.clearNotice()
		cmd := m.handleKey(msg)
		return m, cmd

	default:
		// Cursor blink and bracketed paste messages belong to the active input.
		return m, m.updateFocusedInput(msg)
	}
}

func (m *Model) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	switch m.ctx {
	case ctxNormal:
		return m.handleNormal(key)
	case ctxCapture:
		switch key {
		case "enter":
			return m.submitCapture()
		case "esc":
			return m.setContext(ctxNormal)
		default:
			return m.updateFocusedInput(msg)
		}
	case ctxSearch:
		switch key {
		case "enter":
			cmd := m.setContext(ctxNormal)
			if m.activeQuery() != "" {
				m.setNotice(noticeInfo, "Filter kept. Press / to edit it, or Esc while searching to clear it.")
			}
			return cmd
		case "esc":
			m.searchInput.SetValue("")
			m.selected = 0
			m.offset = 0
			cmd := m.setContext(ctxNormal)
			m.setNotice(noticeInfo, "Search cleared.")
			return cmd
		default:
			return m.updateFocusedInput(msg)
		}
	case ctxDuplicate:
		return m.handleDuplicate(key)
	case ctxEditVocab:
		return m.handleEditVocab(msg)
	case ctxEditIdiom:
		return m.handleEditIdiom(msg)
	case ctxDeleteIdiom:
		return m.handleDelete(key)
	case ctxHelp:
		if key == "?" || key == "q" || key == "esc" || key == m.keys.Key(keymap.Normal, keymap.ActionHelp) {
			m.ctx = ctxNormal
		}
		return nil
	default:
		return nil
	}
}

func (m *Model) updateFocusedInput(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	switch m.ctx {
	case ctxCapture:
		if m.mode == ModeIdiom {
			m.idiomInput, cmd = m.idiomInput.Update(msg)
		} else {
			m.vocabInput, cmd = m.vocabInput.Update(msg)
		}
	case ctxSearch:
		before := m.searchInput.Value()
		m.searchInput, cmd = m.searchInput.Update(msg)
		if m.searchInput.Value() != before {
			m.selected = 0
			m.offset = 0
		}
	case ctxEditVocab, ctxEditIdiom:
		m.editInput, cmd = m.editInput.Update(msg)
	}
	return cmd
}

func (m *Model) handleNormal(key string) tea.Cmd {
	action, ok := m.keys.Action(keymap.Normal, key)
	if !ok {
		return nil
	}

	switch action {
	case keymap.ActionInput:
		return m.setContext(ctxCapture)

	case keymap.ActionHelp:
		return m.setContext(ctxHelp)

	case keymap.ActionQuit:
		return tea.Quit

	case keymap.ActionModePrevious, keymap.ActionModeNext:
		return m.switchMode()

	case keymap.ActionSearch:
		if m.mode != ModeIdiom {
			m.setNotice(noticeInfo, "Search is not available in VOCAB MODE. Recall is part of the practice.")
			return nil
		}
		return m.setContext(ctxSearch)

	case keymap.ActionNext:
		if m.mode == ModeIdiom {
			m.moveSelection(1)
		}
		return nil

	case keymap.ActionPrevious:
		if m.mode == ModeIdiom {
			m.moveSelection(-1)
		}
		return nil

	case keymap.ActionEdit:
		if m.mode != ModeIdiom {
			return nil
		}
		entry, ok := m.selectedIdiom()
		if !ok {
			m.setNotice(noticeInfo, "No idiom selected.")
			return nil
		}
		m.editingIdiom = entry
		m.editingIndex = m.selected
		m.editInput.SetValue(entry.English + " = " + entry.Meaning)
		return m.setContext(ctxEditIdiom)

	case keymap.ActionDelete:
		if m.mode != ModeIdiom {
			return nil
		}
		entry, ok := m.selectedIdiom()
		if !ok {
			m.setNotice(noticeInfo, "No idiom selected.")
			return nil
		}
		m.pendingDelete = entry
		m.deleteIndex = m.selected
		return m.setContext(ctxDeleteIdiom)
	}
	return nil
}

func (m *Model) submitCapture() tea.Cmd {
	if m.mode == ModeVocab {
		line := m.vocabInput.Value()
		result, err := m.nb.CaptureVocab(context.Background(), line)
		if err != nil {
			m.setNotice(noticeError, "%s", captureErrorMessage(err))
			return nil
		}
		if result.Duplicate {
			m.duplicate = result.Entry
			m.attemptedMeaning = ""
			if _, attempted, parseErr := notebook.ParseEntry(line); parseErr == nil {
				m.attemptedMeaning = attempted
			}
			m.blurInputs()
			m.ctx = ctxDuplicate
			return nil
		}
		if count, countErr := m.nb.CountVocab(context.Background()); countErr == nil {
			m.vocabCount = count
		} else {
			m.vocabCount++
		}
		m.vocabInput.SetValue("")
		m.setNotice(noticeSuccess, "Saved %s = %s", result.Entry.English, result.Entry.Meaning)
		return nil
	}

	line := m.idiomInput.Value()
	fallback := m.selected
	entry, err := m.nb.CaptureIdiom(context.Background(), line)
	if err != nil {
		m.setNotice(noticeError, "%s", captureErrorMessage(err))
		return nil
	}
	m.idiomInput.SetValue("")
	// Prefer the new idiom when it matches the active search; otherwise keep
	// the previous position in the filtered list.
	if err := m.reloadIdioms(entry.ID, fallback); err != nil {
		m.setNotice(noticeError, "Idiom saved, but the list could not refresh: %v", err)
		return nil
	}
	m.setNotice(noticeSuccess, "Saved %s = %s", entry.English, entry.Meaning)
	return nil
}

func (m *Model) handleDuplicate(key string) tea.Cmd {
	if key == "esc" {
		cmd := m.setContext(ctxCapture)
		m.setNotice(noticeInfo, "Existing entry kept. Your draft is still here.")
		return cmd
	}
	action, ok := m.keys.Action(keymap.Duplicate, key)
	if !ok {
		return nil
	}
	switch action {
	case keymap.ActionEdit:
		m.editInput.SetValue(m.duplicate.Meaning)
		return m.setContext(ctxEditVocab)
	case keymap.ActionCancel:
		cmd := m.setContext(ctxCapture)
		m.setNotice(noticeInfo, "Existing entry kept. Your draft is still here.")
		return cmd
	}
	return nil
}

func (m *Model) handleEditVocab(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		updated, err := m.nb.UpdateVocabMeaning(context.Background(), m.duplicate.ID, m.editInput.Value())
		if err != nil {
			m.setNotice(noticeError, "%s", captureErrorMessage(err))
			return nil
		}
		m.vocabInput.SetValue("")
		m.editInput.Reset()
		m.duplicate = notebook.VocabEntry{}
		m.attemptedMeaning = ""
		cmd := m.setContext(ctxCapture)
		m.setNotice(noticeSuccess, "Updated meaning for %s.", updated.English)
		return cmd

	case "esc":
		m.editInput.Reset()
		m.blurInputs()
		m.ctx = ctxDuplicate
		return nil

	default:
		return m.updateFocusedInput(msg)
	}
}

func (m *Model) handleEditIdiom(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "enter":
		target := m.editingIdiom
		updated, err := m.nb.UpdateIdiom(context.Background(), target.ID, m.editInput.Value())
		if err != nil {
			m.setNotice(noticeError, "%s", captureErrorMessage(err))
			return nil
		}
		m.editInput.Reset()
		reloadErr := m.reloadIdioms(updated.ID, m.editingIndex)
		cmd := m.setContext(ctxNormal)
		if reloadErr != nil {
			m.setNotice(noticeError, "Idiom saved, but the list could not refresh: %v", reloadErr)
			return cmd
		}
		hidden := true
		for _, entry := range m.filteredIdioms() {
			if entry.ID == updated.ID {
				hidden = false
				break
			}
		}
		if hidden {
			m.setNotice(noticeInfo, "Idiom saved, but it is hidden by the current search.")
		} else {
			m.setNotice(noticeSuccess, "Idiom updated.")
		}
		return cmd

	case "esc":
		m.editInput.Reset()
		return m.setContext(ctxNormal)

	default:
		return m.updateFocusedInput(msg)
	}
}

func (m *Model) handleDelete(key string) tea.Cmd {
	if key == "esc" {
		cmd := m.setContext(ctxNormal)
		m.setNotice(noticeInfo, "Deletion cancelled.")
		return cmd
	}
	action, ok := m.keys.Action(keymap.Delete, key)
	if !ok {
		return nil
	}
	switch action {
	case keymap.ActionCancel:
		cmd := m.setContext(ctxNormal)
		m.setNotice(noticeInfo, "Deletion cancelled.")
		return cmd

	case keymap.ActionConfirm:
		target := m.pendingDelete
		fallback := m.deleteIndex
		if err := m.nb.DeleteIdiom(context.Background(), target.ID); err != nil {
			cmd := m.setContext(ctxNormal)
			if errors.Is(err, notebook.ErrNotFound) {
				_ = m.reloadIdioms(0, fallback)
				m.setNotice(noticeError, "That idiom was already gone. The list was refreshed.")
			} else {
				m.setNotice(noticeError, "Could not delete the idiom: %v", err)
			}
			return cmd
		}
		reloadErr := m.reloadIdioms(0, fallback)
		cmd := m.setContext(ctxNormal)
		if reloadErr != nil {
			m.setNotice(noticeError, "Idiom deleted, but the list could not refresh: %v", reloadErr)
			return cmd
		}
		m.setNotice(noticeSuccess, "Idiom deleted.")
		return cmd
	}
	return nil
}
