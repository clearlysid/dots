package editor

import (
	"os"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/lipgloss"

	tea "github.com/charmbracelet/bubbletea"
)

type Model struct {
	filePath string
	textarea textarea.Model
	width    int
	height   int
	modified bool
	ready    bool
}

func New() Model {
	ta := textarea.New()
	ta.ShowLineNumbers = false
	ta.Prompt = ""
	ta.CharLimit = 0 // No limit
	ta.FocusedStyle.CursorLine = lipgloss.NewStyle()
	ta.BlurredStyle.CursorLine = lipgloss.NewStyle()
	ta.Focus()

	return Model{
		textarea: ta,
	}
}

func (m Model) Init() tea.Cmd {
	return textarea.Blink
}

func (m Model) LoadFile(path string) Model {
	content, err := os.ReadFile(path)
	if err != nil {
		m.textarea.SetValue("Error loading file: " + err.Error())
		return m
	}

	m.filePath = path
	m.textarea.SetValue(string(content))
	m.textarea.CursorStart()
	m.modified = false
	m.ready = true

	return m
}

func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	m.textarea.SetWidth(w)
	m.textarea.SetHeight(h)
	return m
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+s":
			return m, m.saveFile()
		}
	}

	oldValue := m.textarea.Value()
	m.textarea, cmd = m.textarea.Update(msg)

	// Track modifications
	if m.textarea.Value() != oldValue {
		m.modified = true
	}

	return m, cmd
}

func (m Model) saveFile() tea.Cmd {
	return func() tea.Msg {
		if m.filePath == "" {
			return nil
		}
		err := os.WriteFile(m.filePath, []byte(m.textarea.Value()), 0644)
		if err != nil {
			return nil
		}
		return fileSavedMsg{}
	}
}

type fileSavedMsg struct{}

func (m Model) View() string {
	if !m.ready {
		return lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			Render("Select a file to edit")
	}

	return m.textarea.View()
}

func (m Model) Focused() bool {
	return m.textarea.Focused()
}

func (m *Model) Focus() tea.Cmd {
	return m.textarea.Focus()
}

func (m *Model) Blur() {
	m.textarea.Blur()
}
