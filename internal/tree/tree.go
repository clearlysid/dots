package tree

import (
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type FileSelectedMsg struct {
	Path string
}

type entry struct {
	name     string
	path     string
	isDir    bool
	depth    int
	expanded bool
}

type Model struct {
	entries  []entry
	cursor   int
	rootPath string
	width    int
	height   int
}

func New(rootPath string) Model {
	m := Model{
		rootPath: rootPath,
	}
	m.loadEntries()
	return m
}

func (m *Model) loadEntries() {
	m.entries = []entry{}
	m.walkDir(m.rootPath, 0)
}

func (m *Model) walkDir(path string, depth int) {
	files, err := os.ReadDir(path)
	if err != nil {
		return
	}

	for _, f := range files {
		name := f.Name()
		// Skip hidden files
		if strings.HasPrefix(name, ".") {
			continue
		}

		fullPath := filepath.Join(path, name)

		if f.IsDir() {
			e := entry{
				name:     name,
				path:     fullPath,
				isDir:    true,
				depth:    depth,
				expanded: false,
			}
			m.entries = append(m.entries, e)
		} else if strings.HasSuffix(name, ".md") {
			e := entry{
				name:  name,
				path:  fullPath,
				isDir: false,
				depth: depth,
			}
			m.entries = append(m.entries, e)
		}
	}
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
				if e := m.entries[m.cursor]; !e.isDir {
					return m, func() tea.Msg {
						return FileSelectedMsg{Path: e.path}
					}
				}
			}
		case "down", "j":
			if m.cursor < len(m.entries)-1 {
				m.cursor++
				if e := m.entries[m.cursor]; !e.isDir {
					return m, func() tea.Msg {
						return FileSelectedMsg{Path: e.path}
					}
				}
			}
		case "enter":
			if len(m.entries) > 0 {
				e := m.entries[m.cursor]
				if e.isDir {
					m.toggleDir(m.cursor)
				} else {
					return m, func() tea.Msg {
						return FileSelectedMsg{Path: e.path}
					}
				}
			}
		case "left", "h":
			if len(m.entries) > 0 && m.entries[m.cursor].isDir && m.entries[m.cursor].expanded {
				m.toggleDir(m.cursor)
			}
		case "right", "l":
			if len(m.entries) > 0 && m.entries[m.cursor].isDir && !m.entries[m.cursor].expanded {
				m.toggleDir(m.cursor)
			}
		}

	case tea.MouseMsg:
		if msg.Action == tea.MouseActionPress && msg.Button == tea.MouseButtonLeft {
			// Calculate visible start (same logic as View)
			visibleStart := 0
			if m.height > 0 && len(m.entries) > m.height {
				half := m.height / 2
				if m.cursor > half {
					visibleStart = m.cursor - half
				}
			}
			// Y=0 is header, Y=1+ are entries (subtract 1 for header)
			clickedIdx := visibleStart + msg.Y - 1
			if clickedIdx >= 0 && clickedIdx < len(m.entries) {
				m.cursor = clickedIdx
				e := m.entries[m.cursor]
				if e.isDir {
					m.toggleDir(m.cursor)
				} else {
					return m, func() tea.Msg {
						return FileSelectedMsg{Path: e.path}
					}
				}
			}
		}
	}
	return m, nil
}

func (m *Model) toggleDir(idx int) {
	if idx >= len(m.entries) {
		return
	}
	e := &m.entries[idx]
	if !e.isDir {
		return
	}

	if e.expanded {
		// Collapse: remove all children
		e.expanded = false
		childDepth := e.depth + 1
		// Remove entries after this one that have greater depth
		i := idx + 1
		for i < len(m.entries) && m.entries[i].depth >= childDepth {
			i++
		}
		m.entries = append(m.entries[:idx+1], m.entries[i:]...)
	} else {
		// Expand: insert children after this entry
		e.expanded = true
		children := m.getChildren(e.path, e.depth+1)
		newEntries := make([]entry, 0, len(m.entries)+len(children))
		newEntries = append(newEntries, m.entries[:idx+1]...)
		newEntries = append(newEntries, children...)
		newEntries = append(newEntries, m.entries[idx+1:]...)
		m.entries = newEntries
	}
}

func (m *Model) getChildren(path string, depth int) []entry {
	var children []entry
	files, err := os.ReadDir(path)
	if err != nil {
		return children
	}

	for _, f := range files {
		name := f.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}

		fullPath := filepath.Join(path, name)

		if f.IsDir() {
			children = append(children, entry{
				name:     name,
				path:     fullPath,
				isDir:    true,
				depth:    depth,
				expanded: false,
			})
		} else if strings.HasSuffix(name, ".md") {
			children = append(children, entry{
				name:  name,
				path:  fullPath,
				isDir: false,
				depth: depth,
			})
		}
	}
	return children
}

func (m Model) SetSize(w, h int) Model {
	m.width = w
	m.height = h
	return m
}

func (m Model) View() string {
	var b strings.Builder

	// Show root path
	headerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39")).
		Bold(true)
	b.WriteString(headerStyle.Render(filepath.Base(m.rootPath)))
	b.WriteString("\n")

	if len(m.entries) == 0 {
		b.WriteString("\nNo .md files found")
		return b.String()
	}

	selectedStyle := lipgloss.NewStyle().
		Bold(true).
		Background(lipgloss.Color("236")).
		Foreground(lipgloss.Color("205"))

	dirStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("39"))

	fileStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("252"))

	prefixStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	// Calculate visible range
	visibleStart := 0
	visibleEnd := len(m.entries)
	if m.height > 0 && len(m.entries) > m.height {
		half := m.height / 2
		if m.cursor > half {
			visibleStart = m.cursor - half
		}
		visibleEnd = visibleStart + m.height
		if visibleEnd > len(m.entries) {
			visibleEnd = len(m.entries)
			visibleStart = visibleEnd - m.height
		}
	}

	for i := visibleStart; i < visibleEnd; i++ {
		e := m.entries[i]

		// Build prefix: ↳ for nested items
		var prefix string
		if e.depth > 0 {
			prefix = strings.Repeat("  ", e.depth-1) + prefixStyle.Render("↳ ")
		}

		var icon string
		var style lipgloss.Style
		if e.isDir {
			if e.expanded {
				icon = "▼ "
			} else {
				icon = "▶ "
			}
			style = dirStyle
		} else {
			icon = ""
			style = fileStyle
		}

		name := icon + e.name

		if i == m.cursor {
			name = selectedStyle.Render(name)
		} else {
			name = style.Render(name)
		}

		b.WriteString(prefix + name)
		if i < visibleEnd-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}
