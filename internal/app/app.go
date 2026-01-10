package app

import (
	"github.com/clearlysid/dots/internal/editor"
	"github.com/clearlysid/dots/internal/tree"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type focus int

const (
	focusTree focus = iota
	focusEditor
)

type Model struct {
	tree        tree.Model
	editor      editor.Model
	focus       focus
	width       int
	height      int
	rootPath    string
	treeVisible bool
}

func New(rootPath string) Model {
	return Model{
		tree:        tree.New(rootPath),
		editor:      editor.New(),
		focus:       focusTree,
		rootPath:    rootPath,
		treeVisible: true,
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.tree.Init(),
		m.editor.Init(),
	)
}

func (m *Model) treeWidth() int {
	w := m.width / 4
	if w < 20 {
		w = 20
	}
	if w > 40 {
		w = 40
	}
	return w
}

func (m *Model) updateSizes() {
	if m.treeVisible {
		tw := m.treeWidth()
		m.tree = m.tree.SetSize(tw, m.height-2)
		m.editor = m.editor.SetSize(m.width-tw-2, m.height-2)
	} else {
		m.editor = m.editor.SetSize(m.width-2, m.height-2)
	}
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "ctrl+e":
			m.treeVisible = !m.treeVisible
			if !m.treeVisible {
				m.focus = focusEditor
				cmds = append(cmds, m.editor.Focus())
			}
			m.updateSizes()
			return m, tea.Batch(cmds...)
		case "tab":
			if m.treeVisible {
				if m.focus == focusTree {
					m.focus = focusEditor
					cmds = append(cmds, m.editor.Focus())
				} else {
					m.focus = focusTree
					m.editor.Blur()
				}
			}
			return m, tea.Batch(cmds...)
		case "esc":
			// Escape returns focus to tree
			if m.focus == focusEditor && m.treeVisible {
				m.focus = focusTree
				m.editor.Blur()
				return m, nil
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()

	case tree.FileSelectedMsg:
		m.editor = m.editor.LoadFile(msg.Path)
	}

	// Route updates to focused component
	var cmd tea.Cmd
	if m.focus == focusTree {
		m.tree, cmd = m.tree.Update(msg)
		cmds = append(cmds, cmd)
	} else {
		m.editor, cmd = m.editor.Update(msg)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	var main string

	if m.treeVisible {
		tw := m.treeWidth()
		treeStyle := lipgloss.NewStyle().
			Width(tw).
			Height(m.height - 2).
			Padding(0, 1)

		editorStyle := lipgloss.NewStyle().
			Width(m.width - tw - 2).
			Height(m.height - 2).
			PaddingLeft(2)

		treeView := treeStyle.Render(m.tree.View())
		editorView := editorStyle.Render(m.editor.View())
		main = lipgloss.JoinHorizontal(lipgloss.Top, treeView, editorView)
	} else {
		editorStyle := lipgloss.NewStyle().
			Width(m.width - 2).
			Height(m.height - 2).
			PaddingLeft(1)

		main = editorStyle.Render(m.editor.View())
	}

	// Status bar
	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Padding(0, 1)
	status := statusStyle.Render("^E: tree • tab: pane • ^S: save • esc: back")

	return lipgloss.JoinVertical(lipgloss.Left, main, status)
}
